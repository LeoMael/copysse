package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

func (m *flowMachine) accept(ids ...string) (*app.ChatRemoveResult, error) {
	return m.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: ids}, gate(false, domain.ConfirmServerChatRm))
}

// TestServerChatRemovePinned (H5): con --accept solo se borra la versión que
// se vio. Sin ella es un error de uso con las referencias exactas, y si otro
// equipo subió (o borró) en medio, no se borra nada.
func TestServerChatRemovePinned(t *testing.T) {
	f, a, b := twoChats(t)
	b.pull(t, app.PullRequest{})
	dry, err := a.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID, flowOther}, DryRun: true}, gate(false))
	if err != nil {
		t.Fatal(err)
	}
	refs := dry.Preview.Refs()
	if len(refs) != 2 || refs[0] != "claude:"+flowID+"@2" || jsonv1.PreviewOf(dry.Preview).Stored[0].Ref != refs[0] {
		t.Fatalf("referencias: %v", refs)
	}
	for _, ids := range [][]string{{flowID, flowOther}, {refs[0], flowOther}} {
		_, err := a.accept(ids...)
		if !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), strings.Join(refs, " ")) {
			t.Fatalf("%v: %v", ids, err)
		}
		if desk := present.ErrorText(err, present.HintDesktop); strings.Contains(desk, "--") {
			t.Fatalf("app: %s", desk)
		}
	}
	for _, ref := range []string{flowID + "@", flowID + "@x", flowID + "@0", flowID + "@-1", flowID + "@2@2"} {
		if _, err := a.accept(ref); !errors.Is(err, app.ErrUsage) {
			t.Fatalf("%s: %v", ref, err)
		}
	}
	// B sube después de la vista previa.
	b.appendTo(flowID, "de B")
	b.push(t, app.PushRequest{IDs: []string{flowID}})
	before := f.objects()
	if _, err := a.accept(refs...); !errors.Is(err, app.ErrChatChanged) {
		t.Fatalf("cambió: %v", err)
	}
	if f.objects() != before || len(a.list(t, app.ListRemote)) != 2 {
		t.Fatal("se borró algo")
	}
	// Sin --accept, con la versión que se vio, tampoco.
	if _, err := a.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: refs[:1]}, gate(true)); !errors.Is(err, app.ErrChatChanged) {
		t.Fatalf("código 3 con una versión vieja: %v", err)
	}
	if _, err := a.accept(flowID[:8]+"@3", refs[1]); err != nil {
		t.Fatalf("con la de ahora: %v", err)
	}
	if _, err := a.accept(refs[1]); !errors.Is(err, app.ErrChatChanged) || f.objects() != 0 {
		t.Fatalf("ya no está: %v", err)
	}
}

// TestServerChatRemoveConfirmBinds (H5): quien confirma viéndolo (la app) no
// nombra versiones: la confirmación ata las enseñadas, también si el cambio
// es borrarla y volverla a subir.
func TestServerChatRemoveConfirmBinds(t *testing.T) {
	_, a, b := twoChats(t)
	b.pull(t, app.PullRequest{})
	ga := a.graph()
	_, err := ga.Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID}}, asking(func() {
		b.mustRemove(t, flowID)
		b.push(t, app.PushRequest{IDs: []string{flowID}})
		a.use()
	}))
	// El índice solo se relee si HEAD cambió, y cambió.
	if !errors.Is(err, app.ErrChatChanged) || len(a.list(t, app.ListRemote)) != 2 {
		t.Fatalf("%v", err)
	}
	if _, err := a.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID}}, asking(func() {})); err != nil {
		t.Fatalf("sin cambios: %v", err)
	}
}

// cutSSH hace que el ssh falso corte la conexión (255) en la confirmación:
// mode «after», después de hacerla; «before», sin hacerla. Con deaf, además
// el servidor deja de responder.
func (f *flow) cutSSH(t *testing.T, mode string, deaf bool) func() {
	t.Helper()
	p := filepath.Join(f.root, "bin", "ssh")
	orig, err := os.ReadFile(p)
	mustDo(t, err)
	mark := filepath.Join(f.root, "cortado")
	mustDo(t, os.WriteFile(p+".real", orig, 0o700))
	script := "#!/bin/sh\n[ -e " + mark + " ] && exit 255\n" +
		"last=$(printf '%s' \"$*\" | tail -c 400 | tr '\\n' ' ' | sed 's/.*esac//')\ncase $last in\n*commit*)\n"
	if mode == "after" {
		script += p + ".real \"$@\" >/dev/null\n"
	}
	if deaf {
		script += ": >" + mark + "\n"
	}
	mustDo(t, os.WriteFile(p, []byte(script+"exit 255;;\nesac\nexec "+p+".real \"$@\"\n"), 0o700))
	return func() { mustDo(t, os.WriteFile(p, orig, 0o700)); _ = os.Remove(mark) }
}

// TestServerChatRemoveLost (B4): si se pierde la respuesta, se relee el
// índice y se dice si se borró o no; si no se puede, que no se sabe.
func TestServerChatRemoveLost(t *testing.T) {
	f, a, _ := twoChats(t)
	restore := f.cutSSH(t, "before", false)
	_, err := a.accept("claude:" + flowID + "@2")
	if !errors.Is(err, app.ErrConnect) || !errors.Is(err, app.ErrRemovalUnknown) || strings.Contains(err.Error(), "no se borró nada") ||
		!strings.Contains(err.Error(), "seguían en el servidor, pero aún podría borrarse: vuelve a mirar en un momento") {
		t.Fatalf("no se hizo (R1): %v", err)
	}
	restore()
	restore = f.cutSSH(t, "after", false)
	r, err := a.accept("claude:" + flowID + "@2")
	if err != nil || r.Rev != 3 || len(r.Removed) != 1 || r.Removed[0].Status != app.SyncLocalOnly {
		t.Fatalf("sí se hizo: %+v %v", r, err)
	}
	restore()
	if l := a.list(t, app.ListRemote); len(l) != 1 {
		t.Fatalf("quedan: %+v", l)
	}
	restore = f.cutSSH(t, "after", true)
	_, err = a.accept("claude:" + flowOther + "@2")
	if !errors.Is(err, app.ErrConnect) || !errors.Is(err, app.ErrRemovalUnknown) || !strings.Contains(err.Error(), "no se sabe si se borró") {
		t.Fatalf("no se sabe: %v", err)
	}
	if desk := present.ErrorText(err, present.HintDesktop); strings.Contains(desk, "copysse ") || !strings.Contains(desk, "no se sabe si se borró") {
		t.Fatalf("app: %s", desk)
	}
	restore()
	if l := a.list(t, app.ListAll); l[flowOther].Status != app.SyncLocalOnly || l[flowID].Status != app.SyncLocalOnly {
		t.Fatalf("el estado local se recupera: %+v", l)
	}
}

// TestServerChatRemoveCanceled (R2): cancelar con la confirmación ya hecha en
// el servidor dice que no se sabe, también en la app y sin inglés, con el
// código de una cancelación en la CLI. Al volver a mirar, ya no está.
func TestServerChatRemoveCanceled(t *testing.T) {
	f, a, _ := twoChats(t)
	done := f.hangSSH(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(done); err == nil {
				cancel()
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	_, err := a.graph().Content.RemoveChats(ctx, app.ChatRemoveRequest{IDs: []string{flowID}}, asking(func() {}))
	if !errors.Is(err, context.Canceled) || !errors.Is(err, app.ErrRemovalUnknown) || jsonv1.ErrorCode(err) != "canceled" {
		t.Fatalf("%v", err)
	}
	desk := present.ErrorText(err, present.HintDesktop)
	if !strings.HasPrefix(desk, "no se sabe si se borró; ") || strings.Contains(desk, "copysse ") || strings.Contains(desk, "context") {
		t.Fatalf("app: %s", desk)
	}
	mustDo(t, os.Rename(filepath.Join(f.root, "bin", "ssh.real"), filepath.Join(f.root, "bin", "ssh")))
	if l := a.list(t, app.ListRemote); len(l) != 1 {
		t.Fatalf("quedan: %+v", l)
	}
}

// hangSSH hace que el ssh falso se quede colgado después de hacer la
// confirmación; al llegar ahí crea el archivo que devuelve.
func (f *flow) hangSSH(t *testing.T) string {
	t.Helper()
	p, done := filepath.Join(f.root, "bin", "ssh"), filepath.Join(f.root, "hecho")
	mustDo(t, os.Rename(p, p+".real"))
	script := "#!/bin/sh\nlast=$(printf '%s' \"$*\" | tail -c 400 | tr '\\n' ' ' | sed 's/.*esac//')\ncase $last in\n*commit*)\n" +
		p + ".real \"$@\" >/dev/null\n: >" + done + "\nexec sleep 30;;\nesac\nexec " + p + ".real \"$@\"\n"
	mustDo(t, os.WriteFile(p, []byte(script), 0o700))
	return done
}

// TestServerChatRemoveUnknown (B7): de la que no se pudo comparar no se dice
// que no esté aquí.
func TestServerChatRemoveUnknown(t *testing.T) {
	_, a, _ := twoChats(t)
	a.chatAt(flowID, filepath.Join(a.home, "proyectos", "otro"), "el mismo id en otro proyecto")
	dry, err := a.graph().Content.RemoveChats(context.Background(), app.ChatRemoveRequest{IDs: []string{flowID}, DryRun: true}, gate(false))
	if err != nil || dry.Preview.Chats[0].Status != app.SyncUnknown || len(dry.Preview.Warnings) != 1 ||
		dry.Preview.Warnings[0].Code != domain.WarnNotCompared {
		t.Fatalf("%+v %v", dry, err)
	}
	r, err := a.accept(dry.Preview.Refs()...)
	if err != nil || r.Removed[0].Status != app.SyncUnknown {
		t.Fatalf("%+v %v", r, err)
	}
}

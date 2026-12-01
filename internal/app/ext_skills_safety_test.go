package app_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func (m *flowMachine) remoteRm(refs []string, accept ...string) (*app.ExtRemoteRemoveResult, error) {
	return m.graph().Skills.RemoteRemove(context.Background(), app.ExtRemoteRemoveRequest{Refs: refs}, gate(true, accept...))
}

// Borrar del servidor va en dos pasos, atado a lo que se vio.
func TestExtRemoteRemove(t *testing.T) {
	f, a, b := extFlow(t)
	b.extPull(t, app.ExtPullRequest{All: true})
	dry, err := a.graph().Skills.RemoteRemove(context.Background(), app.ExtRemoteRemoveRequest{Refs: []string{"skill:revisar"}, DryRun: true}, gate(false))
	if err != nil || dry.Preview.Refs()[0] != extKey+"@1" || dry.Freed == 0 {
		t.Fatalf("dry-run: %+v %v", dry, err)
	}
	var nc *app.NeedsConfirmation
	if _, err := a.remoteRm([]string{"skill:revisar"}); !errors.As(err, &nc) || !nc.Missing[0].Danger || nc.Missing[0].ID != domain.ConfirmServerExtRm {
		t.Fatalf("-y no basta: %v", err)
	}
	if _, err := a.remoteRm([]string{"skill:revisar"}, domain.ConfirmServerExtRm); !errors.Is(err, app.ErrUsage) ||
		!strings.Contains(err.Error(), extKey+"@1") {
		t.Fatalf("sin versión: %v", err)
	}
	a.skill("revisar", skillBody+"v2\n")
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
	if _, err := a.remoteRm(dry.Preview.Refs(), domain.ConfirmServerExtRm); !errors.Is(err, app.ErrExtChanged) {
		t.Fatalf("ya es otra versión: %v", err)
	}
	if len(f.extObjects(t)) != 2 {
		t.Fatal("se borró algo")
	}
	r, err := a.remoteRm([]string{extKey + "@2"}, domain.ConfirmServerExtRm)
	if err != nil || len(r.Removed) != 1 || r.Removed[0].Status != app.SyncLocalOnly || len(f.extObjects(t)) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	if len(a.extList(t)) != 0 || a.skillText("revisar") != skillBody+"v2\n" || b.skillText("revisar") == "" {
		t.Fatal("lo de cada equipo no se toca")
	}
	for _, ref := range []string{extKey + "@2", "skill:nada", "skill:revisar@0", "skill:revisar@x"} {
		if _, err := a.remoteRm([]string{ref}, domain.ConfirmServerExtRm); err == nil {
			t.Errorf("%s: se aceptó", ref)
		}
	}
	// B, que la tenía, no vuelve a pisar ni a continuar la línea borrada.
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
	if l := b.extList(t)[extKey]; l.Status != app.SyncDiverged || l.Rev != 4 {
		t.Fatalf("otra línea: %+v", l)
	}
}

// hook hace algo en otro equipo justo al preguntar.
type hook struct {
	run  func()
	done bool
}

func (h *hook) Confirm(context.Context, domain.Confirmation) (bool, error) {
	if !h.done {
		h.done = true
		h.run()
	}
	return true, nil
}

// Dos equipos a la vez: si cambia la que se sube o se borra, no se hace
// nada; si cambia otra, se reintenta.
func TestExtRaces(t *testing.T) {
	_, a, b := extFlow(t)
	ctx := context.Background()
	b.extPull(t, app.ExtPullRequest{All: true})
	a.skill("revisar", skillBody+"de A\n")
	b.skill("revisar", skillBody+"de B\n")
	b.skill("otra", "---\nname: otra\ndescription: x\n---\n")
	ga := a.graph()
	push := app.ExtPushRequest{From: claudeMain, Select: skillRefs("revisar")}
	_, err := ga.Skills.Push(ctx, push, &hook{run: func() {
		b.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar")})
		a.use()
	}})
	if !errors.Is(err, app.ErrExtChanged) || a.skillText("revisar") != skillBody+"de A\n" {
		t.Fatalf("la misma: %v", err)
	}
	push.Replace = true
	r, err := a.graph().Skills.Push(ctx, push, &hook{run: func() {
		b.extPush(t, app.ExtPushRequest{Select: skillRefs("otra")})
		a.use()
	}})
	if err != nil || len(r.Pushed) != 1 || len(a.extList(t)) != 2 {
		t.Fatalf("otra: %+v %v", r, err)
	}
	ref := a.extList(t)[extKey].Ref()
	_, err = a.graph().Skills.RemoteRemove(ctx, app.ExtRemoteRemoveRequest{Refs: []string{ref}}, &hook{run: func() {
		b.extPush(t, app.ExtPushRequest{Select: skillRefs("revisar"), Replace: true})
		a.use()
	}})
	if !errors.Is(err, app.ErrExtChanged) || len(a.extList(t)) != 2 {
		t.Fatalf("borrar lo que cambió: %v", err)
	}
}

// Un índice hostil (con la llave) o un objeto cambiado nunca se instalan.
func TestExtHostileIndex(t *testing.T) {
	cases := map[string]func(*domain.HubIndex){
		"nombre con control": func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Name = "a\x1b]x" }) },
		"objeto con ruta":    func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Revs[0].Object = "../../HEAD" }) },
		"hash raro":          func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Revs[0].Hash = "x" }) },
		"tipo desconocido":   func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Kind = "virus" }) },
		"versión imposible":  func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Revs[0].N = 1 << 30 }) },
		"tamaño negativo":    func(x *domain.HubIndex) { put(x, func(e *domain.HubExt) { e.Revs[0].Bytes = -1 }) },
		"nula":               func(x *domain.HubIndex) { x.Exts["claude:skill:x"] = nil },
		"clave de otra":      func(x *domain.HubIndex) { x.Exts["claude:skill:x"] = x.Exts[extKey] },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			_, a, b := extFlow(t)
			mustDo(t, app.EditExtIndex(context.Background(), a.graph().Hub, edit))
			if _, err := b.graph().Skills.RemoteList(context.Background(), app.HubTarget{}); !errors.Is(err, app.ErrIntegrity) {
				t.Fatalf("%v", err)
			}
		})
	}
}

func put(x *domain.HubIndex, edit func(*domain.HubExt)) {
	e := *x.Exts[extKey]
	e.Revs = append([]domain.HubExtRev(nil), e.Revs...)
	edit(&e)
	delete(x.Exts, extKey)
	x.Exts[e.Key()] = &e
}

// El índice nombra un objeto que trae otra cosa: ni con la llave cuela.
func TestExtWrongContent(t *testing.T) {
	_, a, b := extFlow(t)
	a.skill("otra", "---\nname: otra\ndescription: x\n---\n")
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("otra")})
	mustDo(t, app.EditExtIndex(context.Background(), a.graph().Hub, func(x *domain.HubIndex) {
		o := x.Exts["claude:skill:otra"].Revs[0]
		put(x, func(e *domain.HubExt) { e.Revs[0].Object, e.Revs[0].Size = o.Object, o.Size })
	}))
	_, err := b.graph().Skills.Pull(context.Background(), app.ExtPullRequest{Refs: []string{"skill:revisar"}}, gate(true, domain.ConfirmRunsCode))
	if !errors.Is(err, app.ErrIntegrity) || b.skillText("revisar") != "" {
		t.Fatalf("%v", err)
	}
}

func TestExtServerTampering(t *testing.T) {
	f, a, b := extFlow(t)
	ctx := context.Background()
	obj := f.extObjects(t)[0]
	data, err := os.ReadFile(obj)
	mustDo(t, err)
	mustDo(t, os.WriteFile(obj, append(data[:len(data)-1:len(data)-1], data[len(data)-1]^1), 0o600))
	if _, err := b.graph().Skills.Pull(ctx, app.ExtPullRequest{All: true}, gate(true)); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("objeto cambiado: %v", err)
	}
	mustDo(t, os.Remove(obj))
	if _, err := b.graph().Skills.Pull(ctx, app.ExtPullRequest{All: true}, gate(true)); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("objeto que falta: %v", err)
	}
	// El índice de las conversaciones no vale como el de las extensiones,
	// aunque esté escrito con la misma llave.
	a.chat(flowID, "hola")
	a.push(t, app.PushRequest{})
	for _, p := range []string{"HEAD", "index/1.age"} {
		d, err := os.ReadFile(filepath.Join(f.server, ".copysse-hub", "spaces", "personal", filepath.FromSlash(p)))
		mustDo(t, err, os.WriteFile(filepath.Join(f.extSpace(), filepath.FromSlash(p)), d, 0o600))
	}
	if _, err := b.graph().Skills.RemoteList(ctx, app.HubTarget{}); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("índice de otro espacio: %v", err)
	}
	// Y si el servidor las quita enteras, quien las vio lo nota.
	mustDo(t, os.RemoveAll(f.extSpace()))
	if _, err := a.graph().Skills.RemoteList(ctx, app.HubTarget{}); !errors.Is(err, app.ErrIntegrity) {
		t.Fatalf("espacio quitado: %v", err)
	}
	if l := f.machine("C"); l != nil {
		l.add(t)
		if len(l.extList(t)) != 0 {
			t.Fatal("un equipo nuevo no ve nada")
		}
	}
}

// Si la instalación falla a mitad, no queda nada a medias.
func TestExtPullRollback(t *testing.T) {
	_, a, b := extFlow(t)
	a.skill("bloqueada", "---\nname: bloqueada\ndescription: x\n---\n")
	a.extPush(t, app.ExtPushRequest{Select: skillRefs("bloqueada")})
	b.extPull(t, app.ExtPullRequest{Refs: []string{"skill:revisar"}})
	if os.Getuid() == 0 {
		t.Skip("root escribe en todas partes")
	}
	skills := filepath.Join(b.home, ".claude", "skills")
	mustDo(t, os.Chmod(skills, 0o500))
	t.Cleanup(func() { _ = os.Chmod(skills, 0o700) })
	r, err := b.graph().Skills.Pull(context.Background(), app.ExtPullRequest{Refs: []string{"skill:bloqueada"}}, gate(true, domain.ConfirmRunsCode))
	if err == nil || len(r.Installed) != 0 || b.skillText("bloqueada") != "" {
		t.Fatalf("%+v %v", r, err)
	}
	if l := b.extList(t)["claude:skill:bloqueada"]; l.Status != app.SyncServerOnly {
		t.Fatalf("%+v", l)
	}
}

// Un enlace simbólico en el destino no se sigue, ni con Replace.
func TestExtPullSymlinkDest(t *testing.T) {
	_, _, b := extFlow(t)
	out := filepath.Join(b.home, "fuera")
	skills := filepath.Join(b.home, ".claude", "skills")
	mustDo(t, os.MkdirAll(out, 0o755), os.WriteFile(filepath.Join(out, "SKILL.md"), []byte(skillBody+"ajena\n"), 0o644),
		os.MkdirAll(skills, 0o755), os.Symlink(out, filepath.Join(skills, "revisar")))
	r := b.extPull(t, app.ExtPullRequest{All: true, Replace: true})
	if len(r.Installed) != 0 || len(r.Kept) != 1 {
		t.Fatalf("%+v", r)
	}
	if d, _ := os.ReadFile(filepath.Join(out, "SKILL.md")); string(d) != skillBody+"ajena\n" {
		t.Fatal("se escribió a través del enlace")
	}
}

// Si se pierde la respuesta, se relee el índice: subir y borrar dicen la
// verdad, y volver a subir no repite.
func TestExtLostReply(t *testing.T) {
	f, a, _ := extFlow(t)
	a.skill("revisar", skillBody+"v2\n")
	push := app.ExtPushRequest{From: claudeMain, Select: skillRefs("revisar")}
	restore := f.cutSSH(t, "before", false)
	if _, err := a.graph().Skills.Push(context.Background(), push, gate(true)); !errors.Is(err, app.ErrConnect) {
		t.Fatalf("no se hizo: %v", err)
	}
	restore()
	restore = f.cutSSH(t, "after", false)
	if r := a.extPush(t, push); len(r.Pushed) != 1 || r.Rev != 2 {
		t.Fatalf("sí se hizo: %+v", r)
	}
	restore()
	if r := a.extPush(t, push); r.Unchanged != 1 {
		t.Fatalf("%+v", r)
	}
	restore = f.cutSSH(t, "before", false)
	if _, err := a.remoteRm([]string{extKey + "@2"}, domain.ConfirmServerExtRm); !errors.Is(err, app.ErrRemovalUnknown) {
		t.Fatalf("borrar sin hacerse: %v", err)
	}
	restore()
	restore = f.cutSSH(t, "after", false)
	if r, err := a.remoteRm([]string{extKey + "@2"}, domain.ConfirmServerExtRm); err != nil || len(r.Removed) != 1 {
		t.Fatalf("borrar: %+v %v", r, err)
	}
	restore()
	a.extPush(t, push)
	restore = f.cutSSH(t, "after", true)
	if _, err := a.remoteRm([]string{extKey + "@4"}, domain.ConfirmServerExtRm); !errors.Is(err, app.ErrRemovalUnknown) {
		t.Fatalf("no se sabe: %v", err)
	}
	restore()
}

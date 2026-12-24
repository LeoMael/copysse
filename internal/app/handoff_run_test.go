package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/handoff"
)

// Usar en el servidor una conversación guardada (server run), con los mismos
// dobles que un traspaso.

// runs es server run de A sobre el enlace de estas pruebas.
func (hf *handoffFlow) runs(lines ...string) *app.ServerRuns {
	hf.t.Helper()
	g := hf.a.graph(lines...)
	r, err := app.NewServerRuns(app.ServerRunDeps{Handoff: hf.local, Content: g.Content, Loose: g.Loose, Work: handoff.Space{Home: hf.a.home}})
	mustDo(hf.t, err)
	return r
}

func (hf *handoffFlow) run(req app.ServerRunRequest) *app.HandoffResult {
	hf.t.Helper()
	res, err := hf.runs().Run(context.Background(), req, gate(true))
	if err != nil {
		hf.t.Fatal(err)
	}
	return res
}

// answer es lo que el agente añade allí a la conversación.
func (hf *handoffFlow) answer(rec domain.HandoffRecord, text string) {
	hf.t.Helper()
	hf.s.appendTo(rec.Chat, text)
	hf.tmux.panes[rec.Tmux].Dead = true
}

// TestServerRunProject: la guardada va con el proyecto, el agente arranca allí
// y al volver se reemplaza la de aquí y sube la versión nueva a su workspace.
func TestServerRunProject(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.push(t, app.PushRequest{ProjectDir: hf.a.proj})
	ctx := context.Background()

	other := t.TempDir()
	hf.a.use()
	if _, err := hf.runs().Run(ctx, app.ServerRunRequest{Ref: hoID, ProjectDir: other}, gate(true)); !errorsIs(err, app.ErrUsage) {
		t.Fatalf("otra carpeta: %v", err)
	}
	_, err := hf.runs().Run(ctx, app.ServerRunRequest{Ref: hoID, ProjectDir: hf.a.proj}, gate(false))
	var nc *app.NeedsConfirmation
	if !errorsAs(err, &nc) || nc.Missing[0].ID != domain.ConfirmServerRun || nc.Missing[0].Danger {
		t.Fatalf("sin confirmar: %v", err)
	}
	res := hf.run(app.ServerRunRequest{Ref: "claude:" + hoID, ProjectDir: hf.a.proj, Auth: domain.HandoffAuthLogin})
	rec := res.Record
	if o := rec.Origin; o == nil || o.Space != domain.PersonalSpace || o.Rev != 1 || rec.Auth != domain.HandoffAuthLogin || rec.Root != hf.a.proj {
		t.Fatalf("registro: %+v", rec)
	}
	if b, err := os.ReadFile(filepath.Join(rec.WorkDir, "b.txt")); err != nil || string(b) != "sin commit\n" {
		t.Fatalf("el proyecto en el servidor: %q %v", b, err)
	}
	hf.answer(rec, "hecho en el servidor")
	hf.a.use()
	back, err := hf.local.Back(ctx, app.HandoffBackRequest{ID: rec.ID}, gate(true))
	if err != nil {
		t.Fatal(err)
	}
	if back.Chat != app.ChatReplaced || back.Saved == nil || back.Saved.Rev != 2 || !back.Cleaned || !hf.a.has("hecho en el servidor") {
		t.Fatalf("vuelta: %+v", back)
	}
	if got := hf.a.push(t, app.PushRequest{ProjectDir: hf.a.proj}); len(got.Pushed) != 0 || got.Unchanged != 1 {
		t.Fatalf("tras volver está al día: %+v", got)
	}
}

// TestServerRunNoProject: desde un equipo que no la tiene, sin proyecto: vuelve
// a su carpeta de trabajo y también al workspace.
func TestServerRunNoProject(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.push(t, app.PushRequest{ProjectDir: hf.a.proj})
	hf.a.use()
	mustDo(t, os.RemoveAll(filepath.Join(hf.a.home, ".claude", "projects")))

	dry, err := hf.runs().Run(context.Background(), app.ServerRunRequest{Ref: hoID, NoProject: true, DryRun: true}, gate(true))
	if err != nil || !dry.Preview.NoProject || dry.Preview.Changes != 0 {
		t.Fatalf("simulación: %+v %v", dry, err)
	}
	if _, err := os.Stat(dry.Preview.Root); err == nil {
		t.Fatal("una simulación no crea la carpeta de aquí")
	}
	rec := hf.run(app.ServerRunRequest{Ref: hoID + "@1", NoProject: true}).Record
	if entries, err := os.ReadDir(rec.WorkDir); err != nil || len(entries) != 0 {
		t.Fatalf("la carpeta de allí tiene que estar vacía: %v %v", entries, err)
	}
	mustDo(t, os.WriteFile(filepath.Join(rec.WorkDir, "nota.txt"), []byte("del agente\n"), 0o644))
	hf.answer(rec, "sin proyecto")
	hf.a.use()
	back, err := hf.local.Back(context.Background(), app.HandoffBackRequest{ID: rec.ID}, gate(true))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(rec.Root, "nota.txt")); err != nil || string(b) != "del agente\n" {
		t.Fatalf("lo del agente: %q %v", b, err)
	}
	if back.Chat != app.ChatInstalled || back.Saved == nil || back.Saved.Rev != 2 {
		t.Fatalf("vuelta: %+v", back)
	}
	ls, err := hf.a.graph().Content.Show(context.Background(), app.ServerShowRequest{})
	if err != nil || ls.Spaces[0].Chats[0].Project.Name != filepath.Base(hf.a.proj) {
		t.Fatalf("la conversación sigue siendo de su proyecto: %+v %v", ls, err)
	}
}

// TestServerRunLocalChanged: si la de aquí tiene cosas que no se subieron, al
// volver quedan enteras en una rama.
func TestServerRunLocalChanged(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.push(t, app.PushRequest{ProjectDir: hf.a.proj})
	hf.a.appendTo(hoID, "solo de aqui")
	hf.a.use()
	rec := hf.run(app.ServerRunRequest{Ref: hoID, ProjectDir: hf.a.proj}).Record
	if rec.ChatSHA != "" {
		t.Fatalf("lo de aquí no es la base: %+v", rec)
	}
	hf.answer(rec, "solo de alli")
	hf.a.use()
	back, err := hf.local.Back(context.Background(), app.HandoffBackRequest{ID: rec.ID}, gate(true))
	if err != nil || back.Chat != app.ChatForked || back.ForkID == "" || back.Saved == nil {
		t.Fatalf("vuelta: %+v %v", back, err)
	}
	if !hf.a.has("solo de aqui") || !hf.a.has("solo de alli") {
		t.Fatal("se perdió una de las dos")
	}
}

// TestServerRunLoose: algo suelto se abre con su frase y no vuelve al servidor;
// una skill no vale.
func TestServerRunLoose(t *testing.T) {
	const pass = "frase de lo suelto larga"
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	hf.a.use()
	up, err := hf.a.graph(pass).Loose.Push(ctx, app.LoosePushRequest{IDs: []string{hoID}, ProjectDir: hf.a.proj}, gate(true))
	if err != nil {
		t.Fatal(err)
	}
	id := up.Items[0].ID
	if _, err := hf.runs("otra frase que no es").Run(ctx, app.ServerRunRequest{Ref: id, ProjectDir: hf.a.proj}, gate(true)); err == nil {
		t.Fatal("con otra frase no se abre")
	}
	res, err := hf.runs(pass).Run(ctx, app.ServerRunRequest{Ref: id, ProjectDir: hf.a.proj}, gate(true))
	if err != nil {
		t.Fatal(err)
	}
	if res.Record.Origin != nil || !res.Preview.Run || !strings.EqualFold(res.Record.Chat, hoID) {
		t.Fatalf("suelto: %+v", res.Record)
	}
}

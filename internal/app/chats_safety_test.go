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
	"copysse/internal/infra/lockfile"
)

// meanwhile confirma y, justo antes, hace algo.
type meanwhile func()

func (f meanwhile) Confirm(context.Context, domain.Confirmation) (bool, error) {
	f()
	return true, nil
}

func (w *chatWorld) codexLog(id, cwd, parent string) string {
	rel := "codex/sessions/2026/11/08/rollout-2026-11-08T12-47-02-" + id + ".jsonl"
	w.write(rel, `{"timestamp":"2026-11-08T12:00:00Z","type":"session_meta","payload":{"id":"`+id+`","cwd":"`+cwd+`","parent_thread_id":"`+parent+
		`","timestamp":"2026-11-08T12:00:00Z"}}`+"\n")
	return rel
}

const wSub = "01a1b71e-f79a-7393-8d25-33bb7f3fe999"

// M6: se usa y se cierra entre la vista previa y el sí: la limpieza la deja,
// y dice por qué, y mueve las demás.
func TestPruneStale(t *testing.T) {
	w := newChatWorld(t)
	req := app.PruneRequest{List: app.ChatListRequest{All: true, Target: app.Target{Tool: domain.ToolClaude}, OlderThan: 90 * 24 * time.Hour}}
	res, err := w.chats.Prune(context.Background(), req, meanwhile(func() { w.claude("default", wA, wProj, 0) }))
	if err != nil || len(res.Moved) != 1 || res.Moved[0].Chat != wC || !w.exists(w.log("default", wA, wProj)) {
		t.Fatalf("%+v %v", res, err)
	}
	pv := res.Preview
	if rowIDs(pv.Chats) != "cccc" || len(pv.Kept) != 1 || !errors.Is(pv.Kept[0].Err, app.ErrChatTouched) || pv.Size != pv.Chats[0].Chat.Size {
		t.Errorf("%+v", pv)
	}
	if _, err := w.rm(meanwhile(func() { w.claude("default", wB, wProj, 0) }), wB, wCx); !errors.Is(err, app.ErrChatTouched) || !w.exists(w.log("default", wB, wProj)) {
		t.Errorf("rm: %v", err)
	}
	if l, _, _ := w.store.List(context.Background()); len(l) != 1 {
		t.Errorf("%+v", l)
	}
}

// M6: se usa justo antes de moverla, con todo ya comprobado.
func TestPruneStaleAtTheLastMoment(t *testing.T) {
	ctx := context.Background()
	req := app.PruneRequest{List: app.ChatListRequest{All: true, Target: app.Target{Tool: domain.ToolClaude}, OlderThan: 90 * 24 * time.Hour}}
	at := func(look int, do func(*chatWorld)) *chatWorld {
		w := newChatWorld(t)
		w.onLook = func(n int) {
			if n == look {
				do(w)
			}
		}
		return w
	}
	use := func(w *chatWorld) { w.claude("default", wA, wProj, 0) }
	w := at(3, use)
	if res, err := w.chats.Prune(ctx, req, gate(true)); err != nil || len(res.Moved) != 1 || res.Moved[0].Chat != wC || !w.exists(w.log("default", wA, wProj)) {
		t.Errorf("cambia: %+v %v", res, err)
	}
	// Se abre justo antes: también se queda y se dice.
	w = at(3, func(w *chatWorld) { w.opened(wA) })
	if res, err := w.chats.Prune(ctx, req, gate(true)); err != nil || len(res.Moved) != 1 || len(res.Preview.Kept) != 1 ||
		!errors.Is(res.Preview.Kept[0].Err, app.ErrChatOpen) {
		t.Errorf("se abre: %+v %v", res, err)
	}
	// Con todo movido, el agente vuelve a crear el registro: se para ahí y se
	// dice dónde quedó lo anterior.
	w = at(4, use)
	if _, err := w.chats.Prune(ctx, req, gate(true)); !errors.Is(err, app.ErrChatTouched) || !errors.Is(err, app.ErrTrashLeft) ||
		!w.exists(w.log("default", wA, wProj)) || !w.exists(w.log("default", wC, "/otro")) {
		t.Errorf("recreado: %v", err)
	}
	if l, _, _ := w.store.List(ctx); len(l) != 1 || l[0].Chat != wA || l[0].State() != domain.TrashClash {
		t.Errorf("recreado: %+v", l)
	}
}

// M5: los subagentes de Codex salen en la vista previa; uno traspasado o
// abierto lo impide y uno de otra carpeta no se arrastra.
func TestCodexSubagents(t *testing.T) {
	w := newChatWorld(t)
	sub := w.codexLog(wSub, wProj, wCx)
	main := "codex/sessions/2026/11/07/rollout-2026-11-07T12-47-02-" + wCx + ".jsonl"
	w.recs = []domain.HandoffRecord{{Tool: domain.ToolCodex, Chat: wSub, Server: "vps"}}
	if _, err := w.rm(gate(true), wCx); !errors.Is(err, app.ErrChatHandedOff) || !strings.Contains(err.Error(), wSub[:8]) || !w.exists(sub) || !w.exists(main) {
		t.Errorf("traspasado: %v", err)
	}
	prune := app.PruneRequest{List: app.ChatListRequest{All: true, Target: app.Target{Tool: domain.ToolCodex}, OlderThan: time.Hour}}
	if res, err := w.chats.Prune(context.Background(), prune, gate(true)); err != nil || len(res.Moved) != 0 || len(res.Preview.Kept) != 1 {
		t.Errorf("limpieza: %+v %v", res, err)
	}
	w.recs = nil
	w.procs = []domain.Process{{PID: 5, Argv: []string{"codex"}, Cwd: "/x", FilesKnown: true, Files: []string{w.path(sub)}}}
	if _, err := w.rm(gate(true), wCx); !errors.Is(err, app.ErrChatOpen) || !w.exists(sub) {
		t.Errorf("abierto: %v", err)
	}
	w.procs = nil
	dry, err := w.chats.Remove(context.Background(), app.TrashRequest{Refs: []app.ChatRef{{ID: wCx}}, DryRun: true}, gate(false))
	if err != nil || len(dry.Preview.Chats) != 1 || len(dry.Preview.Chats[0].Subagents) != 1 || dry.Preview.Chats[0].Subagents[0] != wSub {
		t.Fatalf("vista previa: %+v %v", dry, err)
	}
	if _, err := w.rm(gate(true), wCx); err != nil || w.exists(sub) || w.exists(main) {
		t.Error(err)
	}
	far := newChatWorld(t)
	sub = far.codexLog(wSub, "/w/ajeno", wCx)
	far.recs = []domain.HandoffRecord{{Tool: domain.ToolCodex, Chat: wSub, Server: "vps"}}
	res, err := far.rm(gate(true), wCx)
	if err != nil || !far.exists(sub) || far.exists(main) {
		t.Fatalf("de otra carpeta: %v", err)
	}
	told := false
	for _, x := range res.Preview.Warnings {
		told = told || x.Code == domain.WarnLeftBehind && strings.Contains(x.Text, wSub[:8])
	}
	if !told || len(res.Preview.Chats[0].Subagents) != 0 {
		t.Errorf("%+v", res.Preview)
	}
}

// M3: de un agente del que no se pudo ver qué archivos tiene, no se mueve
// nada de su herramienta, trabaje donde trabaje.
func TestUnknownFilesBlock(t *testing.T) {
	w := newChatWorld(t)
	w.procs = []domain.Process{{PID: 5, Argv: []string{"codex"}, Cwd: "/w/otro"}}
	if _, err := w.rm(gate(true), wCx); !errors.Is(err, app.ErrChatOpen) {
		t.Errorf("no se sabe qué tiene abierto: %v", err)
	}
	w.procs[0].FilesKnown = true
	if _, err := w.rm(gate(true), wCx); err != nil {
		t.Errorf("se sabe que trabaja en otro sitio: %v", err)
	}
}

// A3: con la papelera en uso se dice y no se mueve nada.
func TestTrashBusy(t *testing.T) {
	w := newChatWorld(t)
	busy := w.busyStore()
	l, err := lockfile.Acquire(context.Background(), w.store.Dir+".lock", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	if _, err := busy.Remove(context.Background(), app.TrashRequest{Refs: []app.ChatRef{{ID: wA}}}, gate(true)); !errors.Is(err, app.ErrTrashBusy) || !w.exists(w.log("default", wA, wProj)) {
		t.Error(err)
	}
}

// M2 y M4: caducada e incompleta o en conflicto, no se borra y se avisa;
// --partial lo devuelve sin pisar.
func TestHeldAndPartial(t *testing.T) {
	ctx := context.Background()
	w := newChatWorld(t)
	if _, err := w.rm(gate(true), wA); err != nil {
		t.Fatal(err)
	}
	w.stamps()
	w.claude("default", wA, wProj, 0)
	mine, err := os.ReadFile(w.path(w.log("default", wA, wProj)))
	if err != nil {
		t.Fatal(err)
	}
	w.now = w.now.Add(2 * domain.TrashTTL)
	l, err := w.chats.Trash(ctx)
	if err != nil || l.Expired != 0 || len(l.Warnings) != 1 || l.Warnings[0].Code != domain.WarnTrashHeld || l.Entries[0].State() != domain.TrashClash {
		t.Fatalf("%+v %v", l, err)
	}
	for _, id := range []string{wB, wC} {
		res, err := w.rm(gate(true), id)
		if err != nil || res.Expired != 0 {
			t.Fatalf("%+v %v", res, err)
		}
		w.now = w.now.Add(2 * domain.TrashGrace)
	}
	if _, err := w.restore(wA); !errors.Is(err, app.ErrTrashConflict) || !strings.Contains(err.Error(), "--partial") {
		t.Error(err)
	}
	r, err := w.chats.Restore(ctx, app.RestoreRequest{Ref: wA, Partial: true})
	if err != nil || len(r.Aside) != 1 || !strings.HasPrefix(r.Aside[0], w.path(w.log("default", wA, wProj))+".copysse-t-") {
		t.Fatalf("%+v %v", r, err)
	}
	if got, err := os.ReadFile(w.path(w.log("default", wA, wProj))); err != nil || string(got) != string(mine) {
		t.Errorf("se pisó: %v", err)
	}
}

// B8: un manifiesto que nombra algo que no es de una conversación no se
// restaura.
func TestRestoreOwnPathsOnly(t *testing.T) {
	w := newChatWorld(t)
	res, err := w.rm(gate(true), wA)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(w.store.Dir, res.Moved[0].ID)
	p := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	evil := strings.Replace(string(data), res.Moved[0].Files[0].Path, "settings.json", 1)
	if err := os.WriteFile(p, []byte(evil), 0o600); err != nil {
		t.Fatal(err)
	}
	stored := filepath.Join(dir, "files", strings.TrimLeft(w.path("claude-default")[len(filepath.VolumeName(w.dir)):], `/\`), "settings.json")
	if err := os.WriteFile(stored, []byte(`{"hooks":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.restore(wA); err == nil || !strings.Contains(err.Error(), "settings.json") || w.exists("claude-default/settings.json") || !w.exists("cfg/trash/"+res.Moved[0].ID) {
		t.Errorf("restauró lo que no es suyo: %v", err)
	}
}

// N5: lo que no se puede leer se ve y vaciar lo quita con su confirmación.
func TestTrashBroken(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	if _, err := w.rm(gate(true), wA); err != nil {
		t.Fatal(err)
	}
	w.write("cfg/trash/t-20261101-000000-0000000a/files/x.jsonl", "algo")
	l, err := w.chats.Trash(ctx)
	if err != nil || len(l.Entries) != 1 || len(l.Broken) != 1 || len(l.Warnings) != 1 || !strings.Contains(l.Warnings[0].Text, "t-20261101") {
		t.Fatalf("%+v %v", l, err)
	}
	var nc *app.NeedsConfirmation
	if _, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{}, gate(true)); !errors.As(err, &nc) || !nc.Missing[0].Danger ||
		!strings.Contains(nc.Missing[0].Text, "1 conversación y 1 entrada que no se puede leer") {
		t.Fatalf("%v", err)
	}
	r, err := w.chats.EmptyTrash(ctx, app.EmptyTrashRequest{}, gate(false, domain.ConfirmTrashEmpty))
	if err != nil || len(r.Deleted) != 1 || len(r.Broken) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if l, err := w.chats.Trash(ctx); err != nil || len(l.Entries)+len(l.Broken)+len(l.Warnings) != 0 {
		t.Fatalf("%+v %v", l, err)
	}
}

// N8: abrir la app barre lo caducado con la gracia de un día.
func TestSweepTrash(t *testing.T) {
	w := newChatWorld(t)
	ctx := context.Background()
	w.now = time.Now()
	if _, err := w.rm(gate(true), wA); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{0, 0, 1} {
		w.now = w.now.Add([]time.Duration{31 * 24 * time.Hour, time.Hour, 24 * time.Hour}[i])
		if n, err := w.chats.SweepTrash(ctx); err != nil || n != want {
			t.Errorf("%d: %d %v", i, n, err)
		}
	}
}

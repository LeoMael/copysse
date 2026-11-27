package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Pruebas de regresión de la revisión de la corrección de la fase 3
// (AUDITORIA_FASE3.md, N-4 e I3) de punta a punta.

// record es el traspaso guardado aquí.
func (hf *handoffFlow) record(id string) domain.HandoffRecord {
	hf.t.Helper()
	ls, err := hf.local.Status(context.Background(), app.HandoffStatusRequest{All: true})
	for _, l := range ls {
		if l.Record.ID == id {
			return l.Record
		}
	}
	hf.t.Fatalf("no está el traspaso %s: %v", id, err)
	return domain.HandoffRecord{}
}

// TestKeptBackRebases (N-4): tras una vuelta con --keep-remote, lo traído es
// la base de la siguiente (git y rsync): el servidor puede seguir cambiando
// la misma línea sin que salga un conflicto.
func TestKeptBackRebases(t *testing.T) {
	for _, kind := range []string{domain.SnapshotGit, domain.SnapshotRsync} {
		t.Run(kind, func(t *testing.T) {
			hf := newHandoffFlow(t)
			hf.project()
			rec := hf.start(app.HandoffRequest{Auth: domain.HandoffAuthNone, Snapshot: kind})
			a := filepath.Join(rec.WorkDir, "a.txt")
			mustDo(t, os.WriteFile(a, []byte("uno\nDOS\ntres\n"), 0o644))
			if _, err := hf.back(app.HandoffBackRequest{ID: rec.ID, KeepRemote: true}); err != nil {
				t.Fatal(err)
			}
			if got := hf.record(rec.ID).Snapshot; got.Kind != kind || got.Commit == rec.Snapshot.Commit &&
				got.Manifest["a.txt"] == rec.Snapshot.Manifest["a.txt"] {
				t.Fatalf("la base no cambió: %+v", got)
			}
			mustDo(t, os.WriteFile(a, []byte("uno\nDOS otra vez\ntres\n"), 0o644))
			res, err := hf.back(app.HandoffBackRequest{ID: rec.ID})
			if err != nil || len(res.Merge.Conflicts) > 0 || !res.Cleaned {
				t.Fatalf("segunda vuelta: %+v %v", res, err)
			}
			if b, _ := os.ReadFile(filepath.Join(hf.a.proj, "a.txt")); !strings.Contains(string(b), "DOS otra vez") {
				t.Fatalf("no se trajo la segunda vuelta: %s", b)
			}
		})
	}
}

// TestCleanBusySameCount (I3 y N-4 por el camino Busy): si el agente cambia
// un archivo que ya había cambiado (los mismos cambios en número), la
// limpieza lo nota por la huella y no borra nada; la vuelta siguiente parte
// de lo ya traído y no da conflicto.
func TestCleanBusySameCount(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	rec := hf.start(app.HandoffRequest{Auth: domain.HandoffAuthNone})
	c := filepath.Join(rec.WorkDir, "c.txt")
	mustDo(t, os.WriteFile(c, []byte("v1\n"), 0o644))
	hf.link.afterPack = func(string) { mustDo(t, os.WriteFile(c, []byte("v2\n"), 0o644)) }
	if _, err := hf.back(app.HandoffBackRequest{ID: rec.ID}); !errorsIs(err, app.ErrHubLocked) {
		t.Fatalf("limpieza tras cambiar el contenido: %v", err)
	}
	if got := hf.record(rec.ID); !got.Kept || got.Snapshot.Commit == rec.Snapshot.Commit {
		t.Fatalf("tras Busy: %+v", got)
	}
	hf.link.afterPack = nil
	res, err := hf.back(app.HandoffBackRequest{ID: rec.ID})
	if err != nil || len(res.Merge.Conflicts) > 0 || !res.Cleaned {
		t.Fatalf("otra vuelta: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(hf.a.proj, "c.txt")); string(b) != "v2\n" {
		t.Fatalf("c.txt: %q", b)
	}
}

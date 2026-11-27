package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestWithFileGoesButNeverReturns: un --with-file que no es sensible
// (notas.txt, sin seguimiento) y uno ignorado (x/conf.yml) llegan al
// servidor con 0600 fuera de la foto, y al volver no se escriben aquí
// aunque el agente los cambie y haga commit de ellos (con rsync, además, no
// se borran: no están en el manifiesto de ida). Que la vuelta git los deje
// en Held si un servidor hostil los manda está en gitsnap (TestGitBackHidden).
func TestWithFileGoesButNeverReturns(t *testing.T) {
	for _, kind := range []string{domain.SnapshotGit, domain.SnapshotRsync} {
		t.Run(kind, func(t *testing.T) {
			hf := newHandoffFlow(t)
			hf.project()
			p := hf.a.proj
			mustDo(t, os.MkdirAll(filepath.Join(p, "x"), 0o700),
				os.WriteFile(filepath.Join(p, "notas.txt"), []byte("de aquí\n"), 0o644),
				os.WriteFile(filepath.Join(p, "x", "conf.yml"), []byte("local: 1\n"), 0o600))
			files := []string{filepath.Join(p, "notas.txt"), filepath.Join(p, "x", "conf.yml")}
			rec := hf.start(app.HandoffRequest{Snapshot: kind, Auth: "none", Files: files}, domain.ConfirmWithFile)
			if !slices.Equal(rec.Snapshot.WithFiles, []string{"notas.txt", "x/conf.yml"}) {
				t.Fatalf("la foto no guarda los --with-file: %+v", rec.Snapshot)
			}
			for _, rel := range []string{"notas.txt", "x/conf.yml"} {
				if fi, err := os.Stat(filepath.Join(rec.WorkDir, rel)); err != nil || fi.Mode().Perm() != 0o600 {
					t.Fatalf("%s en el servidor: %v %v", rel, fi, err)
				}
				mustDo(t, os.WriteFile(filepath.Join(rec.WorkDir, rel), []byte("DEL SERVIDOR\n"), 0o600))
			}
			if kind == domain.SnapshotGit {
				runGit(t, rec.WorkDir, "add", "-f", "notas.txt", "x/conf.yml")
				runGit(t, rec.WorkDir, "commit", "-qm", "el agente sube los --with-file")
			}
			if _, err := hf.back(app.HandoffBackRequest{ID: rec.ID}); err != nil {
				t.Fatal(err)
			}
			for rel, want := range map[string]string{"notas.txt": "de aquí\n", "x/conf.yml": "local: 1\n"} {
				if b, err := os.ReadFile(filepath.Join(p, rel)); err != nil || string(b) != want {
					t.Errorf("%s aquí: %q %v (tenía que seguir igual)", rel, b, err)
				}
			}
		})
	}
}

// TestHistoryOnlyWithGit: --history con la foto rsync es un error de uso,
// y con git la vista previa y la foto lo llevan.
func TestHistoryOnlyWithGit(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	hf.a.use()
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", Snapshot: domain.SnapshotRsync, History: true}
	if _, err := hf.local.Start(t.Context(), req, gate(true)); !errorsIs(err, app.ErrUsage) {
		t.Fatalf("--history con rsync: %v", err)
	}
	rec := hf.start(app.HandoffRequest{Auth: "none", History: true})
	if !rec.Snapshot.History {
		t.Fatalf("la foto no lleva la historia: %+v", rec.Snapshot)
	}
}

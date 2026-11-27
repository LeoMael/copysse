package codex

import (
	"context"
	"path/filepath"
	"testing"
)

// TestSessionPurgeShellSnapshots (B4 de la auditoría de la fase 3): la
// limpieza también borra las fotos del shell (shell_snapshots/<id>.*.sh),
// las imágenes generadas (generated_images/<id>) y la marca de la TUI de
// las conversaciones de la carpeta de trabajo, pero no las de un id que
// también tiene un rollout en otra carpeta (una copia: son de las dos).
func TestSessionPurgeShellSnapshots(t *testing.T) {
	home, cwd := fakeHome(t, t.TempDir())
	write(t, filepath.Join(home, SessionsDir, "2026/11/09/rollout-2026-11-09T09-00-00-"+idMain2+".jsonl"),
		rolloutOld(idMain2, "/otra/carpeta", "copia"))
	p, err := (&Tool{}).SessionPurge(context.Background(), account("default", home), cwd, idMain)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range p.Match {
		if m.Dir != filepath.Join(home, shellSnapshots) || m.Suffix != ".sh" {
			t.Fatalf("match: %+v", m)
		}
		got[m.Prefix] = true
	}
	if !got[idMain+"."] || got[idMain2+"."] || got[idOld+"."] {
		t.Fatalf("fotos del shell: %v", got)
	}
	paths := map[string]bool{}
	for _, x := range p.Paths {
		paths[x] = true
	}
	for _, d := range []string{"generated_images", "tui-thread-reference-capabilities"} {
		if !paths[filepath.Join(home, d, idMain)] || paths[filepath.Join(home, d, idMain2)] {
			t.Errorf("%s: %v", d, p.Paths)
		}
	}
}

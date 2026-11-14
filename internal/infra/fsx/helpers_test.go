package fsx

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"copysse/internal/fsplan"
)

func write(t *testing.T, p, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func missing(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Lstat(p); err == nil {
		t.Errorf("%s no debería existir", p)
	}
}

// snapshot devuelve ruta → contenido ("<dir>" para carpetas) de todo root.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		switch {
		case d.IsDir():
			out[rel] = "<dir>"
		case d.Type()&fs.ModeSymlink != 0:
			l, _ := os.Readlink(p)
			out[rel] = "-> " + l
		default:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			out[rel] = string(b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameSnapshot(t *testing.T, a, b map[string]string) {
	t.Helper()
	if len(a) != len(b) {
		t.Errorf("snapshots distintos: %v\n%v", a, b)
		return
	}
	for k, v := range a {
		if b[k] != v {
			t.Errorf("%s: %q != %q", k, v, b[k])
		}
	}
}

func wantPerm(t *testing.T, p string, perm fs.FileMode) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != perm {
		t.Errorf("%s: permisos %v, want %v", p, fi.Mode().Perm(), perm)
	}
}

// applyWith ejecuta el plan con un Mover cuyo Rename es fn (fallos
// inyectados sin variables globales).
func applyWith(t *testing.T, fn func(src, dst string) error, o fsplan.ApplyOptions, ops ...fsplan.Op) (*fsplan.Result, error) {
	t.Helper()
	return Applier{Mover: Mover{Rename: fn}}.Apply(context.Background(), fsplan.Plan{Ops: ops}, o)
}

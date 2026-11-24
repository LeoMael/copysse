package apptest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// importPath cubre apptest y sus subpaquetes de apoyo (exttest).
const importPath = `"copysse/internal/app/apptest`

// selfDir es el árbol de apptest: sus propios subpaquetes de apoyo pueden
// importar apptest.
const selfDir = "internal/app/apptest/"

// TestOnlyImportedByTests falla si un archivo de producción (que no acaba en
// _test.go) importa apptest o uno de sus subpaquetes, salvo los del propio
// árbol de apptest.
func TestOnlyImportedByTests(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == "node_modules" || n == "testdata" || (strings.HasPrefix(n, ".") && p != root) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		if rel, err := filepath.Rel(root, p); err == nil && strings.HasPrefix(filepath.ToSlash(rel), selfDir) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), importPath) {
			t.Errorf("%s importa apptest, que es solo para pruebas", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// repoRoot sube desde la carpeta del paquete hasta la del go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no encontré go.mod")
		}
		dir = parent
	}
}

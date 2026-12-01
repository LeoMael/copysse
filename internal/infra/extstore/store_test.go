package extstore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/fsx"
)

var ctx = context.Background()

func skillAt(t *testing.T, dir, name string) domain.ExtTrashed {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(name), 0o644); err != nil {
		t.Fatal(err)
	}
	return domain.ExtTrashed{Tool: domain.ToolClaude, Account: "default", Kind: domain.ExtSkill, Name: name, Scope: domain.ScopeAccount,
		Path: p, DeletedAt: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
}

func entries(t *testing.T, dir string) int {
	t.Helper()
	l, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return len(l)
}

// Todas o ninguna: si la segunda falla, la primera vuelve a su sitio.
func TestPutRollback(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	a, b := skillAt(t, home, "a"), skillAt(t, home, "b")
	boom := errors.New("bloqueado")
	tr := Trash{Dir: root, Mover: fsx.Mover{Rename: func(src, dst string) error {
		if src == b.Path {
			return boom
		}
		return os.Rename(src, dst)
	}}}
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{a, b}); !errors.Is(err, boom) {
		t.Fatalf("%v", err)
	}
	for _, p := range []string{a.Path, b.Path} {
		if _, err := os.Stat(filepath.Join(p, "SKILL.md")); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	if n := entries(t, root); n != 0 {
		t.Errorf("quedan %d entradas", n)
	}
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{skillAt(t, home, "c"), {Path: filepath.Join(home, "no"), Tool: domain.ToolClaude}}); err == nil {
		t.Fatal("una que no existe")
	}
	if _, err := os.Stat(filepath.Join(home, "c", "SKILL.md")); err != nil || entries(t, root) != 0 {
		t.Fatalf("%v", err)
	}
}

// Otro disco: se copia y se borra el original, con sus permisos; y vuelve.
func TestPutCrossDevice(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	a := skillAt(t, home, "a")
	if err := os.WriteFile(filepath.Join(a.Path, "x.sh"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("SKILL.md", filepath.Join(a.Path, "enlace")); err != nil {
		t.Skip(err)
	}
	tr := Trash{Dir: root, Mover: fsx.Mover{Rename: func(src, dst string) error {
		return &os.LinkError{Op: "rename", Old: src, New: dst, Err: errCrossDevice}
	}}}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{a})
	if err != nil {
		t.Skipf("sin EXDEV en este sistema: %v", err)
	}
	if _, err := os.Lstat(a.Path); !os.IsNotExist(err) {
		t.Fatalf("sigue el original: %v", err)
	}
	if err := tr.RestoreExt(ctx, out[0].ID, a.Path, false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(a.Path, "x.sh")); err != nil || fi.Mode().Perm() != 0o755 {
		t.Fatalf("%v %v", fi, err)
	}
	if l, err := os.Readlink(filepath.Join(a.Path, "enlace")); err != nil || l != "SKILL.md" {
		t.Fatalf("%q %v", l, err)
	}
}

func TestRestoreNeverOverwrites(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root}
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{skillAt(t, home, "a")})
	if err != nil {
		t.Fatal(err)
	}
	again := skillAt(t, home, "a")
	if err := tr.RestoreExt(ctx, out[0].ID, again.Path, false); !errors.Is(err, fsplan.ErrExists) {
		t.Fatalf("%v", err)
	}
	// Ni a través de un enlace roto que ocupe su sitio.
	if err := os.RemoveAll(again.Path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "nada"), again.Path); err == nil {
		if err := tr.RestoreExt(ctx, out[0].ID, again.Path, false); !errors.Is(err, fsplan.ErrExists) {
			t.Fatalf("enlace: %v", err)
		}
	}
	if n := entries(t, root); n != 1 {
		t.Fatalf("la entrada tenía que seguir: %d", n)
	}
}

// Los ids son nombres de carpeta: nada que no sea uno de los nuestros.
func TestHostileIDs(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ext-trash")
	out := filepath.Join(filepath.Dir(root), "fuera")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	tr := Trash{Dir: root}
	for _, id := range []string{"", ".", "..", "../fuera", "x-20261130-100000-0123456g", "/etc", `..\fuera`} {
		if err := tr.DeleteExt(ctx, []string{id}); err == nil {
			t.Errorf("borrar %q", id)
		}
		if err := tr.RestoreExt(ctx, id, filepath.Join(out, "x"), false); err == nil {
			t.Errorf("restaurar %q", id)
		}
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
}

func TestListAndDelete(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ext-trash")
	tr := Trash{Dir: root}
	if l, ws, err := tr.ListExt(ctx); err != nil || len(l)+len(ws) != 0 {
		t.Fatalf("vacía: %v %v %v", l, ws, err)
	}
	a := skillAt(t, home, "a")
	// Dentro, una carpeta sin permiso de escritura: también se puede borrar.
	if err := os.Mkdir(filepath.Join(a.Path, "ro"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.Path, "ro", "x"), nil, 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(a.Path, "ro"), 0o500); err != nil {
		t.Fatal(err)
	}
	b := skillAt(t, home, "b")
	b.DeletedAt = b.DeletedAt.Add(time.Hour)
	out, err := tr.PutExt(ctx, []domain.ExtTrashed{a, b})
	if err != nil {
		t.Fatal(err)
	}
	l, _, err := tr.ListExt(ctx)
	if err != nil || len(l) != 2 || l[0].Name != "b" || l[0].Path != b.Path {
		t.Fatalf("%+v %v", l, err)
	}
	// Una entrada sin su contenido es un aviso, no se pierde de vista.
	if err := os.RemoveAll(filepath.Join(root, out[1].ID, "data")); err != nil {
		t.Fatal(err)
	}
	if l, ws, _ := tr.ListExt(ctx); len(l) != 1 || len(ws) != 1 || !strings.Contains(ws[0].Text, out[1].ID) {
		t.Fatalf("%v %v", l, ws)
	}
	if err := tr.DeleteExt(ctx, []string{out[0].ID, out[1].ID}); err != nil || entries(t, root) != 0 {
		t.Fatalf("%v", err)
	}
}

func TestFavorites(t *testing.T) {
	f := Favorites{Path: filepath.Join(t.TempDir(), "c", "fav.json")}
	if l, err := f.LoadFavorites(ctx); err != nil || len(l) != 0 {
		t.Fatalf("%v %v", l, err)
	}
	want := []domain.ExtRef{{Kind: domain.ExtSkill, Name: "Uno"}}
	if err := f.SaveFavorites(ctx, want); err != nil {
		t.Fatal(err)
	}
	if l, err := f.LoadFavorites(ctx); err != nil || len(l) != 1 || l[0] != want[0] {
		t.Fatalf("%v %v", l, err)
	}
	if err := os.WriteFile(f.Path, []byte(`{"format":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := f.LoadFavorites(ctx); err == nil {
		t.Fatal("otro formato")
	}
}

// Sin carpeta dada, todo va a la de configuración.
func TestDefaultPlaces(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "cfg"))
	t.Setenv("APPDATA", filepath.Join(home, "cfg"))
	if err := (Favorites{}).SaveFavorites(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if l, err := (Favorites{}).LoadFavorites(ctx); err != nil || len(l) != 0 {
		t.Fatalf("%v %v", l, err)
	}
	tr := Trash{NewID: func(time.Time) string { return "x-20261130-100000-00000001" }}
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{skillAt(t, home, "a")}); err != nil {
		t.Fatal(err)
	}
	if l, _, err := tr.ListExt(ctx); err != nil || len(l) != 1 {
		t.Fatalf("%v %v", l, err)
	}
	// Un id repetido no pisa la entrada que hay.
	if _, err := tr.PutExt(ctx, []domain.ExtTrashed{skillAt(t, home, "b")}); err == nil {
		t.Fatal("id repetido")
	}
	if err := os.WriteFile(filepath.Join(home, "big"), make([]byte, maxMeta+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSmall(filepath.Join(home, "big")); err == nil {
		t.Fatal("meta demasiado grande")
	}
	done, cancel := context.WithCancel(ctx)
	cancel()
	if err := tr.RestoreExt(done, "x-20261130-100000-00000001", filepath.Join(home, "a"), false); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}

package secretwrite

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func checkPerm(t *testing.T, p string) {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) {
		t.Errorf("permisos de %s: %v %v", p, fi, err)
	}
}

// testWriter crea respaldos bajo root y cuenta las llamadas al hook.
func testWriter(t *testing.T, hooked *int) (Writer, string) {
	t.Helper()
	root := t.TempDir()
	return Writer{
		Backup: func() (string, error) { return os.MkdirTemp(root, "bk-") },
		Hook:   func(f *os.File) (*os.File, error) { *hooked++; return f, nil },
	}, root
}

func TestReplaceWithBackup(t *testing.T) {
	hooked := 0
	w, root := testWriter(t, &hooked)
	p := filepath.Join(t.TempDir(), ".codex-x", "auth.json")
	bk, err := w.ReplaceWithBackup(p, []byte("uno"))
	if err != nil || bk != "" || read(t, p) != "uno" || hooked != 1 {
		t.Fatalf("archivo nuevo: %q %v hook=%d", bk, err, hooked)
	}
	checkPerm(t, p)
	bk, err = w.ReplaceWithBackup(p, []byte("dos"))
	if err != nil || read(t, p) != "dos" || read(t, bk) != "uno" || hooked != 3 {
		t.Fatalf("reemplazo: %q %v hook=%d", bk, err, hooked)
	}
	if !strings.HasPrefix(bk, root) || filepath.Base(bk) != "codex-x-auth.json" {
		t.Errorf("respaldo en %s", bk)
	}
	checkPerm(t, bk)
}

func TestReplaceWithoutBackupDirKeepsOriginal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(p, []byte("viejo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Writer{}).ReplaceWithBackup(p, []byte("nuevo")); !errors.Is(err, ErrNoBackupDir) {
		t.Errorf("sin Backup: %v", err)
	}
	failing := Writer{Backup: func() (string, error) { return "", errors.New("disco lleno") }}
	if _, err := failing.ReplaceWithBackup(p, []byte("nuevo")); err == nil || !strings.Contains(err.Error(), "disco lleno") {
		t.Errorf("respaldo fallido: %v", err)
	}
	if read(t, p) != "viejo" {
		t.Error("si el respaldo falla, el original no se toca")
	}
}

func TestHookErrorAborts(t *testing.T) {
	w := Writer{Hook: func(f *os.File) (*os.File, error) { return f, errors.New("acl") }}
	p := filepath.Join(t.TempDir(), "s")
	if _, err := w.ReplaceWithBackup(p, []byte("x")); err == nil {
		t.Error("un hook fallido debe abortar")
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("no debe quedar nada escrito: %v", err)
	}
}

func TestWriteNewAndBackupData(t *testing.T) {
	hooked := 0
	w, _ := testWriter(t, &hooked)
	p := filepath.Join(t.TempDir(), "nuevo")
	if err := w.WriteNew(p, []byte("a")); err != nil || read(t, p) != "a" {
		t.Fatalf("WriteNew: %v", err)
	}
	if err := w.WriteNew(p, []byte("b")); err == nil || read(t, p) != "a" {
		t.Error("WriteNew no debe pisar un archivo existente")
	}
	bk, err := w.BackupData("../claude-x.token", []byte("tok"))
	if err != nil || filepath.Base(bk) != "-claude-x.token" || read(t, bk) != "tok" || hooked != 2 {
		t.Fatalf("BackupData: %q %v hook=%d", bk, err, hooked)
	}
	checkPerm(t, bk)
	if bk, err := w.BackupData("..", []byte("x")); err != nil || filepath.Base(bk) != "secreto" {
		t.Errorf("nombre vacío: %q %v", bk, err)
	}
}

func TestBackupName(t *testing.T) {
	cases := map[string]string{
		filepath.Join("h", ".claude-w", ".credentials.json"): "claude-w-credentials.json",
		filepath.Join("h", ".codex", "auth.json"):            "codex-auth.json",
	}
	for in, want := range cases {
		if got := BackupName(in); got != want {
			t.Errorf("BackupName(%q) = %q, quiero %q", in, got, want)
		}
	}
	if got := SafeName(`a/b\c:d`); got != "a-b-c-d" {
		t.Errorf("SafeName = %q", got)
	}
}

func TestWritePrivateRestrictsDir(t *testing.T) {
	hooked := 0
	w, _ := testWriter(t, &hooked)
	var dirs []string
	w.DirHook = func(dir string) error { dirs = append(dirs, dir); return nil }
	p := filepath.Join(t.TempDir(), "nueva", "tok")
	if err := w.WritePrivate(p, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if read(t, p) != "a" || hooked != 1 || len(dirs) != 1 || dirs[0] != filepath.Dir(p) {
		t.Fatalf("contenido %q, hook %d, carpetas %v", read(t, p), hooked, dirs)
	}
	checkPerm(t, p)
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(filepath.Dir(p)); err != nil || fi.Mode().Perm() != 0o700 {
			t.Errorf("carpeta nueva: %v %v", fi, err)
		}
	}
	w.DirHook = func(string) error { return errors.New("sin ACL") }
	if err := w.WritePrivate(p, []byte("b")); err == nil || read(t, p) != "a" {
		t.Errorf("un DirHook que falla no debe escribir: %v", err)
	}
}

func TestReplaceKeepsDirPerms(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permisos Unix")
	}
	hooked := 0
	w, _ := testWriter(t, &hooked)
	w.DirHook = func(string) error { t.Error("Replace no debe tocar la carpeta"); return nil }
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "c")
	if err := w.Replace(p, []byte("y")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o755 || hooked != 1 {
		t.Errorf("carpeta %v, hook %d", fi.Mode().Perm(), hooked)
	}
	checkPerm(t, p)
}

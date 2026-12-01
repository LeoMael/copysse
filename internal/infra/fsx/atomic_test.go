package fsx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"copysse/internal/fsplan"
)

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sub", "a.json")
	if err := WriteAtomic(p, []byte("uno"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(p, []byte("dos"), 0); err != nil {
		t.Fatal(err)
	}
	if got := read(t, p); got != "dos" {
		t.Errorf("contenido %q", got)
	}
	wantPerm(t, p, 0o600)
	if n := len(snapshot(t, filepath.Join(dir, "sub"))); n != 2 {
		t.Errorf("quedaron temporales: %v", snapshot(t, dir))
	}
}

func TestWriteAtomicReadOnlyPermStillReplaceable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ro")
	for _, s := range []string{"a", "b"} {
		if err := WriteAtomic(p, []byte(s), 0o400); err != nil {
			t.Fatal(err)
		}
	}
	if read(t, p) != "b" {
		t.Error("no se reemplazó")
	}
	wantPerm(t, p, 0o400)
}

func TestWriteAtomicHookError(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x")
	err := WriteAtomicHook(p, []byte("s"), 0o600, func(f *os.File) (*os.File, error) {
		return f, errors.New("acl")
	})
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if len(snapshot(t, dir)) != 1 {
		t.Errorf("quedaron restos: %v", snapshot(t, dir))
	}
}

func TestWriteExclusive(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "n")
	if err := WriteExclusive(p, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantPerm(t, p, 0o644)
	if err := WriteExclusive(p, []byte("b"), 0o644); !errors.Is(err, fs.ErrExist) {
		t.Errorf("err = %v, want ErrExist", err)
	}
	if read(t, p) != "a" {
		t.Error("se pisó el archivo")
	}
	if runtime.GOOS != "windows" {
		target := filepath.Join(dir, "target")
		link := filepath.Join(dir, "link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := WriteExclusive(link, []byte("x"), 0o600); err == nil {
			t.Error("siguió el enlace simbólico")
		}
		missing(t, target)
	}
	hp := filepath.Join(dir, "h")
	err := WriteExclusiveHook(hp, []byte("a"), 0, func(f *os.File) (*os.File, error) { return f, errors.New("no") })
	if err == nil {
		t.Error("se esperaba error del hook")
	}
	missing(t, hp)
}

func exdev(src, dst string) error {
	return &os.LinkError{Op: "rename", Old: src, New: dst, Err: syscall.EXDEV}
}

func TestMoveAside(t *testing.T) {
	dir := t.TempDir()
	src := write(t, filepath.Join(dir, "a", "f.txt"), "hola")
	bk := filepath.Join(dir, "bk")
	got, err := MoveAside(src, bk, filepath.Join("x", "f.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(bk, "x", "f.txt") || read(t, got) != "hola" {
		t.Errorf("MoveAside = %q", got)
	}
	missing(t, src)
	write(t, src, "otra")
	if _, err := MoveAside(src, bk, filepath.Join("x", "f.txt")); !errors.Is(err, fsplan.ErrExists) {
		t.Errorf("pisó un respaldo: %v", err)
	}
	if _, err := MoveAside(src, bk, "../fuera"); err == nil {
		t.Error("aceptó una ruta con ..")
	}
	if read(t, src) != "otra" {
		t.Error("el original cambió")
	}
}

func TestMoveAsideEXDEVFallback(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "tree")
	write(t, filepath.Join(src, "a.txt"), "A")
	write(t, filepath.Join(src, "sub", "b.txt"), "B")
	if runtime.GOOS != "windows" {
		if err := os.Symlink("a.txt", filepath.Join(src, "ln")); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, d := range []string{filepath.Join(src, "sub"), src} {
		if err := os.Chtimes(d, old, old); err != nil {
			t.Fatal(err)
		}
	}
	before := snapshot(t, src)
	got, err := Mover{Rename: exdev}.MoveAside(src, filepath.Join(dir, "bk"), "tree")
	if err != nil {
		t.Fatal(err)
	}
	sameSnapshot(t, before, snapshot(t, got))
	missing(t, src)
	// Las carpetas conservan su fecha: lo que las midió antes no las da por
	// cambiadas si vuelven.
	for _, d := range []string{got, filepath.Join(got, "sub")} {
		if fi, err := os.Stat(d); err != nil || !fi.ModTime().Equal(old) {
			t.Errorf("%s: %v %v", d, fi.ModTime(), err)
		}
	}
}

func TestMoveAsideOtherErrorKeepsOriginal(t *testing.T) {
	dir := t.TempDir()
	src := write(t, filepath.Join(dir, "f"), "x")
	m := Mover{Rename: func(string, string) error { return &os.LinkError{Err: syscall.EPERM} }}
	if _, err := m.MoveAside(src, filepath.Join(dir, "bk"), "f"); err == nil {
		t.Fatal("se esperaba error")
	}
	if read(t, src) != "x" {
		t.Error("el original desapareció")
	}
}

func TestRenameRetry(t *testing.T) {
	transient := errors.New("compartido")
	calls, slept := 0, 0
	m := Mover{
		IsTransient: func(err error) bool { return errors.Is(err, transient) },
		RetryDelays: []time.Duration{time.Hour, time.Hour, time.Hour},
		Sleep:       func(time.Duration) { slept++ },
		Rename: func(src, dst string) error {
			calls++
			if calls < 3 {
				return transient
			}
			return nil
		},
	}
	if err := m.renameRetry("a", "b"); err != nil || calls != 3 || slept != 2 {
		t.Errorf("err=%v calls=%d slept=%d", err, calls, slept)
	}
	calls = -10
	if err := m.renameRetry("a", "b"); !errors.Is(err, transient) || calls != -6 {
		t.Errorf("sin agotar reintentos: err=%v calls=%d", err, calls)
	}
}

func TestBackupRel(t *testing.T) {
	cases := map[string]string{
		"/home/u/.claude/a.jsonl": filepath.Join("home", "u", ".claude", "a.jsonl"),
	}
	if runtime.GOOS == "windows" {
		cases = map[string]string{
			`C:\Users\u\a.jsonl`:   `C\Users\u\a.jsonl`,
			`\\srv\share\d\x.json`: `srv_share\d\x.json`,
		}
	}
	for in, want := range cases {
		if got := backupRel(in); got != want || !filepath.IsLocal(got) {
			t.Errorf("backupRel(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMoverDefaults(t *testing.T) {
	m := NewMover()
	if m.Rename == nil || m.IsTransient == nil || m.Sleep == nil || len(m.RetryDelays) == 0 {
		t.Fatalf("NewMover sin valores por defecto: %+v", m)
	}
	m.RetryDelays[0] = time.Hour
	if DefaultRetryDelays()[0] == time.Hour {
		t.Error("DefaultRetryDelays comparte el slice entre Movers")
	}
	none := Mover{RetryDelays: []time.Duration{}, IsTransient: func(error) bool { return true }}
	calls := 0
	none.Rename = func(string, string) error { calls++; return errors.New("x") }
	if err := none.renameRetry("a", "b"); err == nil || calls != 1 {
		t.Errorf("slice vacío = sin reintentos: err=%v calls=%d", err, calls)
	}
}

func TestWriteAtomicUsesMover(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	m := Mover{Rename: func(string, string) error { return errors.New("disco lleno") }}
	if err := m.WriteAtomicHook(p, []byte("x"), 0, nil); err == nil {
		t.Fatal("se esperaba el error inyectado")
	}
	missing(t, p)
	ents, _ := os.ReadDir(filepath.Dir(p))
	if len(ents) != 0 {
		t.Errorf("quedó el temporal: %v", ents)
	}
}

// Entre discos, dst solo existe cuando la copia está entera, y el original
// que cambia mientras se copia no se borra.
func TestMoveAcrossWhole(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "tree")
	old := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := errors.Join(os.MkdirAll(src, 0o755), os.WriteFile(filepath.Join(src, "f"), []byte("x"), 0o640),
		os.Chtimes(filepath.Join(src, "f"), old, old)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/no/existe", filepath.Join(src, "enlace")); err != nil {
		t.Skip(err)
	}
	far := Mover{Rename: exdev, Part: ".parte-"}
	got, err := far.MoveAside(src, filepath.Join(dir, "bk"), "tree")
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(got, "f")); err != nil || !fi.ModTime().Equal(old) || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o640 {
		t.Errorf("%v %v", fi, err)
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, "bk")); len(ents) != 1 {
		t.Errorf("quedó una copia a medias: %v", ents)
	}
	// La copia falla: ni destino ni restos, y el original entero.
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		return
	}
	if err := os.Chmod(filepath.Join(got, "f"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := far.MoveAside(got, filepath.Join(dir, "bk2"), "tree"); err == nil {
		t.Error("copió lo que no se puede leer")
	}
	if ents, _ := os.ReadDir(filepath.Join(dir, "bk2")); len(ents) != 0 {
		t.Errorf("quedó %v", ents)
	}
	if _, err := os.Lstat(filepath.Join(got, "f")); err != nil {
		t.Error(err)
	}
}

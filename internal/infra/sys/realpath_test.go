package sys

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRealPath(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(filepath.Join(real, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "enlace")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("sin enlaces simbólicos:", err)
	}
	cases := map[string]string{
		link:                                   real,
		filepath.Join(link, "sub"):             filepath.Join(real, "sub"),
		filepath.Join(link, "no", "existe"):    filepath.Join(real, "no", "existe"),
		filepath.Join(base, "nada", "tampoco"): filepath.Join(base, "nada", "tampoco"),
	}
	for in, want := range cases {
		if got, err := RealPath(in); err != nil || got != want {
			t.Errorf("RealPath(%s) = %q %v, want %q", in, got, err, want)
		}
	}
}

func TestIsWindowsPath(t *testing.T) {
	for p, want := range map[string]bool{`C:\x`: true, "d:/y": true, "/home": false, "C:": false, "1:/x": false} {
		if got := IsWindowsPath(p); got != want {
			t.Errorf("IsWindowsPath(%q) = %v", p, got)
		}
	}
}

func TestFilesAndTempWorkDir(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir, done, err := TempWorkDir("copysse-test-")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "a")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := (Files{}).Remove(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("no se borró")
	}
	if err := done(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("la carpeta temporal sigue ahí")
	}
	if IsTerminal(nil) {
		t.Error("nil no es una terminal")
	}
	if err := (Runner{}).RunInteractive(context.Background(), Cmd{Bin: "no-existe-copysse-xyz"}); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("ejecutable ausente: %v", err)
	}
}

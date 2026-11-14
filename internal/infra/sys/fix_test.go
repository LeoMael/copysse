package sys

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCLIBeside(t *testing.T) {
	app, home := t.TempDir(), t.TempDir()
	exe := filepath.Join(app, "copysse-desktop")
	name := "copysse"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	c := CLIBeside{Executable: func() (string, error) { return exe, nil }, Home: func() (string, error) { return home, nil }}
	if _, _, ok := c.Source(); ok {
		t.Fatal("sin binario al lado no hay nada que instalar")
	}
	if err := os.WriteFile(filepath.Join(app, name), []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	src, dst, ok := c.Source()
	if !ok || src != filepath.Join(app, name) || dst != filepath.Join(home, ".local", "bin", name) {
		t.Fatalf("Source = %q %q %v", src, dst, ok)
	}
	// La propia CLI no se ofrece instalarse encima de sí misma.
	self := CLIBeside{Executable: func() (string, error) { return src, nil }, Home: c.Home}
	if _, _, ok := self.Source(); ok {
		t.Error("la CLI se ofrece a sí misma")
	}
}

func TestChmoder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permisos Unix")
	}
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := (Chmoder{}).Chmod(p, 0o600); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos %o", fi.Mode().Perm())
	}
}

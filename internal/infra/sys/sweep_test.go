package sys

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// R8: al arrancar se borran las carpetas copysse-hub-* antiguas de este
// usuario, pero nunca un enlace, otra cosa ni una que aún se usa.
func TestSweepStale(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-2 * time.Hour)
	mk := func(name string, files ...string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			fp := filepath.Join(p, f)
			if err := os.MkdirAll(filepath.Dir(fp), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fp, []byte("en claro"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(fp, old, old); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	stale := mk("copysse-hub-1", "a/x.copysse")
	busy := mk("copysse-hub-2", "x.copysse.part")
	other := mk("copysse-ext-1", "x")
	victim := mk("fuera", "importante")
	for _, p := range []string{stale, filepath.Join(stale, "a"), busy, other, victim} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	// En la que se usa, algo cambió hace poco.
	if err := os.Chtimes(filepath.Join(busy, "x.copysse.part"), time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink(victim, filepath.Join(dir, "copysse-hub-enlace")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "copysse-hub-archivo"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if n := SweepStale(dir, "copysse-hub-", time.Hour, time.Now()); n != 1 {
		t.Fatalf("borradas: %d", n)
	}
	if _, err := os.Lstat(stale); !os.IsNotExist(err) {
		t.Fatal("la antigua sigue")
	}
	for _, p := range []string{busy, other, filepath.Join(victim, "importante"), filepath.Join(dir, "copysse-hub-archivo")} {
		if _, err := os.Lstat(p); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
	}
	if SweepStale(filepath.Join(dir, "no-existe"), "copysse-hub-", time.Hour, time.Now()) != 0 {
		t.Fatal("sin carpeta no hay nada que borrar")
	}
}

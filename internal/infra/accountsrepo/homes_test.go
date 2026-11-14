package accountsrepo

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHomes(t *testing.T) {
	home := sandbox(t)
	h := Homes{}
	d := filepath.Join(home, "sub", ".claude-x")
	if ok, err := h.Exists(ctx, d); ok || err != nil {
		t.Fatalf("Exists antes: %v %v", ok, err)
	}
	if err := h.Create(ctx, d); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(d); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o700) {
		t.Fatalf("carpeta: %v %v", fi, err)
	}
	if err := h.Create(ctx, d); !errors.Is(err, os.ErrExist) {
		t.Fatalf("crear dos veces: %v", err)
	}
	if err := h.Create(ctx, "rel"); err == nil {
		t.Fatal("ruta relativa aceptada")
	}
	if ok, _ := h.Exists(ctx, d); !ok {
		t.Fatal("Exists después")
	}

	write(t, filepath.Join(d, "settings.json"), "{}", 0o644)
	dst, err := h.Archive(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d); err == nil {
		t.Fatal("la carpeta original sigue ahí")
	}
	if !strings.HasPrefix(dst, filepath.Join(home, ".local", "state", "copysse", "backups")) || filepath.Base(dst) != ".claude-x" {
		t.Fatalf("respaldo fuera de XDG_STATE_HOME: %s", dst)
	}
	if _, err := os.Stat(filepath.Join(dst, "settings.json")); err != nil {
		t.Fatal("el contenido no está en el respaldo")
	}
}

func TestArchiveFallback(t *testing.T) {
	home := sandbox(t)
	d := filepath.Join(home, ".claude-y")
	write(t, filepath.Join(d, "a"), "x", 0o600)
	h := Homes{NewBackupDir: func() (string, error) { return "", errors.New("sin respaldo") }}
	dst, err := h.Archive(ctx, d)
	if err != nil || !strings.HasPrefix(dst, d+".removed-") {
		t.Fatalf("%s %v", dst, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "a")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Archive(ctx, filepath.Join(home, "no-existe")); err == nil {
		t.Fatal("archivar algo inexistente sin error")
	}
}

func TestDiscard(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	h := Homes{NewBackupDir: func() (string, error) { return os.MkdirTemp(base, "bk-") }}

	empty := filepath.Join(base, ".x-vacia")
	if err := os.MkdirAll(filepath.Join(empty, "hooks", "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if bk, err := h.Discard(ctx, empty); err != nil || bk != "" {
		t.Fatalf("vacía: %q %v", bk, err)
	}
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Fatal("la carpeta vacía sigue ahí")
	}

	full := filepath.Join(base, ".x-llena")
	if err := os.MkdirAll(full, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(full, "a"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	bk, err := h.Discard(ctx, full)
	if err != nil || bk == "" {
		t.Fatalf("llena: %q %v", bk, err)
	}
	if b, err := os.ReadFile(filepath.Join(bk, "a")); err != nil || string(b) != "x" {
		t.Fatalf("no se archivó: %q %v", b, err)
	}
	if bk, err := h.Discard(ctx, filepath.Join(base, "no-existe")); err != nil || bk != "" {
		t.Fatalf("inexistente: %q %v", bk, err)
	}
	if _, err := h.Discard(ctx, "relativa"); err == nil {
		t.Fatal("ruta relativa sin error")
	}
}

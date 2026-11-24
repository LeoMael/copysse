package extfs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsUnder(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "a", "b")
	for p, want := range map[string]bool{
		root:                           true,
		filepath.Join(root, "c", "d"):  true,
		filepath.Join(root, "..", "x"): false,
		filepath.Join(string(filepath.Separator), "a", "bc"): false,
		filepath.Join(string(filepath.Separator), "z"):       false,
	} {
		if got := IsUnder(root, p); got != want {
			t.Errorf("IsUnder(%q, %q) = %v", root, p, got)
		}
	}
	if IsUnder(root, "relativa") {
		t.Error("una ruta relativa no está dentro de una absoluta")
	}
}

func TestReadLimited(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "s.md")
	if err := os.WriteFile(small, []byte("hola"), 0o640); err != nil {
		t.Fatal(err)
	}
	data, err := ReadLimited(small, 4)
	if err != nil || string(data) != "hola" {
		t.Fatalf("ReadLimited = %q, %v", data, err)
	}
	if _, mode, err := ReadLimitedMode(small, 4); err != nil || mode != 0o640 {
		t.Errorf("ReadLimitedMode = %v, %v", mode, err)
	}
	if _, err := ReadLimited(small, 3); !errors.Is(err, ErrTreeTooLarge) {
		t.Errorf("pasa del límite: %v", err)
	}
	if _, err := ReadLimited(dir, 10); err == nil || !strings.Contains(err.Error(), "no es un archivo normal") {
		t.Errorf("una carpeta no se lee: %v", err)
	}
	if _, err := ReadLimited(filepath.Join(dir, "no"), 10); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("inexistente = %v", err)
	}
}

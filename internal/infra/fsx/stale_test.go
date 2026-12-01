package fsx

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Lo que dejó junto al destino una instalación que murió a medias se borra al
// preparar otra ahí; lo de una en marcha y lo que solo se parece, no.
func TestStaleStages(t *testing.T) {
	dir := t.TempDir()
	dead := filepath.Join(dir, stagePrefix+"12345")
	write(t, filepath.Join(dead, "d", "1"), "en claro")
	write(t, filepath.Join(dead, ".copysse-scratch"), "copysse: carpeta temporal "+filepath.Base(dead)+"\n")
	write(t, filepath.Join(dead, ".copysse-lock"), "")
	mine := filepath.Join(dir, stagePrefix+"mia", "d", "1")
	write(t, mine, "del usuario")
	old := time.Now().Add(-48 * time.Hour)
	for p := mine; p != dir; p = filepath.Dir(p) {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	a, b := newStager(false), newStager(false)
	pa, err := a.newPath(filepath.Join(dir, "x"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, pa, "a")
	if _, err := b.newPath(filepath.Join(dir, "sub", "y")); err != nil {
		t.Fatal(err)
	}
	missing(t, dead)
	if read(t, pa) != "a" {
		t.Error("se borró la de una instalación en marcha")
	}
	a.cleanup()
	b.cleanup()
	if read(t, mine) != "del usuario" {
		t.Error("se borró una del usuario")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("queda %v", ents)
	}
}

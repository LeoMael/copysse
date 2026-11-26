package app_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
)

// Los paquetes en claro (al subir y al bajar) viven en carpetas temporales
// que se borran siempre: tras subir, tras bajar y también cuando la
// instalación falla después de descifrar.
func TestHubFlowLeavesNoPlaintext(t *testing.T) {
	f := newFlow(t)
	tmp := filepath.Join(f.root, "tmp")
	mustDo(t, os.MkdirAll(tmp, 0o700))
	t.Setenv("TMPDIR", tmp)
	a, b := f.machine("A"), f.machine("B")
	a.add(t)
	b.add(t)
	a.chat(flowID, "hola desde A")
	a.push(t, app.PushRequest{})
	assertEmpty(t, tmp, "tras subir")
	// B no puede escribir sus conversaciones: falla tras descifrar.
	projects := filepath.Join(b.home, ".claude", "projects")
	mustDo(t, os.MkdirAll(projects, 0o700), os.Chmod(projects, 0o500))
	t.Cleanup(func() { _ = os.Chmod(projects, 0o700) })
	_, err := b.graph().Hub.Pull(context.Background(), app.PullRequest{ProjectDir: b.proj}, gate(true))
	if err == nil || !strings.Contains(err.Error(), "instalar") {
		t.Fatalf("la instalación tenía que fallar: %v", err)
	}
	assertEmpty(t, tmp, "tras fallar la instalación")
	mustDo(t, os.Chmod(projects, 0o700))
	b.pull(t, app.PullRequest{})
	assertEmpty(t, tmp, "tras bajar")
	if !b.has("hola desde A") {
		t.Fatal("B no tiene la conversación")
	}
}

func assertEmpty(t *testing.T, dir, when string) {
	t.Helper()
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("%s quedó en la carpeta temporal: %v", when, left)
	}
}

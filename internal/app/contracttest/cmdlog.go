package contracttest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// logCommands pone primero en el PATH un ejecutable por cada nombre que
// anota cada llamada ("nombre: carpeta: argumentos", una por línea) en el
// archivo que devuelve. git siempre falla (como fuera de un repo); los demás
// pasan la llamada al ejecutable que había antes en el PATH o, si no había,
// fallan. Son scripts sh: no sirve en Windows.
func logCommands(t testing.TB, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "llamadas.log")
	for _, name := range names {
		next := "exit 1"
		if orig, err := exec.LookPath(name); err == nil && name != "git" && !strings.Contains(orig, "'") {
			next = "exec '" + orig + "' \"$@\""
		}
		script := "#!/bin/sh\necho \"" + name + ": $PWD: $*\" >> '" + log + "'\n" + next + "\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// loggedCalls devuelve las llamadas anotadas en log ("" = ninguna).
func loggedCalls(t testing.TB, log string) []string {
	t.Helper()
	calls, err := readCalls(log)
	if err != nil {
		t.Fatalf("leer %s: %v", log, err)
	}
	return calls
}

func readCalls(log string) ([]string, error) {
	if log == "" {
		return nil, nil
	}
	b, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if s := strings.TrimSpace(string(b)); s != "" {
		return strings.Split(s, "\n"), nil
	}
	return nil, nil
}

package main

import (
	"strings"
	"testing"
)

// La CLI del grupo: ayuda, acciones desconocidas y usos que no valen dan el
// código 2 con un solo objeto v:1; push --team sin unirse no sube nada.
func TestTeamCLI(t *testing.T) {
	hubCLI(t)
	if code, _, out := jsonRun(t, "", "team", "help"); code != 0 || !strings.Contains(out, "team_share") ||
		!strings.Contains(out, "copysse-EQUIPO") {
		t.Fatalf("ayuda: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "team", "borrar"); code != 2 || !strings.Contains(out, "acción desconocida") {
		t.Fatalf("acción desconocida: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "team", "init"); code != 2 || !strings.Contains(out, "uso: copysse team init EQUIPO") {
		t.Fatalf("sin grupo: %d %s", code, out)
	}
	for _, args := range [][]string{
		{"team", "init", "Mal", "--json"},
		{"team", "join", "acme", "--json"},
		{"push", "--team", "acme", "--json"},
		{"push", "--account", "--team", "acme", "--json"},
		{"server", "setup", "admin@vps", "--member", "ana", "--json"},
	} {
		code, obj, out := jsonRun(t, "", args...)
		e, _ := obj["error"].(map[string]any)
		if code != 2 || e["code"] != "usage" {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
	if code, obj, out := jsonRun(t, "", "team", "ls", "--json"); code != 0 || len(obj["data"].(map[string]any)["teams"].([]any)) != 0 {
		t.Fatalf("team ls sin grupos: %d %s", code, out)
	}
}

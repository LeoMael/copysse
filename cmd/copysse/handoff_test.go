package main

import (
	"strings"
	"testing"
)

// TestHandoffUsage: la ayuda, los errores de uso (código 2) y un status
// sin traspasos.
func TestHandoffUsage(t *testing.T) {
	isolate(t)
	if code, _, text := jsonRun(t, "", "handoff"); code != 0 || !strings.Contains(text, "copysse handoff back") {
		t.Fatalf("ayuda: %d %s", code, text)
	}
	for _, args := range [][]string{{"handoff", "vps", "a", "b"}, {"handoff", "status", "a", "b"}, {"handoff", "back", "a", "b"},
		{"handoff", "quit"}, {"handoff", "clean", "no-es-un-id"}, {"handoff", "--opcion-que-no-existe"}} {
		if code, _, text := jsonRun(t, "", args...); code != 2 {
			t.Errorf("%v: %d %s", args, code, text)
		}
	}
	code, obj, _ := jsonRun(t, "", "handoff", "status", "--json")
	if d, _ := obj["data"].(map[string]any); code != 0 || d["handoffs"] == nil {
		t.Fatalf("status vacío: %d %v", code, obj)
	}
	if code, obj, _ := jsonRun(t, "", "handoff", "back", "--json"); code != 2 || obj["error"].(map[string]any)["code"] != "usage" {
		t.Fatalf("back sin traspasos: %d %v", code, obj)
	}
	if code, _, text := jsonRun(t, "", "help"); code != 0 || !strings.Contains(text, "copysse handoff ...") {
		t.Fatalf("la ayuda general no nombra handoff: %s", text)
	}
}

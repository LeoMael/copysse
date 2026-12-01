package main

import (
	"strings"
	"testing"
)

// TestServerSessionCommands: con el ssh falso (el «servidor» es otro HOME, sin
// copysse), sessions dice lo que falta y qué hacer, y las cuentas subidas se
// listan y se borran con su código.
func TestServerSessionCommands(t *testing.T) {
	hubCLI(t)
	if code, _, out := jsonRun(t, "frase-larga-de-prueba\n", "server", "add", "vps", "leo@vps", "--passphrase-stdin", "--json"); code != 0 {
		t.Fatalf("add: %d %s", code, out)
	}
	code, obj, out := jsonRun(t, "", "server", "sessions", "--json")
	d, _ := obj["data"].(map[string]any)
	if code != 0 || d["handoffs"] == nil || d["copysse"] == nil {
		t.Fatalf("sessions: %d %s", code, out)
	}
	for _, args := range [][]string{{"session", "stop", "claude:77@1"}, {"session", "rm", "nada"}, {"session", "attach", "nada"}} {
		code, _, out := jsonRun(t, "", append(append([]string{"server"}, args...), "--json")...)
		if code != 2 && code != 6 {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
	code, obj, out = jsonRun(t, "", "server", "check", "--json")
	d, _ = obj["data"].(map[string]any)
	cp, _ := d["copysse"].(map[string]any)
	user, _ := d["user"].(map[string]any)
	if code != 0 || cp["here"] == nil || cp["state"] == nil || user["name"] == nil || d["agents"] == nil || d["tmux"] == nil || d["free"] == nil {
		t.Fatalf("check: %d %s", code, out)
	}
	code, obj, out = jsonRun(t, "", "server", "account", "ls", "--json")
	if d, _ = obj["data"].(map[string]any); code != 0 || d["server"] != "vps" || len(d["accounts"].([]any)) != 0 {
		t.Fatalf("account ls: %d %s", code, out)
	}
	if code, _, out = jsonRun(t, "", "server", "account", "rm", "d-00000000", "-y", "--json"); code != 2 {
		t.Fatalf("account rm: %d %s", code, out)
	}
	code, obj, out = jsonRun(t, "", "server", "show", "--json")
	d, _ = obj["data"].(map[string]any)
	if code != 0 || d["accounts"] == nil || d["skills"] == nil {
		t.Fatalf("show: %d %s", code, out)
	}
	for _, args := range [][]string{{"server", "session"}, {"server", "account"}, {"device", "help"}} {
		if code, _, out := jsonRun(t, "", args...); code != 0 || !strings.Contains(out, "copysse") {
			t.Errorf("ayuda %v: %d %s", args, code, out)
		}
	}
}

// TestDeviceCommands: el nombre se guarda la primera vez y el de antes queda
// como alias.
func TestDeviceCommands(t *testing.T) {
	hubCLI(t)
	_, obj, out := jsonRun(t, "", "device", "--json")
	first, _ := obj["data"].(map[string]any)
	if first["id"] == "" || first["name"] == "" || first["aliases"] == nil {
		t.Fatalf("device: %s", out)
	}
	code, obj, out := jsonRun(t, "", "device", "rename", "mi", "portátil", "--json")
	d, _ := obj["data"].(map[string]any)
	if code != 0 || d["name"] != "mi portátil" || d["previous"] != first["name"] || d["id"] != first["id"] {
		t.Fatalf("rename: %d %s", code, out)
	}
	if code, _, out := jsonRun(t, "", "device"); code != 0 || !strings.Contains(out, "mi portátil") {
		t.Fatalf("texto: %d %s", code, out)
	}
}

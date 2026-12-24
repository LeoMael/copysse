package main

import (
	"strings"
	"testing"
)

// TestHubBadOptionsJSON: con --json, una opción que no existe (o un uso
// malo) también es un sobre de error con el nombre de la orden y código 2;
// sin él, texto.
func TestHubBadOptionsJSON(t *testing.T) {
	hubCLI(t)
	for _, cmd := range []string{"push", "pull", "server add", "server setup", "server ls", "server show", "server chat rm", "server chat show",
		"server rm", "server check", "server key", "team init", "team join", "team ls", "team repair", "handoff",
		"handoff status", "handoff back", "server sessions", "server session attach", "server session stop", "server session rm",
		"server account ls", "server account rm", "server summary", "server run", "space ls", "space new", "space open", "space pair", "space rm", "loose ls",
		"loose rm", "device", "device rename"} {
		args := append(strings.Fields(cmd), "--no-existe")
		code, obj, out := jsonRun(t, "", append(args, "--json")...)
		e, _ := obj["error"].(map[string]any)
		if code != 2 || obj["ok"] != false || obj["cmd"] != cmd || e["code"] != "usage" || !strings.Contains(e["text"].(string), "no-existe") {
			t.Errorf("%s --json: %d %s", cmd, code, out)
		}
		if code, _, out := jsonRun(t, "", args...); code != 2 || strings.Contains(out, `"v":1`) {
			t.Errorf("%s: %d %s", cmd, code, out)
		}
	}
	for cmd, args := range map[string][]string{"server": {"server", "nada"}, "server chat": {"server", "chat", "nada"}, "team": {"team", "nada"},
		"server add": {"server", "add", "uno"}, "server show": {"server", "show", "sobra"},
		"server session": {"server", "session", "nada"}, "server account": {"server", "account", "nada"}, "device": {"device", "nada"},
		"server sessions": {"server", "sessions", "sobra"}, "server session stop": {"server", "session", "stop"},
		"server account rm": {"server", "account", "rm", "a", "b"}, "device rename": {"device", "rename", "a@b"},
		"space": {"space", "nada"}, "loose": {"loose", "nada"}, "space new": {"space", "new", "x"}, "space open": {"space", "open"},
		"loose rm": {"loose", "rm"}, "push": {"push", "--no-delivery-passphrase"}, "pull": {"pull", "--no-delivery-passphrase"}} {
		code, obj, out := jsonRun(t, "", append(args, "--json")...)
		if e, _ := obj["error"].(map[string]any); code != 2 || obj["cmd"] != cmd || e["code"] != "usage" {
			t.Errorf("%v: %d %s", args, code, out)
		}
	}
	// M1: una frase que se iba a ignorar en silencio.
	for _, cmd := range []string{"push", "pull"} {
		code, obj, out := jsonRun(t, "frase\n", cmd, "--account", "--no-delivery-passphrase", "--passphrase-stdin", "--json")
		if e, _ := obj["error"].(map[string]any); code != 2 || e["code"] != "usage" || !strings.Contains(out, "no van juntos") {
			t.Errorf("%s: frase y sin frase a la vez: %d %s", cmd, code, out)
		}
	}
}

package main

import (
	"strings"
	"testing"
)

// TestHelpActions: la ayuda general nombra todas las acciones de server y de
// team, y la de cada una también.
func TestHelpActions(t *testing.T) {
	_, _, general := jsonRun(t, "", "help")
	line := func(cmd string) string {
		for _, l := range strings.Split(general, "\n") {
			if strings.HasPrefix(l, "  copysse "+cmd+" ...") {
				return l
			}
		}
		t.Fatalf("falta copysse %s en\n%s", cmd, general)
		return ""
	}
	check := func(cmd, help, action string) {
		if !strings.Contains(line(cmd), " "+action) || !strings.Contains(help, "copysse "+cmd+" "+action) {
			t.Errorf("falta %s %s", cmd, action)
		}
	}
	for a := range serverActions {
		check("server", serverHelp, a)
	}
	for a := range teamActions {
		check("team", teamHelp, a)
	}
	if strings.Contains(general, "{{") {
		t.Fatalf("sin rellenar:\n%s", general)
	}
}

// TestHelpSubcommands: account y session tienen su ayuda, con las mismas
// órdenes que la general.
func TestHelpSubcommands(t *testing.T) {
	_, _, general := jsonRun(t, "", "help")
	for cmd, actions := range map[string][]string{"account": {"add", "login", "list", "remove", "use", "creds"},
		"session": {"list", "info", "show", "rm", "prune", "trash", "export", "import"}} {
		for _, ask := range []string{"help", "-h", "--help"} {
			code, _, out := jsonRun(t, "", cmd, ask)
			if code != 0 || strings.Contains(out, "{{") || !strings.HasPrefix(out, "copysse "+cmd+" — ") {
				t.Fatalf("%s %s: %d %s", cmd, ask, code, out)
			}
			for _, a := range actions {
				if want := "copysse " + cmd + " " + a; !strings.Contains(out, want) || !strings.Contains(general, want) {
					t.Errorf("%s %s: falta %q", cmd, ask, want)
				}
			}
		}
		if cmd == "session" && (!strings.Contains(general, "tapa lo que copysse reconoce") || strings.Contains(general, "tapa lo tuyo")) {
			t.Error("la ayuda de --share promete de más")
		}
		if code, _, out := jsonRun(t, "", cmd, "nada"); code != 1 || !strings.Contains(out, "copysse "+cmd+" help") {
			t.Errorf("%s nada: %d %s", cmd, code, out)
		}
	}
}

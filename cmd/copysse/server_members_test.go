package main

import "testing"

// --list-members y --max-store son de un grupo: sin --team, o mezclados con
// lo que cambia algo, es un error de uso (código 2) antes de conectarse.
func TestServerSetupTeamFlagsUsage(t *testing.T) {
	hubCLI(t)
	for _, args := range [][]string{
		{"server", "setup", "admin@h", "--list-members", "--json"},
		{"server", "setup", "admin@h", "--team", "acme", "--list-members", "--remove-member", "ana", "--json"},
		{"server", "setup", "admin@h", "--team", "acme", "--list-members", "--max-store", "1G", "--json"},
		{"server", "setup", "admin@h", "--team", "acme", "--max-store", "mucho", "--accept", "server_setup", "--json"},
		{"server", "setup", "admin@h", "--team", "acme", "--adopt", "--json"},
	} {
		code, obj, out := jsonRun(t, "", args...)
		if code != 2 {
			t.Errorf("%v: código %d %s", args, code, out)
			continue
		}
		if e, _ := obj["error"].(map[string]any); e["code"] != "usage" {
			t.Errorf("%v: %v", args, obj)
		}
	}
}

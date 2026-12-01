package sys

import (
	"testing"

	"copysse/internal/domain"
)

// B5: el nombre (argv[0]) lo elige quien arranca el proceso; el ejecutable de
// verdad tiene que concordar.
func TestIsCommand(t *testing.T) {
	for exe, want := range map[string]bool{"": true, "/home/u/.local/share/claude/versions/2.1.332": true, "/usr/bin/node": true,
		"/opt/x/claude": true, "/opt/x/claude (deleted)": true, "/opt/.claude-wrapped": true, `C:\x\Claude.exe`: true,
		"/n/node_modules/@a/claude-code/vendor/cc": true,
		"/usr/bin/sleep": false, "/usr/bin/sleep (deleted)": false, "/usr/bin/vim": false, "/bin/bash": false} {
		if got := IsCommand(domain.Process{Argv: []string{"claude"}, Exe: exe}, "claude", "@a/claude-code"); got != want {
			t.Errorf("exe %s: %v", exe, got)
		}
	}
	if IsCommand(domain.Process{Argv: []string{"node", "/usr/bin/claude"}, Exe: "/usr/bin/sleep"}, "claude", "@a/claude-code") {
		t.Error("un node que no lo es")
	}
	for _, argv := range [][]string{{"claude", "mcp", "serve"}, {"node", "--x", "/n/@a/claude-code/cli.js", "mcp", "serve"}} {
		if got := CommandArgs(domain.Process{Argv: argv}); len(got) != 2 || got[0] != "mcp" {
			t.Errorf("%v: %v", argv, got)
		}
	}
	if !RunsCommand(domain.Process{Argv: []string{"claude"}, Exe: "/usr/bin/sleep"}, "claude", "@a/claude-code") {
		t.Error("ante la duda, para no borrar nada, sí lo es")
	}
	if CommandArgs(domain.Process{}) != nil {
		t.Error("sin argumentos")
	}
}

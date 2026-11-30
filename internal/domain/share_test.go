package domain

import (
	"reflect"
	"testing"
)

func TestIsPersonalPath(t *testing.T) {
	for p, want := range map[string]bool{
		"CLAUDE.md": true, "/h/.claude/CLAUDE.md": true, `C:\w\CLAUDE.local.md`: true, "a/AGENTS.md": true, "AGENTS.override.md": true,
		"/h/.claude/projects/-home-u-r/memory/nota.md": true, `C:\Users\u\.claude-2\projects\C--w\memory\a.md`: true,
		"/h/.claude/projects/-h-r/0a/session-memory/summary.md": true, "/r/.claude/rules/go.md": true,
		"/h/.codex/memories/a.md": true, "/h/.claude/agent-memory/x/MEMORY.md": true,
		"": false, "/r/docs/agents.md": false, "/r/MY-CLAUDE.md": false, "/r/src/memory/pool.go": false, "/r/README.md": false,
		"/r/projects/x/memory/pool.go": false, "/r/.claude/worktrees/w/src/memory/pool.go": false, "texto\nCLAUDE.md": false,
		"/h/.claude/skills/x/SKILL.md": false,
	} {
		if got := IsPersonalPath(p); got != want {
			t.Errorf("%q: %v", p, got)
		}
	}
}

// B3: por tipo, no por totales.
func TestSecretsGrew(t *testing.T) {
	before := []SecretCount{{Kind: "a", Count: 5}, {Kind: "b", Count: 1}}
	if got := SecretsGrew(before, []SecretCount{{Kind: "a", Count: 1}, {Kind: "b", Count: 2}}); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("%v", got)
	}
	if got := SecretsGrew(before, before); got != nil {
		t.Errorf("%v", got)
	}
}

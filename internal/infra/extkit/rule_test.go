package extkit

import (
	"testing"

	"copysse/internal/domain"
)

func TestIsGlobalRule(t *testing.T) {
	cases := []struct {
		tool domain.ToolID
		name string
		want bool
	}{
		{domain.ToolClaude, "instructions", true},
		{domain.ToolClaude, "CLAUDE.md", true},
		{domain.ToolCodex, "AGENTS.md", true},
		{"", "GEMINI.md", true},
		{domain.ToolAgy, "instructions", true},
		{domain.ToolAgy, "GEMINI.md", true},
		{domain.ToolAgy, "AGENTS.md", false},
		{domain.ToolAgy, "agents", false},
		{domain.ToolAgy, "config-GEMINI.md", false},
		{domain.ToolAgy, "estilo", false},
		{domain.ToolCodex, "instructions-override", false},
		{domain.ToolClaude, "estilo", false},
	}
	for _, c := range cases {
		p := domain.ExtPayload{Ext: domain.Extension{Tool: c.tool, Kind: domain.ExtRule, Name: c.name}}
		if got := IsGlobalRule(p); got != c.want {
			t.Errorf("IsGlobalRule(%s, %q) = %v, se espera %v", c.tool, c.name, got, c.want)
		}
	}
}

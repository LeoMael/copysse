package codex

import (
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Cada ExtInstallItem lleva el alcance donde queda instalado: $CODEX_HOME
// (account), ~/.agents/skills (machine) o el proyecto.
func TestExtWriteItemScope(t *testing.T) {
	e := newExtEnv(t)
	skill := skillPayload(domain.ToolClaude, "s", map[string]string{"SKILL.md": skillMd("s", "d")})
	prompt := payloadOf(domain.ToolClaude, domain.ExtCommand, "p", map[string]string{"p.md": "---\ndescription: d\n---\nx\n"})
	rule := rulePayload(domain.ToolClaude, domain.ExtNameInstructions, "reglas\n")
	cases := []struct {
		name string
		req  app.ExtInstallRequest
		want map[string]domain.ExtScope
	}{
		{"cuenta", app.ExtInstallRequest{}, map[string]domain.ExtScope{
			"skill:s": domain.ScopeAccount, "command:p": domain.ScopeAccount, "rule:instructions": domain.ScopeAccount}},
		{"agents-dir", app.ExtInstallRequest{Options: map[string]bool{app.OptCodexAgentsDir: true}}, map[string]domain.ExtScope{
			"skill:s": domain.ScopeMachine, "command:p": domain.ScopeAccount, "rule:instructions": domain.ScopeAccount}},
		{"machine", app.ExtInstallRequest{Scope: domain.ScopeMachine}, map[string]domain.ExtScope{"skill:s": domain.ScopeMachine}},
		{"proyecto", app.ExtInstallRequest{Scope: domain.ScopeProject, Project: e.project}, map[string]domain.ExtScope{"skill:s": domain.ScopeProject}},
	}
	for _, c := range cases {
		plan := e.plan(t, c.req, skill, prompt, rule)
		for key, want := range c.want {
			if got := item(t, plan, key).Scope; got != want {
				t.Errorf("%s: %s tiene Scope %q, se espera %q", c.name, key, got, want)
			}
		}
	}
}

// instructions y los nombres antiguos van a AGENTS.md; instructions-override
// a AGENTS.override.md; cualquier otra regla no tiene archivo en Codex.
func TestExtWriteRuleNames(t *testing.T) {
	e := newExtEnv(t)
	for name, file := range map[string]string{
		domain.ExtNameInstructions: "AGENTS.md", "CLAUDE.md": "AGENTS.md", "GEMINI.md": "AGENTS.md",
		ruleOverrideName: ruleOverrideFile, "AGENTS.override.md": ruleOverrideFile,
	} {
		plan := e.plan(t, app.ExtInstallRequest{}, rulePayload(domain.ToolClaude, name, "reglas\n"))
		it := plan.Summary.Items[0]
		if it.Action != app.ExtInstall || it.Dest != filepath.Join(e.acc.Home, file) {
			t.Errorf("%s: %+v", name, it)
		}
	}
	plan := e.plan(t, app.ExtInstallRequest{}, rulePayload(domain.ToolAgy, "estilo", "reglas\n"))
	if it := plan.Summary.Items[0]; it.Action != app.ExtUnsupported || len(plan.Install.Ops) != 0 {
		t.Errorf("otra regla no va a AGENTS.md: %+v", it)
	}
}

// Los nombres antiguos de las reglas siguen sirviendo para leerlas.
func TestExtReadRuleLegacyRefs(t *testing.T) {
	e := newExtEnv(t)
	write(t, filepath.Join(e.acc.Home, "AGENTS.md"), "# a\n")
	write(t, filepath.Join(e.acc.Home, "AGENTS.override.md"), "# o\n")
	for name, want := range map[string]string{
		domain.ExtNameInstructions: "# a\n", "AGENTS.md": "# a\n", ruleOverrideName: "# o\n", "AGENTS.override.md": "# o\n"} {
		ps, _ := e.read(t, userRef(domain.ExtRule, name))
		if string(ps[0].Files[0].Data) != want {
			t.Errorf("%s = %q", name, ps[0].Files[0].Data)
		}
	}
}

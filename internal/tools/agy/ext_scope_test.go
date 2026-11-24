package agy

import (
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Todo lo que agy instala queda en ~/.gemini/config: alcance machine.
func TestExtWriteItemScope(t *testing.T) {
	g := newGem(t)
	cmd := foreignPayload(domain.ToolClaude, domain.ExtCommand, "hola", pfile("hola.md", "---\ndescription: d\n---\nx\n"))
	skill := foreignPayload(domain.ToolClaude, domain.ExtSkill, "alpha", pfile("SKILL.md", skillMD("alpha", "d")))
	rule := foreignPayload(domain.ToolClaude, domain.ExtRule, domain.ExtNameInstructions, pfile("instructions.md", "reglas\n"))
	pl := plan(t, g, app.ExtInstallRequest{}, cmd, skill, rule)
	if len(pl.Summary.Items) != 3 {
		t.Fatalf("items = %+v", pl.Summary.Items)
	}
	for _, it := range pl.Summary.Items {
		if it.Scope != domain.ScopeMachine {
			t.Errorf("%s tiene Scope %q", it.Key, it.Scope)
		}
	}
}

// instructions y los nombres antiguos van a GEMINI.md, sin frontmatter; una
// regla de otra herramienta con otro nombre va a config/rules.
func TestExtWriteInstructionsName(t *testing.T) {
	for _, name := range []string{domain.ExtNameInstructions, "CLAUDE.md", "AGENTS.md", "GEMINI.md"} {
		g := newGem(t)
		pl := plan(t, g, app.ExtInstallRequest{}, foreignPayload(domain.ToolCodex, domain.ExtRule, name, pfile("x.md", "reglas\n")))
		if it := pl.Summary.Items[0]; it.Action != app.ExtInstall || it.Dest != filepath.Join(g.root, "GEMINI.md") {
			t.Errorf("%s: %+v", name, it)
		}
	}
	g := newGem(t)
	pl := plan(t, g, app.ExtInstallRequest{}, foreignPayload(domain.ToolCodex, domain.ExtRule, "instructions-override", pfile("x.md", "reglas\n")))
	if it := pl.Summary.Items[0]; it.Dest != g.cfg("rules", "instructions-override.md") {
		t.Errorf("otra regla va a rules/: %+v", it)
	}
}

// El nombre antiguo GEMINI.md sigue sirviendo para leer la regla.
func TestExtReadInstructionsLegacyRef(t *testing.T) {
	g := newGem(t)
	write(t, filepath.Join(g.root, "GEMINI.md"), "reglas\n")
	for _, name := range []string{domain.ExtNameInstructions, "GEMINI.md"} {
		ps, _, err := New().ReadExtensions(bg, g.acc, []domain.ExtRef{{Kind: domain.ExtRule, Name: name}})
		if err != nil || len(ps) != 1 || ps[0].Ext.Name != domain.ExtNameInstructions {
			t.Errorf("%s: %v, %+v", name, err, ps)
		}
	}
}

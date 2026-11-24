package claude

import (
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Cada ExtInstallItem lleva el alcance donde queda instalado: la cuenta, o
// el proyecto con Scope project.
func TestExtWriteItemScope(t *testing.T) {
	base := isolate(t)
	a, b := extHome(t, base, "a"), newAccount(base, "b")
	proj := filepath.Join(base, "src", "proy")
	tool := newTestTool(t, nil)
	ps := []domain.ExtPayload{readExt(t, tool, a, domain.ExtSkill, "beta"), readExt(t, tool, a, domain.ExtCommand, "hola"),
		readExt(t, tool, a, domain.ExtRule, domain.ExtNameInstructions)}
	for name, tc := range map[string]struct {
		req  app.ExtInstallRequest
		want domain.ExtScope
	}{
		"cuenta":   {app.ExtInstallRequest{}, domain.ScopeAccount},
		"proyecto": {app.ExtInstallRequest{Scope: domain.ScopeProject, Project: proj}, domain.ScopeProject},
	} {
		plan := planExt(t, tool, b, ps, tc.req)
		if len(plan.Summary.Items) != len(ps) {
			t.Fatalf("%s: items = %+v", name, plan.Summary.Items)
		}
		for _, it := range plan.Summary.Items {
			if it.Scope != tc.want {
				t.Errorf("%s: %s tiene Scope %q, se espera %q", name, it.Key, it.Scope, tc.want)
			}
		}
	}
}

// La regla global se acepta con el nombre canónico y con los antiguos; otra
// regla (una de rules/ de agy) no es CLAUDE.md y no se instala.
func TestExtWriteRuleNames(t *testing.T) {
	base := isolate(t)
	b := newAccount(base, "b")
	tool := newTestTool(t, nil)
	rule := func(name string) domain.ExtPayload {
		return domain.ExtPayload{Ext: domain.Extension{Tool: domain.ToolAgy, Kind: domain.ExtRule, Name: name, Origin: domain.OriginUser},
			Files: []domain.PayloadFile{{Path: name + ".md", Mode: 0o644, Data: []byte("reglas\n")}}}
	}
	for _, name := range []string{domain.ExtNameInstructions, "GEMINI.md"} {
		plan := planExt(t, tool, b, []domain.ExtPayload{rule(name)}, app.ExtInstallRequest{})
		it := plan.Summary.Items[0]
		if it.Action != app.ExtInstall || it.Dest != filepath.Join(b.Home, "CLAUDE.md") {
			t.Errorf("%s: %+v", name, it)
		}
	}
	// El AGENTS.md y el CLAUDE.md sueltos de agy son otras reglas: no compiten
	// con las instrucciones por CLAUDE.md.
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		plan := planExt(t, tool, b, []domain.ExtPayload{rule(name)}, app.ExtInstallRequest{})
		it := plan.Summary.Items[0]
		if it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "solo admite una regla global") || len(plan.Install.Ops) != 0 {
			t.Errorf("%s de agy: %+v", name, it)
		}
	}
	plan := planExt(t, tool, b, []domain.ExtPayload{rule("estilo")}, app.ExtInstallRequest{})
	if it := plan.Summary.Items[0]; it.Action != app.ExtUnsupported || len(plan.Install.Ops) != 0 {
		t.Errorf("otra regla no va a CLAUDE.md: %+v", it)
	}
}

package codex

import (
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Lo que lleva secretos lo avisa, y sin UserHome se usa la carpeta personal del entorno.
func TestExtWriteSecretsAndUserHome(t *testing.T) {
	e := newExtEnv(t)
	p := skillPayload(domain.ToolClaude, "s", map[string]string{"SKILL.md": skillMd("s", "d")})
	p.Ext.HasSecrets = true
	if plan := e.plan(t, app.ExtInstallRequest{}, p); !hasWarn(plan.Warnings, domain.WarnSecrets, "s puede llevar secretos") {
		t.Errorf("avisos = %+v", plan.Warnings)
	}
	home, err := (&Tool{}).userHome()
	if err != nil || home != filepath.Join(e.base, "home") {
		t.Errorf("userHome = %q %v", home, err)
	}
}

// Un archivo donde el destino tiene una carpeta (o al revés) no se pisa.
func TestExtWriteShapeClash(t *testing.T) {
	e := newExtEnv(t)
	root := filepath.Join(e.acc.Home, "skills")
	putSkill(t, root, "forma", "forma")
	write(t, filepath.Join(root, "forma", "datos", "a.txt"), "x")
	p := skillPayload(domain.ToolClaude, "forma", map[string]string{"SKILL.md": skillMd("forma", "d"), "datos": "ahora soy archivo"})
	if plan := e.plan(t, app.ExtInstallRequest{Replace: true}, p); item(t, plan, "skill:forma").Action != app.ExtUnsupported {
		t.Errorf("archivo sobre carpeta: %+v", plan.Summary.Items)
	}
	write(t, filepath.Join(root, "forma", "plano"), "x")
	q := skillPayload(domain.ToolClaude, "forma", map[string]string{"SKILL.md": skillMd("forma", "d"), "plano/dentro.txt": "x"})
	if plan := e.plan(t, app.ExtInstallRequest{Replace: true}, q); item(t, plan, "skill:forma").Action != app.ExtUnsupported {
		t.Errorf("carpeta sobre archivo: %+v", plan.Summary.Items)
	}
}

// El AGENTS.md suelto de agy es otra regla (la global de agy es GEMINI.md,
// "instructions"): no compite con las instrucciones por AGENTS.md.
func TestExtWriteAgyLooseAgentsRuleIsNotGlobal(t *testing.T) {
	e := newExtEnv(t)
	global := payloadOf(domain.ToolAgy, domain.ExtRule, "instructions", map[string]string{"instructions.md": "global\n"})
	loose := payloadOf(domain.ToolAgy, domain.ExtRule, "AGENTS.md", map[string]string{"AGENTS.md": "suelta\n"})
	for _, ps := range [][]domain.ExtPayload{{global, loose}, {loose, global}} {
		plan := e.plan(t, app.ExtInstallRequest{}, ps...)
		if it := item(t, plan, "rule:instructions"); it.Action != app.ExtInstall || it.Dest != filepath.Join(e.acc.Home, "AGENTS.md") {
			t.Errorf("la global = %+v", it)
		}
		if it := item(t, plan, "rule:agents.md"); it.Action != app.ExtUnsupported || !strings.Contains(it.Reason, "solo admite una regla global") {
			t.Errorf("la suelta = %+v", it)
		}
		if len(plan.Install.Ops) != 1 {
			t.Errorf("solo una escritura: %+v", plan.Install.Ops)
		}
	}
}

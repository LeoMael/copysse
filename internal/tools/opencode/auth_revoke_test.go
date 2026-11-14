package opencode

import (
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestRevokeGuide(t *testing.T) {
	g := New(nil).RevokeGuide(domain.Account{Tool: domain.ToolOpenCode, Name: domain.DefaultAccount})
	for _, want := range []string{"opencode auth logout PROVEEDOR CREDENCIAL", "refresh", "copysse no revoca"} {
		if !strings.Contains(g, want) {
			t.Errorf("falta %q en:\n%s", want, g)
		}
	}
	if strings.Contains(g, "claude") || strings.Contains(g, "codex") {
		t.Errorf("la guía de opencode no habla de otras herramientas:\n%s", g)
	}
}

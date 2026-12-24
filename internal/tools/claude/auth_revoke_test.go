package claude

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestRevokeGuide(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	tool := newTestTool(t, nil)
	g := tool.RevokeGuide(domain.Account{Tool: domain.ToolClaude, Name: "w", Home: "/h/.claude-w"})
	for _, want := range []string{"CLAUDE_CONFIG_DIR=/h/.claude-w claude auth logout", "NO está documentado", "copysse auth forget --account w"} {
		if !strings.Contains(g, want) {
			t.Errorf("falta %q en:\n%s", want, g)
		}
	}
	g = tool.RevokeGuide(domain.Account{Tool: domain.ToolClaude, Name: "w", Home: "/h/.claude-w", Command: "claude-w"})
	if !strings.Contains(g, "      claude-w auth logout\n") {
		t.Errorf("con función de shell:\n%s", g)
	}
	g = tool.RevokeGuide(domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: "/h/.claude", IsDefault: true})
	if !strings.Contains(g, "      claude auth logout\n") || strings.Contains(g, "--account") {
		t.Errorf("cuenta principal:\n%s", g)
	}
}

// Importar credenciales en una cuenta con token guardado: el aviso de que
// el token tiene prioridad lo da app.Auth, no el adaptador (antes salía dos
// veces). El adaptador sí avisa de que el refreshToken queda compartido.
func TestImportCredsWarningsOnce(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tokens := newTokens()
	tool, ctx := newTestTool(t, tokens), context.Background()
	dst := domain.Account{Tool: domain.ToolClaude, Name: "d", Home: filepath.Join(base, "home", ".claude-d")}
	if err := tokens.SetToken(ctx, domain.ToolClaude, "d", "sk-ant-oat01-x"); err != nil {
		t.Fatal(err)
	}
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthCreds, Data: sampleCreds}
	res, err := tool.Import(ctx, dst, p)
	if res == nil {
		t.Fatalf("importar: %v", err)
	}
	shared := 0
	for _, w := range res.Warnings {
		if strings.Contains(w.Text, "token guardado") {
			t.Errorf("aviso duplicado del token: %q", w.Text)
		}
		if w.Code == domain.WarnCredsShared {
			shared++
		}
	}
	if shared != 1 {
		t.Errorf("avisos de credenciales compartidas: %d (%v)", shared, res.Warnings)
	}
}

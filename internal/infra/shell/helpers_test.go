package shell

import (
	"context"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

type fakeTool struct {
	id       domain.ToolID
	layout   app.AccountLayout
	tokenVar string
}

func (f fakeTool) TokenEnvVar() string { return f.tokenVar }

func (f fakeTool) ID() domain.ToolID                     { return f.id }
func (f fakeTool) Detect(context.Context) (string, bool) { return "", true }
func (f fakeTool) Layout() app.AccountLayout             { return f.layout }

func tools() apptest.Source[app.Tool] {
	return apptest.Source[app.Tool]{
		fakeTool{domain.ToolClaude, apptest.Layout{Env: "CLAUDE_CONFIG_DIR"}, "CLAUDE_CODE_OAUTH_TOKEN"},
		fakeTool{domain.ToolCodex, apptest.Layout{Env: "CODEX_HOME"}, ""},
		fakeTool{domain.ToolOpenCode, nil, ""},
	}
}

// newIntegration usa el TokenStore real (bajo el XDG_CONFIG_HOME del sandbox).
func newIntegration() *Integration { return NewIntegration(tools(), secret.TokenStore{}) }

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	return home
}

func claudeAcc(name, home, cmd string, mode domain.AuthMode) domain.Account {
	return domain.Account{Tool: domain.ToolClaude, Name: name, Home: home, Command: cmd, AuthMode: mode,
		IsDefault: name == domain.DefaultAccount}
}

// registry son las cuentas de prueba (en desorden: Functions ordena).
func registry(home string) []domain.Account {
	return []domain.Account{
		claudeAcc("cuenta2", filepath.Join(home, ".claude-cuenta2"), "claude2", domain.AuthLogin),
		claudeAcc(domain.DefaultAccount, filepath.Join(home, ".claude"), "", domain.AuthLogin),
		// Ruta con espacio y comilla simple: prueba el citado.
		claudeAcc("rara", filepath.Join(home, "con espacio", "it's"), "claude-rara", ""),
	}
}

func setDefaultMode(accs []domain.Account, m domain.AuthMode) {
	for i := range accs {
		if accs[i].Name == domain.DefaultAccount {
			accs[i].AuthMode = m
		}
	}
}

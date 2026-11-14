package accountsrepo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

type fakeTool struct {
	id domain.ToolID
	l  apptest.Layout
}

func (t fakeTool) ID() domain.ToolID                     { return t.id }
func (t fakeTool) Detect(context.Context) (string, bool) { return "", true }
func (t fakeTool) Layout() app.AccountLayout             { return t.l }

// tools imita el layout de Claude y Codex ($CLAUDE_CONFIG_DIR o ~/.claude
// para la principal, ~/.claude-<n> para las demás) bajo el HOME de la prueba.
func tools() apptest.Source[app.Tool] {
	home, _ := os.UserHomeDir()
	tool := func(id domain.ToolID, env string) fakeTool {
		return fakeTool{id, apptest.Layout{Dir: filepath.Join(home, "."+string(id)), Env: env, FollowEnv: true}}
	}
	return apptest.Source[app.Tool]{tool(domain.ToolClaude, "CLAUDE_CONFIG_DIR"), tool(domain.ToolCodex, "CODEX_HOME")}
}

// sandbox aísla HOME y las carpetas XDG en un temporal.
func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, ".local", "state"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	return home
}

func write(t *testing.T, p, s string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), mode); err != nil {
		t.Fatal(err)
	}
}

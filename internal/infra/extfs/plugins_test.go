package extfs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestPluginWarnings(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"a/SKILL.md", "b/SKILL.md", "b/.claude-plugin/plugin.json", "c/references/hooks.json", "synced/x/.claude-plugin/plugin.json"} {
		p = filepath.Join(root, filepath.FromSlash(p))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o700), os.WriteFile(p, []byte("{}"), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	ws := PluginWarnings(root, "Synced")
	if len(ws) != 1 || ws[0].Code != domain.WarnExtPlugin || !strings.Contains(ws[0].Text, "(b)") {
		t.Errorf("%+v", ws)
	}
	if ws := PluginWarnings(filepath.Join(root, "no")); ws != nil {
		t.Errorf("%+v", ws)
	}
}

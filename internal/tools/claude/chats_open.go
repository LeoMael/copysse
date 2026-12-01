package claude

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// notAgent son los modos de `claude` que no son una conversación.
var notAgent = map[string]bool{"--chrome-native-host": true, "mcp": true, "--version": true}

// AgentProcess (app.AgentTracker): Claude Code, no la app de escritorio de
// Claude (que en Windows también es claude.exe).
func (t *Tool) AgentProcess(p domain.Process) bool {
	if !sys.RunsCommand(p, filepath.Base(t.opt.Bin), "@anthropic-ai/claude-code") {
		return false
	}
	exe := strings.ToLower(p.Exe)
	for _, desktop := range []string{"anthropicclaude", "windowsapps", "claude.app"} {
		if strings.Contains(exe, desktop) {
			return false
		}
	}
	return len(p.Argv) < 2 || !notAgent[p.Argv[1]]
}

// OpenChats (app.AgentTracker): lo que dicen los sessions/<pid>.json de
// procesos vivos. El pid solo va si ese proceso es de verdad Claude Code (el
// número pudo pasar a otro programa): sin él, la conversación se da por
// abierta igualmente.
func (t *Tool) OpenChats(ctx context.Context, acc domain.Account, procs []domain.Process) ([]domain.OpenChat, error) {
	dir := filepath.Join(acc.Home, "sessions")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	known := map[int]bool{}
	for _, p := range procs {
		known[p.PID] = true
	}
	var out []domain.OpenChat
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		f := readPidFile(filepath.Join(dir, e.Name()))
		if f.SessionID == "" || !sys.ProcessAlive(f.PID) {
			continue
		}
		o := domain.OpenChat{ID: f.SessionID, Cwd: f.Cwd}
		if known[f.PID] {
			o.PID = f.PID
		}
		out = append(out, o)
	}
	return out, ctx.Err()
}

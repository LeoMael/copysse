package claude

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// notAgent son los modos de `claude` que no son una conversación.
var notAgent = map[string]bool{"--chrome-native-host": true, "mcp": true, "--version": true, "-v": true, "--help": true, "-h": true,
	"auth": true, "config": true, "doctor": true, "install": true, "plugin": true, "setup-token": true, "update": true}

// startSlack es lo que puede bailar la hora de un proceso.
const startSlack = 2 * time.Second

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
	args := sys.CommandArgs(p)
	return len(args) == 0 || !notAgent[args[0]]
}

// GenuineAgent (app.AgentProver).
func (t *Tool) GenuineAgent(p domain.Process) bool {
	return t.AgentProcess(p) && sys.IsCommand(p, filepath.Base(t.opt.Bin), "@anthropic-ai/claude-code")
}

// OpenChats (app.AgentTracker): lo que dicen los sessions/<pid>.json de
// procesos vivos. El pid solo va si ese proceso es de verdad Claude Code y no
// empezó después de que se escribiera el archivo (el número pudo pasar a otro
// programa, o a otro Claude): sin él, la conversación se da por abierta
// igualmente.
func (t *Tool) OpenChats(ctx context.Context, acc domain.Account, procs []domain.Process) ([]domain.OpenChat, error) {
	dir := filepath.Join(acc.Home, "sessions")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	known := map[int]domain.Process{}
	for _, p := range procs {
		known[p.PID] = p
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
		if p, ok := known[f.PID]; ok && !f.olderThan(p.Started) {
			o.PID = f.PID
		}
		out = append(out, o)
	}
	return out, ctx.Err()
}

// olderThan: el archivo se escribió antes de que empezara el proceso que ahora
// tiene su pid, así que es de otro que ya terminó.
func (f pidFile) olderThan(started time.Time) bool {
	at := f.startedAt()
	return !at.IsZero() && !started.IsZero() && at.Add(startSlack).Before(started)
}

// startedAt es cero si no lo dice.
func (f pidFile) startedAt() time.Time {
	var ms float64
	var at time.Time
	switch {
	case json.Unmarshal(f.StartedAt, &ms) == nil && ms > 0:
		return time.UnixMilli(int64(ms))
	case json.Unmarshal(f.StartedAt, &at) == nil:
		return at
	}
	return time.Time{}
}

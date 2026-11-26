package claude

import (
	"context"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var (
	_ app.AgentQuitter  = (*Tool)(nil)
	_ app.SessionPurger = (*Tool)(nil)
)

// QuitKeys (app.AgentQuitter): con Claude Code esperando (ya terminó su
// respuesta), dos Ctrl+C lo cierran sin perder nada [LOCAL].
func (t *Tool) QuitKeys() []string { return []string{"C-c", "C-c"} }

// SessionFiles (app.SessionPurger) son los archivos de la conversación en
// la cuenta: su .jsonl, su carpeta hermana, la memoria de su carpeta de
// proyecto y sus checkpoints. Los borra el servidor al volver un traspaso.
func (t *Tool) SessionFiles(ctx context.Context, acc domain.Account, id string) ([]string, error) {
	s, err := oneSession(ctx, acc, id)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(s.Path)
	out := []string{s.Path, filepath.Join(dir, id), filepath.Join(dir, "memory")}
	return append(out, filepath.Join(acc.Home, "file-history", id)), nil
}

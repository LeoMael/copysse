package codex

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.SessionPurger = (*Tool)(nil)

// SessionFiles (app.SessionPurger) es el rollout de la conversación (su
// línea de session_index.jsonl se queda: Codex la ignora sin rollout). No
// hay AgentQuitter: cómo cerrar Codex sin perder nada está por probar
// (E10), así que `handoff back --stop` no lo intenta.
func (t *Tool) SessionFiles(ctx context.Context, acc domain.Account, id string) ([]string, error) {
	r, err := oneRollout(ctx, acc, id)
	if err != nil {
		return nil, err
	}
	return []string{r.Path}, nil
}

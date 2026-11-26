package codex

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/pathmap"
)

// metaIDKeys: el id de la conversación en la cabecera session_meta.
var metaIDKeys = []pathmap.KeyPath{{"payload", "id"}}

var (
	_ app.SessionLogger = (*Tool)(nil)
	_ app.SessionForker = (*Tool)(nil)
	_ app.ForkResumer   = (*Tool)(nil)
)

// SessionLog (app.SessionLogger) es el rollout de la conversación.
func (t *Tool) SessionLog(ctx context.Context, acc domain.Account, id string) (string, error) {
	r, err := oneRollout(ctx, acc, id)
	if err != nil {
		return "", err
	}
	return r.Path, nil
}

// PlanFork (app.SessionForker) copia el rollout con el id nuevo en el
// nombre y en session_meta.payload.id, y añade su línea al índice de
// sesiones. El original no se toca; nunca se pisa nada.
func (t *Tool) PlanFork(ctx context.Context, acc domain.Account, id, newID string) (*app.ForkPlan, error) {
	if !IsSessionID(newID) {
		return nil, fmt.Errorf("id de rama no válido: %q", newID)
	}
	r, err := oneRollout(ctx, acc, id)
	if err != nil {
		return nil, err
	}
	base := filepath.Base(r.Path)
	newName := strings.TrimSuffix(base, r.ID+".jsonl") + strings.ToLower(newID) + ".jsonl"
	if _, _, ok := ParseRolloutName(newName); !ok {
		return nil, fmt.Errorf("no sé dar nombre a la rama de %s", base)
	}
	old := map[string]bool{strings.ToLower(r.ID): true, strings.ToLower(r.MetaID): true}
	mapID := func(v string) (string, bool) {
		if old[strings.ToLower(v)] {
			return strings.ToLower(newID), true
		}
		return v, false
	}
	idx, err := marshalIndex(indexEntry{ID: strings.ToLower(newID), ThreadName: r.Title,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339)}.sanitized())
	if err != nil {
		return nil, err
	}
	plan := fsplan.Plan{Ops: []fsplan.Op{
		fsplan.Put{Dst: filepath.Join(filepath.Dir(r.Path), newName), Src: r.Path, Policy: fsplan.FailIfExists,
			Transform: pathmap.JSONL(metaIDKeys, mapID)},
		fsplan.AppendMissingLines{Dst: filepath.Join(acc.Home, IndexFile), Data: idx},
	}}
	return &app.ForkPlan{Install: plan, NewID: strings.ToLower(newID)}, nil
}

// oneRollout es el único rollout con ese id en la cuenta.
func oneRollout(ctx context.Context, acc domain.Account, id string) (*rollout, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	found, err := findRollouts(acc.Home, id)
	if err != nil {
		return nil, err
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no encontré la sesión %s", id)
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("la sesión %s aparece %d veces", id, len(found))
}

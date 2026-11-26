package claude

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/pathmap"
)

// sessionIDKeys: el id de la conversación en cada línea de su .jsonl.
var sessionIDKeys = []pathmap.KeyPath{{"sessionId"}}

var (
	_ app.SessionLogger = (*Tool)(nil)
	_ app.SessionForker = (*Tool)(nil)
	_ app.ForkResumer   = (*Tool)(nil)
)

// SessionLog (app.SessionLogger) es el .jsonl de la conversación, que solo
// crece mientras se usa.
func (t *Tool) SessionLog(ctx context.Context, acc domain.Account, id string) (string, error) {
	s, err := oneSession(ctx, acc, id)
	if err != nil {
		return "", err
	}
	return s.Path, nil
}

// PlanFork (app.SessionForker) copia la conversación con un id nuevo en el
// mismo proyecto: el .jsonl y su carpeta hermana, con sessionId reescrito.
// El original no se toca; nunca se pisa nada.
func (t *Tool) PlanFork(ctx context.Context, acc domain.Account, id, newID string) (*app.ForkPlan, error) {
	if !isSessionID(newID) {
		return nil, fmt.Errorf("id de rama no válido: %q", newID)
	}
	s, err := oneSession(ctx, acc, id)
	if err != nil {
		return nil, err
	}
	mapID := func(v string) (string, bool) {
		if v == id {
			return newID, true
		}
		return v, false
	}
	jsonl := pathmap.JSONL(sessionIDKeys, mapID)
	dir := filepath.Dir(s.Path)
	plan := fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: filepath.Join(dir, newID+".jsonl"), Src: s.Path,
		Policy: fsplan.FailIfExists, Transform: jsonl}}}
	if s.SidecarDir != "" {
		plan.Ops = append(plan.Ops, fsplan.PutTree{Dst: filepath.Join(dir, newID), Src: s.SidecarDir,
			Policy: fsplan.FailIfExists, Transform: func(rel string) fsplan.Transform {
				if strings.HasSuffix(rel, ".jsonl") {
					return jsonl
				}
				return nil
			}})
	}
	return &app.ForkPlan{Install: plan, NewID: newID}, nil
}

// oneSession es la única sesión con ese id en la cuenta.
func oneSession(ctx context.Context, acc domain.Account, id string) (*session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	found, err := findSessions(acc.Home, id)
	if err != nil {
		return nil, err
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no encontré la sesión %s", id)
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("la sesión %s aparece en %d proyectos", id, len(found))
}

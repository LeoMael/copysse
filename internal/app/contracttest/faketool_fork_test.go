package contracttest

import (
	"context"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// PlanFork (app.SessionForker): copia sessions/<id>.jsonl con el id nuevo.
// "fork-touches" reescribe además el original y "fork-missing" no crea
// nada: el contrato de rama tiene que detectar los dos.
func (f *fakeTool) PlanFork(_ context.Context, acc domain.Account, id, newID string) (*app.ForkPlan, error) {
	dir := filepath.Join(acc.Home, "sessions")
	orig := filepath.Join(dir, id+".jsonl")
	plan := fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: filepath.Join(dir, newID+".jsonl"), Src: orig, Policy: fsplan.FailIfExists}}}
	switch f.broken {
	case "fork-touches":
		plan.Ops = append(plan.Ops, fsplan.Put{Dst: orig, Data: []byte("{}\n"), Policy: fsplan.Replace})
	case "fork-missing":
		plan = fsplan.Plan{}
	}
	return &app.ForkPlan{Install: plan, NewID: newID}, nil
}

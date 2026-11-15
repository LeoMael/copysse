package desktop

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/present"
)

// Preparación del equipo (DESKTOP_BRIDGE.md, "Ampliación: preparación del
// equipo").

// FirstRun es true si la preparación del equipo nunca se completó y algo
// hace falta (si no falta nada, la marca se guarda sin decir nada).
func (a *API) FirstRun() (bool, error) {
	first, err := a.d.Setup.FirstRun(a.base)
	if err != nil {
		return false, userError(err)
	}
	return first, nil
}

// SetupPlan es todo lo que el equipo necesita, sin cambiar nada.
func (a *API) SetupPlan() ([]SetupItem, error) {
	items, err := a.d.Setup.Plan(a.base)
	if err != nil {
		return nil, userError(err)
	}
	out := make([]SetupItem, 0, len(items))
	for _, it := range items {
		out = append(out, SetupItem{ID: it.ID, Title: san(it.Title), Detail: san(it.Detail), Needed: it.Needed,
			NeedsAdmin: it.NeedsAdmin, Blocked: san(it.Blocked)})
	}
	return out, nil
}

// StartSetup hace los pasos ids (vacío = todos los que faltan) con un solo
// op:review y un solo op:confirm al principio; después no pregunta nada.
func (a *API) StartSetup(ids []string) (string, error) {
	sel := append([]string(nil), ids...)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Setup.Apply(ctx, sel, c)
		return outcome{lines: present.SetupResult(res)}, err
	}), nil
}

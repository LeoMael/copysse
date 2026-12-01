package agy

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
)

var _ app.ExtensionRemover = (*Tool)(nil)

// RemovableRoots son las carpetas de skills y agentes (app.ExtensionRemover):
// del equipo en la cuenta principal y de la cuenta en las adicionales, que
// están aisladas.
func (t *Tool) RemovableRoots(_ context.Context, acc domain.Account) ([]app.ExtRoot, error) {
	r, err := t.extRoots(acc)
	if err != nil {
		return nil, err
	}
	scope := domain.ScopeMachine
	if !acc.IsMain() {
		scope = domain.ScopeAccount
	}
	var out []app.ExtRoot
	for _, d := range extfs.WithReal(r.skillsDir()) {
		out = append(out, app.ExtRoot{Dir: d, Kind: domain.ExtSkill, Scope: scope})
	}
	for _, d := range extfs.WithReal(r.agentsDir()) {
		out = append(out, app.ExtRoot{Dir: d, Kind: domain.ExtAgent, Scope: scope})
	}
	return out, nil
}

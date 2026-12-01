package codex

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
)

var _ app.ExtensionRemover = (*Tool)(nil)

// RemovableRoots son las carpetas de skills (de la cuenta y compartidas) y
// de prompts (app.ExtensionRemover).
func (t *Tool) RemovableRoots(_ context.Context, acc domain.Account) ([]app.ExtRoot, error) {
	if err := checkAccountHome(acc); err != nil {
		return nil, err
	}
	var out []app.ExtRoot
	add := func(dir string, kind domain.ExtKind, scope domain.ExtScope) {
		for _, d := range extfs.WithReal(dir) {
			out = append(out, app.ExtRoot{Dir: d, Kind: kind, Scope: scope})
		}
	}
	add(accountSkills(acc).dir, domain.ExtSkill, domain.ScopeAccount)
	add(promptsDir(acc), domain.ExtCommand, domain.ScopeAccount)
	if m, err := t.machineSkills(); err == nil {
		add(m.dir, domain.ExtSkill, domain.ScopeMachine)
	}
	return out, nil
}

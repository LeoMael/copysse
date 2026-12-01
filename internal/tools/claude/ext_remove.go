package claude

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
)

var _ app.ExtensionRemover = (*Tool)(nil)

// RemovableRoots son las carpetas de skills, commands y agents de la cuenta
// (app.ExtensionRemover).
func (t *Tool) RemovableRoots(_ context.Context, acc domain.Account) ([]app.ExtRoot, error) {
	b, err := accountBase(acc)
	if err != nil {
		return nil, err
	}
	var out []app.ExtRoot
	add := func(dir string, kind domain.ExtKind, deep bool) {
		for _, d := range extfs.WithReal(dir) {
			out = append(out, app.ExtRoot{Dir: d, Kind: kind, Scope: domain.ScopeAccount, Deep: deep})
		}
	}
	add(b.skillsDir(), domain.ExtSkill, false)
	add(b.commandsDir(), domain.ExtCommand, true)
	add(b.agentsDir(), domain.ExtAgent, true)
	return out, nil
}

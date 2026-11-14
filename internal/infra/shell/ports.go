package shell

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var (
	_ app.ShellLister = (*Integration)(nil)
	_ app.ShellRC     = (*Integration)(nil)
)

// ShellFunctions lista las funciones que se generan para accs.
func (i *Integration) ShellFunctions(accs []domain.Account) ([]app.ShellFunction, error) {
	fns, err := i.Functions(accs)
	if err != nil {
		return nil, err
	}
	out := make([]app.ShellFunction, 0, len(fns))
	for _, f := range fns {
		home := f.Home
		if !f.setsHomeSh() {
			home = ""
		}
		out = append(out, app.ShellFunction{Account: f.Account, Command: f.Command, Home: home})
	}
	return out, nil
}

// ShadowWarning avisa si la función cmd tapará un ejecutable del PATH.
func (i *Integration) ShadowWarning(cmd string) string { return shadowWarning(cmd, "", i.OwnLauncher) }

// DefaultRC es Integration.RC o, si está vacío, el del shell del usuario.
func (i *Integration) DefaultRC() (string, error) {
	if i.RC != "" {
		return i.RC, nil
	}
	return defaultRC(i.os(), i.look())
}

// PlanRC describe la instalación de la línea de copysse en rc (sin escribir).
func (i *Integration) PlanRC(ctx context.Context, rc string) (*app.RCPlan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if eds := i.psProfiles(rc); eds != nil {
		return planEditions(eds)
	}
	p, err := PlanRC(rc)
	if err != nil {
		return nil, err
	}
	return &app.RCPlan{RC: p.RC, Line: p.Line, Shell: p.Shell, Present: p.Present, Current: p.Current, State: p}, nil
}

// ApplyRC escribe el plan de PlanRC (con respaldo del archivo anterior).
func (i *Integration) ApplyRC(ctx context.Context, p *app.RCPlan) (*app.RCResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if plans, ok := p.State.([]*RCPlan); ok {
		return applyPlans(plans)
	}
	rp, ok := p.State.(*RCPlan)
	if !ok || rp == nil {
		return nil, errBadRCPlan
	}
	r, err := ApplyRC(rp)
	if err != nil {
		return nil, err
	}
	return &app.RCResult{Backup: r.Backup, Changed: r.Changed}, nil
}

package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// LoginResult es el resultado de Accounts.Login.
type LoginResult struct {
	Account    domain.Account
	Email      string   // email de la sesión nueva ("" si la herramienta no lo dice)
	ShellFiles []string // funciones regeneradas al guardar el modo
	// Access dice si el comando de la cuenta extra ya funciona desde
	// cualquier terminal (nil = no aplica).
	Access   *CommandAccess
	Warnings []domain.Warning
}

// Login inicia la sesión normal de la herramienta en la cuenta tg sin
// llave (AccountLoginer: p. ej. `claude auth login` con la carpeta de la
// cuenta), mostrando el flujo con ui. Si termina bien guarda el modo
// credenciales (regenera funciones y lanzadores) y recuerda el email. Una
// vez iniciada la sesión, lo que sigue no se interrumpe aunque se cancele
// ctx.
func (a *Accounts) Login(ctx context.Context, tg Target, ui TokenFlowUI) (*LoginResult, error) {
	if ui == nil {
		return nil, fmt.Errorf("%w: falta TokenFlowUI", ErrMisconfig)
	}
	_, lg, err := port[AccountLoginer](a.d.Tools, tg.Tool, "iniciar sesión en la cuenta")
	if err != nil {
		return nil, err
	}
	acc, err := a.d.Resolver.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, fmt.Errorf("cuenta de %s: %w", tg.Tool, err)
	}
	email, err := lg.LoginAuto(ctx, acc, ui)
	if err != nil {
		return nil, fmt.Errorf("iniciar sesión en la cuenta %s: %w", acc.Name, err)
	}
	return a.afterLogin(context.WithoutCancel(ctx), acc, domain.PlausibleEmail(email))
}

// afterLogin guarda el modo y el email y dice si una llave guardada tapa la
// sesión nueva.
func (a *Accounts) afterLogin(ctx context.Context, acc domain.Account, email string) (*LoginResult, error) {
	res := &LoginResult{Account: acc, Email: email}
	paths, err := a.RecordAuthMode(ctx, acc, domain.AuthCreds)
	res.ShellFiles = paths
	if err != nil {
		return res, fmt.Errorf("sesión iniciada, pero: %w", err)
	}
	res.Account.AuthMode = domain.AuthCreds
	if email != "" {
		name := acc.Name
		if acc.IsMain() {
			name = domain.DefaultAccount
		}
		if err := a.d.Repo.SetEmail(ctx, acc.Tool, name, email); err == nil {
			res.Account.Email = email
		}
	}
	if has, err := a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name); err == nil && has {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnTokenOverride, Text: fmt.Sprintf(
			"la cuenta tiene además una llave guardada, que tiene prioridad sobre esta sesión en `%s`. Si quieres "+
				"usar la sesión: copysse auth forget%s", acc.Launcher(), forgetFlags(acc))})
	}
	if all, err := a.d.Repo.List(ctx, ""); err == nil {
		res.Access = a.d.act().access(a.d.act().status(ctx, all), acc.Command)
	}
	return res, nil
}

// forgetFlags son -t y --account de `copysse auth forget` para acc.
func forgetFlags(acc domain.Account) string {
	out := toolArg(acc.Tool)
	if !acc.IsMain() {
		out += " --account " + acc.Name
	}
	return out
}

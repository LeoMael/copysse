package claude

import (
	"context"
	"errors"
	"fmt"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Inicio de sesión de una cuenta sin llave (app.AccountLoginer):
// `claude auth login` en una pseudoterminal, con la carpeta de la cuenta,
// como la llave automática: copysse muestra la URL (no abre el navegador:
// lo abre Claude) y pide el código si Claude lo pide. Termina bien solo si
// después `claude auth status` en esa carpeta dice que hay sesión de
// claude.ai.

var _ app.AccountLoginer = (*Tool)(nil)

// LoginAuto inicia la sesión de claude.ai en la carpeta de acc y devuelve
// su email ("" si Claude no lo dice).
func (t *Tool) LoginAuto(ctx context.Context, acc domain.Account, ui app.TokenFlowUI) (string, error) {
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s := &autoSession{ui: ui, ctx: rctx, cancel: cancel, flow: newTokenFlow(), login: true}
	ui.Progress(ctx, "Iniciando `"+t.binLabel()+" auth login`…")
	err := t.opt.Runner.RunPTY(rctx, t.loginCmd(acc), s.handle)
	s.stopInput()
	switch {
	case s.failure() != nil:
		return "", s.failure()
	case ctx.Err() != nil:
		return "", ctx.Err()
	case err != nil:
		return "", t.loginError(acc, err)
	}
	t.InvalidateStatus()
	ui.Progress(ctx, "Comprobando la sesión…")
	return t.checkLogin(ctx, acc)
}

// loginCmd es `claude auth login` con el entorno de la pseudoterminal, la
// carpeta de la cuenta (la principal, solo si la variable está definida) y
// sin llaves ni claves heredadas (que taparían la sesión nueva).
func (t *Tool) loginCmd(acc domain.Account) sys.Cmd {
	c := t.authCmd(configDirFor(acc), "", t.autoLimit(), "auth", "login")
	c.Env = append(c.Env, ptyEnv()...)
	c.Dir = os.TempDir()
	return c
}

// loginError traduce el final de `claude auth login` sin éxito. Nunca lleva
// su salida.
func (t *Tool) loginError(acc domain.Account, err error) error {
	bin := t.binLabel()
	switch {
	case errors.Is(err, sys.ErrNotInstalled):
		return fmt.Errorf("no encontré `%s` en el PATH: instala Claude Code en este equipo", bin)
	case errors.Is(err, sys.ErrTimeout):
		return fmt.Errorf("no se completó el inicio de sesión en %s: %w", minutes(t.autoLimit()), app.ErrFallback)
	}
	return app.WithSteps(fmt.Errorf("`%s auth login` no terminó bien; inicia sesión a mano: ejecuta `%s` y escribe /login: %w",
		bin, acc.Launcher(), app.ErrFallback), fmt.Sprintf("`%s auth login` no terminó bien", bin),
		app.StepLogin, app.StepNewToken)
}

// checkLogin comprueba que en la carpeta de acc hay ahora una sesión de
// claude.ai (sin ninguna llave por entorno) y devuelve su email.
func (t *Tool) checkLogin(ctx context.Context, acc domain.Account) (string, error) {
	st, ok, err := t.verifyStatus(ctx, configDirFor(acc), "")
	switch {
	case err != nil:
		return "", fmt.Errorf("comprobar la sesión nueva: %w", err)
	case !ok || st.AuthMethod != MethodClaudeAI:
		return "", fmt.Errorf("Claude terminó, pero la cuenta %s no quedó con sesión de claude.ai (%s): %w",
			accountName(acc), DescribeMethod(st.AuthMethod), app.ErrFallback)
	}
	return st.Email, nil
}

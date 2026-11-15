package desktop

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Inicio de sesión sin llave, comprobación real y alta de varias cuentas
// (DESKTOP_BRIDGE.md, "Ampliación: sesión sin llave, comprobación real y
// varias cuentas").

// StartAccountLogin inicia la sesión normal de la herramienta en la cuenta
// (p. ej. `claude auth login`), con op:open_url y op:input como
// StartTokenSetup. Si conviene hacerlo a mano, op:error llega con
// fallback: true.
func (a *API) StartAccountLogin(tool, account string) (string, error) {
	if err := a.needPort(tool, func(t app.Tool) bool { _, ok := app.As[app.AccountLoginer](t); return ok },
		"esta herramienta no sabe iniciar sesión sola: inicia sesión a mano o importa un archivo de cuenta"); err != nil {
		return "", err
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		ui, ok := c.(app.TokenFlowUI)
		if !ok {
			return outcome{}, fmt.Errorf("%w: la operación no es un TokenFlowUI", app.ErrMisconfig)
		}
		res, err := a.d.Accounts.Login(ctx, tg, ui)
		return outcome{lines: present.AccountLoginResult(res)}, err
	}), nil
}

// errLiveFailed: la comprobación real no confirmó la sesión (las líneas
// dicen por qué).
var errLiveFailed = errors.New("la sesión no se pudo confirmar contra el servidor")

// StartLiveCheck comprueba de verdad, contra el servidor, la sesión de la
// cuenta (gasta un poco de cuota: solo con el botón explícito). Termina en
// op:done si funciona y en op:error si el servidor la rechaza o no se pudo
// confirmar.
func (a *API) StartLiveCheck(tool, account string) (string, error) {
	if err := a.needPort(tool, func(t app.Tool) bool { _, ok := app.As[app.LiveProber](t); return ok },
		"esta herramienta no tiene comprobación real de la sesión"); err != nil {
		return "", err
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		res, err := a.d.Auth.ProbeLive(ctx, tg)
		if err != nil {
			return outcome{}, err
		}
		out := outcome{lines: present.LiveCheckWith(res, desktopOpts)}
		if res.Probe.Outcome != app.LiveOK {
			return out, errLiveFailed
		}
		return out, nil
	}), nil
}

// StartAddAccounts crea las count cuentas siguientes de la numeración
// (claude2, claude3…) con la configuración por defecto de la principal y
// una sola confirmación. El inicio de sesión de cada una se hace después
// (StartAccountLogin o StartAuthImport).
func (a *API) StartAddAccounts(tool string, count int) (string, error) {
	if count < 1 || count > app.MaxAddMany {
		return "", fmt.Errorf("indica cuántas cuentas crear: de 1 a %d", app.MaxAddMany)
	}
	id := domain.ToolID(tool)
	if tool == "" {
		id = domain.DefaultTool
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Accounts.AddMany(ctx, id, count, c)
		out := outcome{lines: present.AddManyResultWith(res, desktopOpts)}
		if err == nil && res != nil && res.Failed() > 0 {
			err = errors.New("no se pudieron crear todas las cuentas")
		}
		return out, err
	}), nil
}

// needPort comprueba que la herramienta exista y tenga el puerto (has).
func (a *API) needPort(tool string, has func(app.Tool) bool, missing string) error {
	id := domain.ToolID(tool)
	if tool == "" {
		id = domain.DefaultTool
	}
	t, ok := a.d.Tools.Get(id)
	if !ok {
		return userError(fmt.Errorf("%w: %s", app.ErrUnknownTool, tool))
	}
	if !has(t) {
		return errors.New(missing)
	}
	return nil
}

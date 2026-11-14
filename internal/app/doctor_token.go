package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// Forma de las llaves guardadas (ARQUITECTURA.md §6.8).

// KindTokenShape es la comprobación de la forma de la llave de una cuenta.
const KindTokenShape = "token.shape"

// FixForgetToken olvida (con respaldo 600) la llave guardada de una cuenta.
const FixForgetToken FixKind = 100

// ForgetTokenFixLabel es el texto del botón que olvida una llave no válida.
const ForgetTokenFixLabel = "Olvidar llave no válida"

// checkTokenShape señala una llave guardada que no tiene la forma de las de
// la herramienta (TokenValidator): con ella la herramienta pide iniciar
// sesión aunque `auth status` diga que hay sesión. Ofrece olvidarla.
func (c *doctorRun) checkTokenShape(t Tool, l string, a domain.Account) {
	v, ok := As[TokenValidator](t)
	if !ok || c.Tokens == nil {
		return
	}
	has, err := c.Tokens.HasToken(c.ctx, a.Tool, a.Name)
	if err != nil || !has {
		return
	}
	tok, err := c.Tokens.Token(c.ctx, a.Tool, a.Name)
	if err != nil {
		c.r.add(CheckWarn, "%s: no pude leer la llave guardada: %v", l, err).on(KindTokenShape, a.Tool, a.Name)
		return
	}
	if err := v.ValidToken(tok); err == nil {
		c.r.add(CheckOK, "%s: la llave guardada tiene la forma correcta (no se comprobó contra el servidor)", l).
			on(KindTokenShape, a.Tool, a.Name)
		return
	}
	ch := c.r.add(CheckFail, "%s: la llave guardada no es válida (no tiene la forma de una llave): `%s` pedirá iniciar "+
		"sesión", l, a.Launcher()).on(KindTokenShape, a.Tool, a.Name)
	if _, ok := c.Tokens.(TokenForgetter); ok {
		ch.Fix = &DoctorFix{ID: "forget-token:" + string(a.Tool) + ":" + a.Name, Kind: FixForgetToken,
			Tool: a.Tool, Account: a.Name, Label: ForgetTokenFixLabel,
			Text: fmt.Sprintf("¿Olvidar la llave no válida de la cuenta %s? Se guarda una copia (permisos 600) y la "+
				"cuenta usará su inicio de sesión normal.", a.Name)}
	}
}

// applyAccountFix aplica los arreglos de la llave de una cuenta.
func (d *Doctor) applyAccountFix(ctx context.Context, fix DoctorFix, res *FixResult) error {
	if fix.Kind == FixForgetToken {
		return d.forgetToken(ctx, fix, res)
	}
	return d.applyUserEnv(ctx, fix, res)
}

// forgetToken aplica FixForgetToken: respalda y borra la llave y, si la
// cuenta estaba en modo llave, la pasa a modo inicio de sesión.
func (d *Doctor) forgetToken(ctx context.Context, fix DoctorFix, res *FixResult) error {
	tf, ok := d.d.Tokens.(TokenForgetter)
	if !ok {
		return fmt.Errorf("%w: el almacén de llaves no sabe olvidarlas", ErrMisconfig)
	}
	acc, err := d.d.Accounts.Resolve(ctx, fix.Tool, fix.Account)
	if err != nil {
		return fmt.Errorf("cuenta %s: %w", fix.Account, err)
	}
	bk, err := tf.ForgetToken(ctx, acc.Tool, acc.Name)
	if err != nil {
		return fmt.Errorf("olvidar la llave de %s: %w", acc.Name, err)
	}
	res.BackupDir = bk
	if t, err := lookupTool(d.d.Tools, acc.Tool); err == nil {
		if v, ok := userEnvVar(d.d.UserEnv, t, acc); ok {
			if _, has, _ := d.d.UserEnv.Lookup(v); has {
				if _, err := d.d.UserEnv.Unset(v); err != nil {
					return fmt.Errorf("quitar %s de tu usuario: %w", v, err)
				}
			}
		}
	}
	if acc.AuthMode == domain.AuthToken && d.d.Modes != nil {
		res.Written, err = d.d.Modes.RecordAuthMode(ctx, acc, domain.AuthLogin)
	}
	return err
}

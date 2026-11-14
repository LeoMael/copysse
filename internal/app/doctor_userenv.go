package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// La llave de la principal en el entorno del usuario (Windows; ver
// auth_userenv.go).

// KindTokenUserEnv es la comprobación de la variable de la llave en el
// entorno persistente del usuario.
const KindTokenUserEnv = "token.userenv"

// Arreglos de la variable.
const (
	// FixTokenUserEnv escribe la llave guardada de la principal en la
	// variable del usuario.
	FixTokenUserEnv FixKind = 101
	// FixTokenUserEnvUnset quita la variable (no hay llave guardada).
	FixTokenUserEnvUnset FixKind = 102
)

// FixTokenUserEnvID es el ID estable de FixTokenUserEnv (también en Setup).
const FixTokenUserEnvID = "token-userenv"

// checkTokenUserEnv compara la variable del usuario con la llave guardada
// de la principal (por su sha256; nunca se muestra ninguna de las dos).
func (c *doctorRun) checkTokenUserEnv(t Tool, a domain.Account) {
	v, ok := userEnvVar(c.UserEnv, t, a)
	if !ok || c.Tokens == nil {
		return
	}
	cur, has, err := c.UserEnv.Lookup(v)
	if err != nil {
		c.r.add(CheckWarn, "no pude leer %s de tu usuario: %v", v, err).on(KindTokenUserEnv, a.Tool, a.Name)
		return
	}
	tok, _ := c.Tokens.Token(c.ctx, a.Tool, a.Name)
	switch {
	case tok == "" && !has:
		return
	case tok == "":
		ch := c.r.add(CheckWarn, "%s está en tu usuario, pero la cuenta principal ya no tiene llave guardada", v).
			on(KindTokenUserEnv, a.Tool, a.Name)
		ch.Fix = &DoctorFix{ID: "token-userenv-unset", Kind: FixTokenUserEnvUnset, Tool: a.Tool, Account: a.Name,
			Label: "Quitar la variable", Text: fmt.Sprintf("¿Quitar %s de tu usuario? Se guarda una copia.", v)}
	case has && sameSecret(cur, tok):
		c.r.add(CheckOK, "la llave de la cuenta principal se usa en todo Windows (%s de tu usuario)", v).
			on(KindTokenUserEnv, a.Tool, a.Name)
	default:
		msg := "la llave de la cuenta principal solo llega a `%s` desde PowerShell con copysse activado (no en CMD, " +
			"Git Bash ni los IDE)"
		if has {
			msg = "%s de tu usuario tiene otra llave (desactualizada): `%s` a secas usará esa"
			msg = fmt.Sprintf(msg, v, a.Tool)
		} else {
			msg = fmt.Sprintf(msg, a.Tool)
		}
		ch := c.r.add(CheckWarn, "%s", msg).on(KindTokenUserEnv, a.Tool, a.Name)
		q := userEnvQuestion(v)
		ch.Fix = &DoctorFix{ID: FixTokenUserEnvID, Kind: FixTokenUserEnv, Tool: a.Tool, Account: a.Name,
			Label: UserEnvFixLabel, Text: q.Text}
	}
}

// applyUserEnv aplica FixTokenUserEnv y FixTokenUserEnvUnset.
func (d *Doctor) applyUserEnv(ctx context.Context, fix DoctorFix, res *FixResult) error {
	t, err := lookupTool(d.d.Tools, fix.Tool)
	if err != nil {
		return err
	}
	acc, err := d.d.Accounts.Resolve(ctx, fix.Tool, fix.Account)
	if err != nil {
		return err
	}
	v, ok := userEnvVar(d.d.UserEnv, t, acc)
	if !ok || d.d.Tokens == nil {
		return fmt.Errorf("%w: sin entorno del usuario", ErrMisconfig)
	}
	if fix.Kind == FixTokenUserEnvUnset {
		res.BackupDir, err = d.d.UserEnv.Unset(v)
		return err
	}
	tok, err := d.d.Tokens.Token(ctx, acc.Tool, acc.Name)
	if err != nil || tok == "" {
		return errors.New("la cuenta principal no tiene llave guardada")
	}
	res.BackupDir, err = d.d.UserEnv.Set(v, tok)
	return err
}

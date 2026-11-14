package app

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// "Usar la llave en todo Windows" (ARQUITECTURA.md §6.8): en Windows, la
// llave de la cuenta principal solo llega a `claude` por la función de
// PowerShell; CMD, Git Bash, los IDE y el propio `claude.exe` no la ven.
// Con la confirmación del usuario, se guarda como variable persistente de
// su usuario (UserEnv: HKCU\Environment). Las cuentas extra no la heredan:
// sus lanzadores y funciones la quitan o la reemplazan por la suya.

// ConfirmUserEnv es la pregunta antes de escribir la llave en el entorno
// del usuario.
const ConfirmUserEnv = "user_env"

// UserEnvFixLabel es el texto del botón.
const UserEnvFixLabel = "Usar la llave en todo Windows"

// UserEnvResult es el resultado de escribir o quitar la variable.
type UserEnvResult struct {
	Var     string
	Backup  string // copia del valor anterior ("" si no había)
	Removed bool
}

// userEnvVar es la variable de la llave de la herramienta si se puede
// usar en todo el sistema para acc (la principal, con UserEnv soportado).
func userEnvVar(ue UserEnv, t Tool, acc domain.Account) (string, bool) {
	if ue == nil || !ue.Supported() || !acc.IsMain() {
		return "", false
	}
	tv, ok := As[TokenEnvVarer](t)
	if !ok || tv.TokenEnvVar() == "" {
		return "", false
	}
	return tv.TokenEnvVar(), true
}

// sameSecret compara dos secretos por su sha256 (sin mostrarlos nunca).
func sameSecret(a, b string) bool {
	ha, hb := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}

// userEnvQuestion es la pregunta honesta.
func userEnvQuestion(v string) domain.Confirmation {
	return domain.Confirmation{ID: ConfirmUserEnv, Danger: true, Text: fmt.Sprintf("¿Usar la llave de la cuenta "+
		"principal en todo Windows? Se guarda como variable %s de tu usuario: así la usan CMD, Git Bash, los IDE y "+
		"`claude` a secas. Ojo: cualquier programa que ejecutes con tu usuario podrá leerla. Las cuentas extra "+
		"(claude2…) no la usan. Se quita con copysse auth forget.", v)}
}

// TokenUserEnv escribe, tras confirmarlo con c, la llave guardada de la
// cuenta principal tg como variable persistente del usuario.
func (a *Auth) TokenUserEnv(ctx context.Context, tg Target, c Confirmer) (*UserEnvResult, error) {
	t, err := lookupTool(a.d.Tools, tg.Tool)
	if err != nil {
		return nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	v, ok := userEnvVar(a.d.UserEnv, t, acc)
	if !ok {
		return nil, fmt.Errorf("la llave en todo el sistema solo se usa para la cuenta principal en Windows: %w", ErrUnsupported)
	}
	tok, err := a.d.Tokens.Token(ctx, acc.Tool, acc.Name)
	if err != nil || tok == "" {
		return nil, errors.New("la cuenta principal no tiene llave guardada")
	}
	if err := confirmAll(ctx, c, userEnvQuestion(v)); err != nil {
		return nil, err
	}
	bk, err := a.d.UserEnv.Set(v, tok)
	if err != nil {
		return nil, fmt.Errorf("guardar %s en tu usuario: %w", v, err)
	}
	return &UserEnvResult{Var: v, Backup: bk}, nil
}

// markUserEnvOffer dice en out si conviene ofrecer TokenUserEnv tras
// instalar una llave en la principal (la variable falta o es otra).
func (a *Auth) markUserEnvOffer(t Tool, acc domain.Account, token string, out *AuthInstallResult) {
	v, ok := userEnvVar(a.d.UserEnv, t, acc)
	if !ok {
		return
	}
	cur, has, err := a.d.UserEnv.Lookup(v)
	out.UserEnvOffer = err == nil && (!has || !sameSecret(cur, token))
}

// offerUserEnv pregunta (con c) si usar la llave recién instalada en todo
// Windows; un "no" no es un fallo.
func (a *Auth) offerUserEnv(ctx context.Context, out *AuthInstallResult, c Confirmer) {
	if out == nil || !out.UserEnvOffer || c == nil {
		return
	}
	acc := out.Preview.Account
	res, err := a.TokenUserEnv(ctx, Target{Tool: acc.Tool, Account: acc.Name}, c)
	if err == nil {
		out.UserEnv, out.UserEnvOffer = res, false
	}
}

// forgetUserEnv quita la variable de la llave de la principal (con
// respaldo) si existe.
func (a *Auth) forgetUserEnv(t Tool, acc domain.Account) (string, error) {
	v, ok := userEnvVar(a.d.UserEnv, t, acc)
	if !ok {
		return "", nil
	}
	if _, has, err := a.d.UserEnv.Lookup(v); err != nil || !has {
		return "", err
	}
	return a.d.UserEnv.Unset(v)
}

// seedMain crea los archivos iniciales de la cuenta principal que falten
// (AccountSeeder; p. ej. la marca de bienvenida de Claude en Windows) tras
// instalarle una llave. Nunca pisa nada; un fallo es un aviso.
func (a *Auth) seedMain(ctx context.Context, t Tool, acc domain.Account, out *AuthInstallResult) {
	s, ok := As[AccountSeeder](t)
	if !ok || a.d.FS == nil || !acc.IsMain() {
		return
	}
	ops, notes := s.SeedAccount(acc)
	if len(ops) == 0 {
		return
	}
	r, err := a.d.FS.Apply(ctx, fsplan.Plan{Ops: ops}, fsplan.ApplyOptions{Now: clockNow(a.d.Clock)})
	if err != nil {
		out.Result.Warnings = append(out.Result.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: "no se pudo crear la configuración inicial de la cuenta: " + err.Error()})
		return
	}
	if r != nil && len(r.Written) > 0 {
		out.Seeded = notes
	}
}

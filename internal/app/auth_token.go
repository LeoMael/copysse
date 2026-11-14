package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/domain"
)

// InstallToken guarda en la cuenta un token de larga duración pegado por el
// usuario (sin confirmar: lo pidió él), guarda el modo y lo verifica. Si la
// herramienta conoce la forma de su llave (TokenValidator), la saca del
// texto pegado y rechaza uno sin exactamente una llave válida.
func (a *Auth) InstallToken(ctx context.Context, tg Target, token string) (*AuthInstallResult, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("no se recibió ningún token")
	}
	t, prov, err := port[AuthProvider](a.d.Tools, tg.Tool, "instalar un token")
	if err != nil {
		return nil, err
	}
	if token, err = extractToken(t, token); err != nil {
		return nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	return a.installTokenIn(ctx, prov, tg.Tool, acc, token)
}

// installTokenIn instala token en acc (InstallToken y AutoToken).
func (a *Auth) installTokenIn(ctx context.Context, prov AuthProvider, tool domain.ToolID, acc domain.Account, token string) (*AuthInstallResult, error) {
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: tool, Mode: domain.AuthToken, Account: acc.Name,
		CreatedAt: clockNow(a.d.Clock).UTC().Truncate(time.Second), Data: token}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if t, err := lookupTool(a.d.Tools, tool); err == nil {
		if err := checkPayloadToken(t, p); err != nil {
			return nil, err
		}
	}
	pv := &AuthPreview{Action: AuthInstallToken, Account: acc, Payload: payloadInfo(p)}
	return a.apply(ctx, prov, pv, p)
}

// TokenSetup es la cuenta en la que se va a generar un token y lo que la
// herramienta explica antes de generarlo.
type TokenSetup struct {
	Account  domain.Account
	Intro    string   // TokenGenerator.TokenSetupIntro
	Command  []string // TokenCommander.TokenCommand (nil si la herramienta no la da)
	HasToken bool     // la cuenta ya tiene un token guardado en copysse
}

// TokenTarget resuelve la cuenta para generar un token y comprueba que la
// herramienta sepa generarlo (TokenGenerator).
func (a *Auth) TokenTarget(ctx context.Context, tg Target) (*TokenSetup, error) {
	_, gen, err := port[TokenGenerator](a.d.Tools, tg.Tool, "generar un token")
	if err != nil {
		return nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	ts := &TokenSetup{Account: acc, Intro: gen.TokenSetupIntro(acc)}
	if t, ok := a.d.Tools.Get(acc.Tool); ok {
		if tc, ok := As[TokenCommander](t); ok {
			ts.Command = tc.TokenCommand(acc)
		}
	}
	if ts.HasToken, err = a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name); err != nil {
		return nil, fmt.Errorf("comprobar el token guardado: %w", err)
	}
	return ts, nil
}

// GenerateToken ejecuta el generador interactivo de la herramienta (la
// herramienta muestra el token; quien llama lo pide y usa InstallToken).
func (a *Auth) GenerateToken(ctx context.Context, tg Target) error {
	_, gen, err := port[TokenGenerator](a.d.Tools, tg.Tool, "generar un token")
	if err != nil {
		return err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return err
	}
	if err := gen.GenerateToken(ctx, acc); err != nil {
		return fmt.Errorf("generar el token: %w", err)
	}
	return nil
}

// ForgetResult es el resultado de Forget.
type ForgetResult struct {
	Account    domain.Account
	TokenPath  string // dónde estaba el token ("" si el almacén no lo dice)
	ShellFiles []string
	// UserEnvBackup es la copia de la variable de la llave que se quitó del
	// entorno del usuario (Windows; "" si no había).
	UserEnvBackup string
}

// Forget borra, tras confirmarlo con c, el token guardado de la cuenta. Si
// la cuenta estaba en modo token pasa a modo login.
func (a *Auth) Forget(ctx context.Context, tg Target, c Confirmer) (*ForgetResult, error) {
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	has, err := a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name)
	if err != nil {
		return nil, fmt.Errorf("comprobar el token de %s: %w", acc.Name, err)
	}
	if !has {
		return nil, fmt.Errorf("no hay token guardado para la cuenta %s", acc.Name)
	}
	res := &ForgetResult{Account: acc, TokenPath: a.tokenPath(acc)}
	ask := domain.Confirmation{ID: domain.ConfirmApply, Danger: true,
		Text: fmt.Sprintf("¿Borrar el token guardado de la cuenta %s%s?", acc.Name, inParens(res.TokenPath))}
	if err := confirmAll(ctx, c, ask); err != nil {
		return nil, err
	}
	if err := a.d.Tokens.DeleteToken(ctx, acc.Tool, acc.Name); err != nil {
		return nil, fmt.Errorf("borrar el token de %s: %w", acc.Name, err)
	}
	if t, err := lookupTool(a.d.Tools, acc.Tool); err == nil {
		if res.UserEnvBackup, err = a.forgetUserEnv(t, acc); err != nil {
			return res, fmt.Errorf("token borrado, pero no se pudo quitar la variable del usuario: %w", err)
		}
	}
	if acc.AuthMode == domain.AuthToken {
		res.ShellFiles, err = a.d.Modes.RecordAuthMode(ctx, acc, domain.AuthLogin)
	}
	return res, err
}

func (a *Auth) tokenPath(acc domain.Account) string {
	if p, err := a.d.TokenPaths.Path(acc.Tool, acc.Name); err == nil {
		return p
	}
	return ""
}

func inParens(s string) string {
	if s == "" {
		return ""
	}
	return " (" + s + ")"
}

// RemoveFile borra, tras confirmarlo con c, el archivo de un secreto ya
// importado. Devuelve false si el usuario prefirió conservarlo.
func (a *Auth) RemoveFile(ctx context.Context, path string, c Confirmer) (bool, error) {
	if c == nil {
		return false, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: fmt.Sprintf("¿Borrar %s ahora?", path)})
	if err != nil || !ok {
		return false, err
	}
	if err := a.d.Files.Remove(ctx, path); err != nil {
		return false, fmt.Errorf("no se pudo borrar: %w", err)
	}
	return true, nil
}

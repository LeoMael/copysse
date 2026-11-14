package claude

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// TokenEnvVar es CLAUDE_CODE_OAUTH_TOKEN: las funciones de shell pasan por
// ella el token que guarda copysse (app.TokenEnvVarer).
func (t *Tool) TokenEnvVar() string { return EnvToken }

// SecretFiles es el archivo de credenciales de la cuenta (app.SecretFiler).
func (t *Tool) SecretFiles(acc domain.Account) []string {
	if acc.Home == "" {
		return nil
	}
	return []string{filepath.Join(acc.Home, CredentialsFile)}
}

// EnvOverrides avisa de ANTHROPIC_API_KEY y ANTHROPIC_AUTH_TOKEN, que se
// imponen al token y a la sesión de claude.ai de todas las cuentas
// (app.EnvOverrider).
func (t *Tool) EnvOverrides() []domain.Warning { return overrideWarnings() }

// TokenCommand (app.TokenCommander) es `claude setup-token`, para
// ejecutarlo en una terminal.
func (t *Tool) TokenCommand(domain.Account) []string {
	return []string{filepath.Base(t.opt.Bin), "setup-token"}
}

// TokenSetupIntro (app.TokenGenerator) explica qué hace `claude
// setup-token` y qué permite el token; present pone delante la cuenta.
func (t *Tool) TokenSetupIntro(domain.Account) string {
	return "• Requiere plan Pro, Max, Ultra, Team o Enterprise.\n" +
		"• Dura un año y solo sirve para hablar con el modelo: no funcionan Remote\n" +
		"  Control ni los conectores de claude.ai (los MCP locales sí).\n" +
		"• Ahora se ejecuta `claude setup-token`: se abre el navegador para autorizar\n" +
		"  y al final Claude MUESTRA el token (no lo guarda). Cópialo y pégalo aquí\n" +
		"  cuando te lo pida copysse. No lo pegues en ningún otro sitio.\n"
}

// AuthModes (app.AuthModesDescriber) explica cómo llevar una cuenta de
// Claude Code a otro equipo, de mejor a peor, para la ayuda de `copysse
// auth`: iniciar sesión allí, la llave de acceso (token) o, solo para
// mudarse, mover la sesión (creds).
func (t *Tool) AuthModes() string { return authModesText(t.system()) }

func authModesText(goos string) string {
	out := "  Lo mejor, si el otro equipo tiene navegador: inicia sesión allí con\n" +
		"         copysse account login [NOMBRE]   (sesión propia de ese equipo).\n" +
		"  token  Llave de acceso (recomendado para seguir usando los dos equipos): token de\n" +
		"         `claude setup-token` (plan Pro, Max, Ultra, Team o Enterprise). Dura un año,\n" +
		"         no se renueva y no desconecta a nadie. Solo sirve para el modelo: no\n" +
		"         funcionan Remote Control ni los conectores de claude.ai (los MCP locales sí).\n" +
		"  creds  Mover mi sesión (NO oficial; solo para mudarte): lleva .credentials.json.\n" +
		"         Cuando el otro equipo renueve la sesión, ESTE dejará de funcionar.\n"
	if goos == "windows" {
		out += "  En Windows, la llave de la cuenta principal solo la recibe `claude` desde\n" +
			"  PowerShell con copysse activado; las cuentas extra (claude2…) la leen siempre.\n"
	}
	return out
}

// system es el sistema para el que se describen los modos (t.goos o el actual).
func (t *Tool) system() string {
	if t.goos != "" {
		return t.goos
	}
	return runtime.GOOS
}

// PreferredAuthModes (app.AuthModesOrderer) es el orden recomendado para
// llevar la cuenta: la llave de acceso (no desconecta a nadie) y, al final,
// mover la sesión (el equipo de origen deja de funcionar cuando el otro la
// renueva). Igual en todos los sistemas.
func (t *Tool) PreferredAuthModes(domain.Account) []domain.AuthMode {
	return []domain.AuthMode{domain.AuthToken, domain.AuthCreds}
}

// BareStatus (app.BareStatuser) es el estado que ve el `claude` a secas, sin
// el token de copysse: `claude auth status --json` en la carpeta de la
// cuenta, sin token.
func (t *Tool) BareStatus(ctx context.Context, acc domain.Account) (domain.AuthStatus, error) {
	res, ok, err := t.verifyStatus(ctx, configDirFor(acc), "")
	if err != nil {
		return domain.AuthStatus{Detail: err.Error()}, err
	}
	st := domain.AuthStatus{Verified: true, LoggedIn: ok, Method: res.AuthMethod, Detail: DescribeMethod(res.AuthMethod)}
	if ok && res.Email != "" {
		st.Email, st.EmailSource = res.Email, domain.EmailFromStatus
	}
	return st, nil
}

// RunningSessions (app.SessionsRunning) son las sesiones de Claude abiertas
// ahora en la carpeta de la cuenta.
func (t *Tool) RunningSessions(acc domain.Account) int {
	if acc.Home == "" {
		return 0
	}
	return len(runningSessionIDs(acc.Home))
}

// GenerateToken ejecuta `claude setup-token` en la terminal del usuario
// (app.TokenGenerator): Claude muestra el token y copysse lo pide después.
func (t *Tool) GenerateToken(ctx context.Context, _ domain.Account) error {
	err := t.interactive(ctx, sys.Cmd{Bin: t.opt.Bin, Args: []string{"setup-token"}})
	if errors.Is(err, sys.ErrNotInstalled) {
		return fmt.Errorf("no encontré `%s` en el PATH: instala Claude Code en este equipo", t.opt.Bin)
	}
	if err != nil {
		return fmt.Errorf("`%s setup-token` falló: %w", t.opt.Bin, err)
	}
	return nil
}

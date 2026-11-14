package claude

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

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

// AuthModes (app.AuthModesDescriber) explica los modos token y creds de
// Claude Code para la ayuda de `copysse auth`.
func (t *Tool) AuthModes() string {
	return "  token  recomendado y oficial: token de `claude setup-token` (plan Pro, Max, Ultra, Team o\n" +
		"         Enterprise). Dura un año y solo sirve para el modelo: no funcionan Remote\n" +
		"         Control ni los conectores de claude.ai (los MCP locales sí).\n" +
		"  creds  NO oficial: copia .credentials.json (Linux/Windows). El refreshToken queda\n" +
		"         compartido entre los dos equipos y uno de ellos puede perder la sesión.\n"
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

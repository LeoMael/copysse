package claude

import (
	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var _ app.RevokeGuider = (*Tool)(nil)

// RevokeGuide (app.RevokeGuider) explica cómo cerrar la sesión de la cuenta
// en este equipo y qué no se puede revocar en el servidor.
func (t *Tool) RevokeGuide(acc domain.Account) string {
	return "Cerrar sesión y revocar (Claude Code, cuenta " + accountName(acc) + ")\n\n" +
		"En este equipo:\n" +
		"  • Sesión de claude.ai (credenciales):\n" +
		"      " + logoutCommand(acc) + "\n" +
		"    Borra las credenciales locales de " + acc.Home + ".\n" +
		"  • Token guardado por copysse:\n" +
		"      copysse auth forget" + accountFlag(acc) + "\n" +
		"    Borra el archivo de token; las funciones de shell dejan de cargarlo.\n\n" +
		"En el servidor:\n" +
		"  • Revocar en el servidor un token de `claude setup-token` NO está documentado.\n" +
		"    Revisa la configuración de tu cuenta en claude.ai por si ofrece cerrar\n" +
		"    sesiones o autorizaciones. Si un token se filtró, contacta con el soporte\n" +
		"    de Anthropic y genera uno nuevo (copysse auth token setup" + accountFlag(acc) + ") para dejar\n" +
		"    de usar el viejo; sin revocación, el filtrado vale hasta que caduque (un año).\n" +
		"  • Si copiaste credenciales (--mode creds), los dos equipos comparten el\n" +
		"    refreshToken: cerrar sesión o renovar en uno puede dejar al otro sin sesión.\n\n" +
		"Archivos exportados (.copysse-auth): están cifrados, pero equivalen a una\n" +
		"contraseña. Bórralos del USB y no reutilices la frase de paso.\n"
}

// logoutCommand es `claude auth logout` para la cuenta: con su función de
// shell si la tiene o fijando CLAUDE_CONFIG_DIR si hace falta.
func logoutCommand(acc domain.Account) string {
	switch {
	case acc.Command != "":
		return acc.Command + " auth logout"
	case configDirFor(acc) != "":
		return EnvConfigDir + "=" + text.QuoteSh(configDirFor(acc)) + " claude auth logout"
	}
	return "claude auth logout"
}

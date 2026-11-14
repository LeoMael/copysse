package claude

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// credsShared avisa de que llevar las credenciales MUEVE la sesión: el
// refreshToken es de un solo uso, y cuando el otro equipo la renueve
// (pasa solo, en horas), Anthropic invalida la de este equipo.
const credsShared = "esto MUEVE tu sesión al otro equipo (no la comparte; NO es un mecanismo oficial): cuando el " +
	"otro equipo la renueve, este equipo dejará de funcionar y tendrás que iniciar sesión aquí de nuevo. Úsalo solo " +
	"para mudarte. Para seguir usando los dos equipos: inicia sesión en el otro (copysse account login) o usa la " +
	"llave de acceso (modo token: dura un año, no se renueva y no desconecta a nadie)"

// credsSharedImport es el mismo aviso visto desde el equipo de destino.
const credsSharedImport = "esta sesión se ha movido desde otro equipo (NO es un mecanismo oficial): cuando este " +
	"equipo la renueve, el de origen dejará de funcionar. Si quieres usar los dos, inicia sesión allí de nuevo o " +
	"usa la llave de acceso (modo token)"

// exportCreds lee las credenciales de la cuenta y devuelve solo
// {"claudeAiOauth": …}: nada más sale del equipo.
func (t *Tool) exportCreds(ctx context.Context, acc domain.Account) (string, []domain.Warning, error) {
	b, loc, err := t.readCredentials(ctx, acc.Home)
	if err != nil {
		return "", nil, err
	}
	warns := []domain.Warning{{Code: domain.WarnCredsShared, Text: credsShared}}
	if loc.Kind == KindKeychain {
		warns = append(warns, domain.Warning{Code: domain.WarnExperimental, Text: "credenciales leídas del " + loc.String()})
	}
	return string(b), warns, nil
}

// importCreds fusiona claudeAiOauth en las credenciales de la cuenta
// (archivo o Llavero), con respaldo de lo anterior, y verifica la sesión.
func (t *Tool) importCreds(ctx context.Context, acc domain.Account, data string) (*app.AuthImportResult, error) {
	w, err := t.writeCredentials(ctx, acc.Home, []byte(data))
	t.InvalidateStatus()
	res := &app.AuthImportResult{Mode: domain.AuthCreds, Backup: w.Backup, Warnings: w.Warnings}
	if err != nil {
		return res, err
	}
	res.Written = []string{w.Location.String()}
	// El aviso de un token guardado que tapa las credenciales lo da app.Auth.
	res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnCredsShared, Text: credsSharedImport})
	warns, err := t.verifyAfterImport(ctx, acc, "", MethodClaudeAI)
	res.Warnings = append(res.Warnings, warns...)
	return res, err
}

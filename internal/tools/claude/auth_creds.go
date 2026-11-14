package claude

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// credsShared avisa de que copiar credenciales comparte el refresh token.
const credsShared = "copiar credenciales NO es un mecanismo oficial: el refreshToken queda compartido entre " +
	"los dos equipos y, al renovarse en uno, el otro puede perder la sesión. El token (modo token) es la vía recomendada"

// credsSharedImport es el mismo aviso visto desde el equipo de destino.
const credsSharedImport = "estas credenciales son una copia (NO es un mecanismo oficial): el refreshToken queda " +
	"compartido con el equipo de origen y, al renovarse en uno, el otro puede perder la sesión. " +
	"El token (modo token) es la vía recomendada"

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

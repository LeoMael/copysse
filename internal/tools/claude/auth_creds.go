package claude

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// credsShared avisa, breve y sin alarmar, de que copiar la sesión (Copiar
// mi sesión) hace que los dos equipos la compartan: el refreshToken es de un
// solo uso, y cuando uno la renueve el otro puede quedarse fuera.
const credsShared = "los dos equipos comparten la sesión (no es un mecanismo oficial): si uno se queda fuera, " +
	"copysse te lo dirá en Gestión → Cuentas (o en copysse account list) y la vuelves a copiar. Sin navegador ni email " +
	"en ningún equipo"

// credsSharedImport es el mismo aviso visto desde el equipo de destino.
const credsSharedImport = "este equipo comparte la sesión con el de origen (no es un mecanismo oficial): si uno se " +
	"queda fuera, copysse te lo dirá en Gestión → Cuentas (o en copysse account list) y la vuelves a copiar"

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

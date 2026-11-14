package claude

import (
	"context"
	"fmt"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Export arma la carga del secreto de la cuenta: el token guardado o solo
// la sección claudeAiOauth de las credenciales, con los avisos para el
// usuario (credenciales compartidas, Llavero experimental, token con forma
// rara). No la cifra ni la escribe.
func (t *Tool) Export(ctx context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	var data string
	var warns []domain.Warning
	var err error
	switch mode {
	case domain.AuthToken:
		data, warns, err = t.exportToken(ctx, acc)
	case domain.AuthCreds:
		data, warns, err = t.exportCreds(ctx, acc)
	default:
		return domain.SecretPayload{}, nil, fmt.Errorf("modo %q no válido: usa token o creds", mode)
	}
	if err != nil {
		return domain.SecretPayload{}, nil, err
	}
	// SourceHost lo pone app.Auth (igual para todas las herramientas).
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: mode, Account: accountName(acc),
		CreatedAt: time.Now().UTC().Truncate(time.Second), Data: data}
	return p, warns, p.Validate()
}

// Import instala una carga validada en la cuenta (con respaldo de lo que
// reemplace) y la verifica con `claude auth status`. Un secreto que Claude
// rechaza es un error (queda instalado); no poder verificar, solo un aviso.
func (t *Tool) Import(ctx context.Context, acc domain.Account, p domain.SecretPayload) (*app.AuthImportResult, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if p.Tool != domain.ToolClaude {
		return nil, fmt.Errorf("la carga es para %s, no para Claude Code", p.Tool)
	}
	switch p.Mode {
	case domain.AuthToken:
		return t.importToken(ctx, acc, p.Data)
	case domain.AuthCreds:
		return t.importCreds(ctx, acc, p.Data)
	}
	return nil, fmt.Errorf("modo de carga desconocido: %q", p.Mode)
}

// LoginGuide explica cómo iniciar sesión a mano en la cuenta.
func (t *Tool) LoginGuide(acc domain.Account) string {
	flag := ""
	if !acc.IsMain() {
		flag = " --account " + acc.Name
	}
	return fmt.Sprintf("Para iniciar sesión en la cuenta %s (%s), de una de estas dos formas:\n"+
		"  • token de larga duración (recomendado; plan Pro, Max, Ultra, Team o Enterprise):\n"+
		"      copysse auth token setup%s   (ejecuta `claude setup-token` y lo guarda)\n"+
		"  • sesión de claude.ai: ejecuta `%s` y escribe /login\n",
		accountName(acc), acc.Home, flag, acc.Launcher())
}

func accountName(acc domain.Account) string {
	if acc.Name == "" {
		return domain.DefaultAccount
	}
	return acc.Name
}

// verifyAfterImport comprueba que Claude acepta lo instalado. want es el
// método esperado. Devuelve avisos y, si Claude lo rechaza, un error.
func (t *Tool) verifyAfterImport(ctx context.Context, acc domain.Account, token, want string) ([]domain.Warning, error) {
	warns := overrideWarnings()
	method, ok, err := t.verify(ctx, configDirFor(acc), token)
	switch {
	case err != nil:
		return append(warns, domain.Warning{Code: domain.WarnGeneric, Text: "no se pudo verificar: " + err.Error()}), nil
	case ok && method == want:
		return warns, nil
	case ok:
		return append(warns, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf(
			"claude auth status dice %s y se esperaba %s (¿apiKeyHelper en settings.json?)",
			DescribeMethod(method), DescribeMethod(want))}), nil
	}
	return warns, rejected(acc, method, want)
}

func rejected(acc domain.Account, method, want string) error {
	if want != MethodOAuthToken {
		return fmt.Errorf("Claude no acepta las credenciales (authMethod %s); puede que hayan caducado o se revocaran", method)
	}
	flag := ""
	if !acc.IsMain() {
		flag = " --account " + acc.Name
	}
	return fmt.Errorf("Claude no acepta el token (authMethod %s). Quedó guardado: vuelve a instalarlo con "+
		"copysse auth token install%s o bórralo con copysse auth forget%s", method, flag, flag)
}

// overrideWarnings avisa de variables del entorno que taparían lo instalado.
func overrideWarnings() []domain.Warning {
	var out []domain.Warning
	for _, k := range envOverrideVars() {
		out = append(out, domain.Warning{Code: domain.WarnTokenOverride, Text: fmt.Sprintf(
			"%s está definida en este entorno y tiene prioridad sobre el token y la sesión de claude.ai; "+
				"mientras exista, Claude Code la usará a ella (quítala con unset %s)", k, k)})
	}
	return out
}

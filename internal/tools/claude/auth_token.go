package claude

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var errNoTokenStore = fmt.Errorf("%w: el adaptador de Claude no tiene almacén de tokens", app.ErrMisconfig)

// exportToken devuelve el token guardado de la cuenta.
func (t *Tool) exportToken(ctx context.Context, acc domain.Account) (string, []domain.Warning, error) {
	if t.opt.Tokens == nil {
		return "", nil, errNoTokenStore
	}
	has, err := t.opt.Tokens.HasToken(ctx, domain.ToolClaude, accountName(acc))
	if err != nil {
		return "", nil, err
	}
	if !has {
		base := fmt.Sprintf("no hay token guardado para la cuenta %s", accountName(acc))
		return "", nil, app.WithSteps(fmt.Errorf("%s: genera uno con copysse auth token setup%s", base, accountFlag(acc)),
			base, app.StepNewToken)
	}
	tok, err := t.opt.Tokens.Token(ctx, domain.ToolClaude, accountName(acc))
	if err != nil {
		return "", nil, err
	}
	tok = strings.TrimSpace(tok)
	if err := t.ValidToken(tok); err != nil {
		base := fmt.Sprintf("la llave guardada de la cuenta %s %v: no la exporto", accountName(acc), err)
		return "", nil, app.WithSteps(fmt.Errorf("la llave guardada de la cuenta %s %w: no la exporto. Créala de nuevo con "+
			"copysse auth token setup%s o inicia sesión con copysse account login%s", accountName(acc), err,
			accountFlag(acc), loginArg(acc)), base, app.StepForgetBadToken, app.StepLogin, app.StepNewToken)
	}
	return tok, nil, nil
}

// loginArg es el nombre de la cuenta para `copysse account login` ("" = la principal).
func loginArg(acc domain.Account) string {
	if acc.IsMain() {
		return ""
	}
	return " " + acc.Name
}

// importToken guarda el token (respaldando otro distinto que hubiera) y lo
// verifica.
func (t *Tool) importToken(ctx context.Context, acc domain.Account, token string) (*app.AuthImportResult, error) {
	if t.opt.Tokens == nil {
		return nil, errNoTokenStore
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, errors.New("no se recibió ningún token")
	}
	t.InvalidateStatus() // la verificación de después no usa lo de antes
	if err := t.ValidToken(token); err != nil {
		return nil, fmt.Errorf("la llave recibida %w: no la instalo", err)
	}
	res := &app.AuthImportResult{Mode: domain.AuthToken}
	backup, err := t.backupOldToken(ctx, acc, token)
	if err != nil {
		return nil, err
	}
	if backup != "" {
		res.Backup = backup
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf(
			"la cuenta %s ya tenía otro token; se reemplaza. El anterior quedó en %s (permisos 600; bórralo cuando ya no lo necesites)",
			accountName(acc), backup)})
	}
	if err := t.opt.Tokens.SetToken(ctx, domain.ToolClaude, accountName(acc), token); err != nil {
		return nil, fmt.Errorf("guardar el token: %w", err)
	}
	res.Written = []string{"token de la cuenta " + accountName(acc)}
	warns, err := t.verifyAfterImport(ctx, acc, token, MethodOAuthToken)
	res.Warnings = append(res.Warnings, warns...)
	return res, err
}

// backupOldToken respalda el token guardado si es distinto del nuevo.
func (t *Tool) backupOldToken(ctx context.Context, acc domain.Account, token string) (string, error) {
	name := accountName(acc)
	has, err := t.opt.Tokens.HasToken(ctx, domain.ToolClaude, name)
	if err != nil || !has {
		return "", err
	}
	old, err := t.opt.Tokens.Token(ctx, domain.ToolClaude, name)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(old) == token {
		return "", nil
	}
	bk, err := t.secrets().BackupData("claude-"+name+".token", []byte(old+"\n"))
	if err != nil {
		return "", fmt.Errorf("la cuenta %s ya tenía otro token y no se pudo respaldar (no lo reemplazo): %w", name, err)
	}
	return bk, nil
}

func accountFlag(acc domain.Account) string {
	if acc.IsMain() {
		return ""
	}
	return " --account " + acc.Name
}

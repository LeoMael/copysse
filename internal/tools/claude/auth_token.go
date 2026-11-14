package claude

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TokenPrefix es el comienzo habitual de los tokens de `claude setup-token`.
// No está documentado: solo se usa para avisar, nunca para rechazar.
const TokenPrefix = "sk-ant-oat"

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
		return "", nil, fmt.Errorf("no hay token guardado para la cuenta %s: genera uno con copysse auth token setup%s",
			accountName(acc), accountFlag(acc))
	}
	tok, err := t.opt.Tokens.Token(ctx, domain.ToolClaude, accountName(acc))
	if err != nil {
		return "", nil, err
	}
	tok = strings.TrimSpace(tok)
	return tok, tokenShapeWarning(tok), nil
}

// tokenShapeWarning avisa si el token no tiene el prefijo habitual.
func tokenShapeWarning(tok string) []domain.Warning {
	if strings.HasPrefix(tok, TokenPrefix) {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnGeneric, Text: fmt.Sprintf(
		"el token no empieza por %q como suele ocurrir (el formato no está documentado; se guarda igual)", TokenPrefix)}}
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
	res := &app.AuthImportResult{Mode: domain.AuthToken, Warnings: tokenShapeWarning(token)}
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

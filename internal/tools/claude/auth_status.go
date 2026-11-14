package claude

import (
	"context"
	"fmt"
	"os"

	"copysse/internal/domain"
)

// Status verifica la cuenta con `claude auth status --json`, con el mismo
// entorno que le daría su función de shell: CLAUDE_CONFIG_DIR solo si la
// cuenta lo necesita y el token guardado si la cuenta lo usa (las
// registradas siempre que exista; la principal solo en modo token).
// Si no se puede verificar devuelve Verified=false y el motivo.
func (t *Tool) Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error) {
	st := domain.AuthStatus{Warnings: statusWarnings()}
	has, token, err := t.accountToken(ctx, acc)
	if err != nil {
		return st, err
	}
	st.HasToken = has
	res, ok, err := t.verifyStatus(ctx, configDirFor(acc), token)
	if err != nil {
		st.Detail = err.Error()
		return st, err
	}
	st.Verified, st.LoggedIn, st.Method, st.Detail = true, ok, res.AuthMethod, DescribeMethod(res.AuthMethod)
	st.ViaToken = token != ""
	// Con la llave por entorno, `claude auth status` no habla con el
	// servidor: dice que hay sesión con cualquier valor.
	st.FormatOnly = ok && st.ViaToken && res.AuthMethod == MethodOAuthToken
	if !ok {
		return st, nil
	}
	st.Email = res.Email
	if st.Email != "" {
		st.EmailSource = domain.EmailFromStatus
	} else if token != "" {
		st.Email = redact(t.storedLoginEmail(ctx, configDirFor(acc)), token)
		if st.Email != "" {
			st.EmailSource = domain.EmailFromStored
		}
	}
	return st, nil
}

// storedLoginEmail es el email del inicio de sesión de claude.ai guardado en
// la carpeta de la cuenta, para cuando la cuenta usa un token (que no lo
// dice): `claude auth status --json` otra vez, en la misma carpeta y sin el
// token (authCmd también quita las variables ANTHROPIC_*). No depende de
// storedClaudeAiLogin (Claude no siempre lo da con el token). Solo consulta
// el estado; "" si allí no hay una sesión de claude.ai o no se pudo comprobar.
func (t *Tool) storedLoginEmail(ctx context.Context, configDir string) string {
	res, ok, err := t.verifyStatus(ctx, configDir, "")
	if err != nil || !ok || res.AuthMethod != MethodClaudeAI {
		return ""
	}
	return res.Email
}

// statusWarnings avisa de las variables del entorno que cambian qué sesión
// usa Claude Code (la verificación se hace sin ellas).
func statusWarnings() []domain.Warning {
	var ws []domain.Warning
	if os.Getenv(EnvToken) != "" {
		ws = append(ws, domain.Warning{Code: domain.WarnTokenOverride, Text: EnvToken + " está definida en este entorno. " +
			"La usa el `claude` de la cuenta principal cuando no tiene función de copysse (no está en modo token), en lugar " +
			"de su sesión de claude.ai. Las funciones de copysse no la heredan: la reemplazan por el token de la cuenta o, " +
			"si la cuenta no tiene token propio, la quitan. El estado se verificó sin ella."})
	}
	return append(ws, overrideWarnings()...)
}

// accountToken devuelve si hay token guardado y el que usa la cuenta ("" si
// no lo usa).
func (t *Tool) accountToken(ctx context.Context, acc domain.Account) (bool, string, error) {
	if t.opt.Tokens == nil {
		return false, "", nil
	}
	has, err := t.opt.Tokens.HasToken(ctx, domain.ToolClaude, accountName(acc))
	if err != nil || !has {
		return false, "", err
	}
	if acc.IsMain() && acc.AuthMode != domain.AuthToken {
		return true, "", nil
	}
	tok, err := t.opt.Tokens.Token(ctx, domain.ToolClaude, accountName(acc))
	if err != nil {
		return true, "", fmt.Errorf("leer el token de %s: %w", acc.Name, err)
	}
	return true, tok, nil
}

// Logout ejecuta `claude auth logout` en la carpeta de la cuenta (sin
// heredar tokens ni claves de otra cuenta).
func (t *Tool) Logout(ctx context.Context, acc domain.Account) error {
	defer t.InvalidateStatus()
	c := t.authCmd(configDirFor(acc), "", t.opt.VerifyTimeout, "auth", "logout")
	c.Dir = os.TempDir()
	out, err := t.opt.Runner.Run(ctx, c)
	if err != nil {
		return runError("auth logout", err)
	}
	if out.ExitCode != 0 {
		return fmt.Errorf("`claude auth logout` terminó con código %d: %s", out.ExitCode,
			cutDetail(string(out.Stderr)+"\n"+string(out.Stdout)))
	}
	return nil
}

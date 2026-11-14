package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"copysse/internal/infra/sys"
)

// Métodos de `claude auth status --json` (campo authMethod).
const (
	MethodNone       = "none"
	MethodClaudeAI   = "claude.ai"
	MethodOAuthToken = "oauth_token"
	MethodAPIKey     = "api_key"
	MethodKeyHelper  = "api_key_helper"
	MethodThirdParty = "third_party"
)

// EnvToken es la variable con la que Claude Code recibe un token.
const EnvToken = "CLAUDE_CODE_OAUTH_TOKEN"

// overrideVars tienen prioridad sobre CLAUDE_CODE_OAUTH_TOKEN (y sobre las
// credenciales de claude.ai) según la documentación.
var overrideVars = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"}

// envOverrideVars lista las variables definidas en el entorno actual que se
// imponen al token o a las credenciales (solo nombres, nunca valores).
func envOverrideVars() []string {
	var out []string
	for _, k := range overrideVars {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			out = append(out, k)
		}
	}
	return out
}

// statusJSON es lo que interesa de `claude auth status --json` (nunca
// incluye secretos: el email es la cuenta de claude.ai).
type statusJSON struct {
	LoggedIn   *bool  `json:"loggedIn"`
	AuthMethod string `json:"authMethod"`
	Email      string `json:"email"`
}

// verify es verifyStatus reducido al authMethod.
func (t *Tool) verify(ctx context.Context, configDir, token string) (method string, ok bool, err error) {
	st, ok, err := t.verifyStatus(ctx, configDir, token)
	return st.AuthMethod, ok, err
}

// verifyStatus ejecuta `claude auth status --json` con
// CLAUDE_CONFIG_DIR=configDir (si está vacío no se fija) y, si token no está
// vacío, CLAUDE_CODE_OAUTH_TOKEN=token por entorno, nunca por argv (ver
// authCmd). Devuelve lo que dice Claude y ok=true si hay sesión (código 0).
// Un código 1 es "sin sesión" (ok=false, sin error).
func (t *Tool) verifyStatus(ctx context.Context, configDir, token string) (statusJSON, bool, error) {
	out, err := t.opt.Runner.Run(ctx, t.authCmd(configDir, token, t.opt.VerifyTimeout, "auth", "status", "--json"))
	if err != nil {
		return statusJSON{}, false, runError("auth status", err)
	}
	code := out.ExitCode
	var st statusJSON
	if err := json.Unmarshal(bytes.TrimSpace(out.Stdout), &st); err != nil || st.AuthMethod == "" {
		return statusJSON{}, false, fmt.Errorf("respuesta inesperada de `claude auth status --json` (código %d): %s",
			code, cutDetail(redact(string(out.Stderr), token)))
	}
	st.Email = redact(st.Email, token)
	switch code {
	case 0:
		return st, st.LoggedIn == nil || *st.LoggedIn, nil
	case 1:
		return st, false, nil
	}
	return st, false, fmt.Errorf("`claude auth status` terminó con código %d", code)
}

// runError traduce el fallo de Runner al ejecutar `claude <what>` (no
// instalado, sin respuesta a tiempo u otro). Runner nunca repite argv ni el
// entorno, así que el token no puede aparecer.
func runError(what string, err error) error {
	switch {
	case errors.Is(err, sys.ErrNotInstalled):
		return errors.New("no encontré `claude` en el PATH: instala Claude Code en este equipo")
	case errors.Is(err, sys.ErrTimeout):
		return fmt.Errorf("`claude %s` tardó demasiado", what)
	}
	return fmt.Errorf("no se pudo ejecutar `claude %s`: %w", what, err)
}

// authCmd es una ejecución de claude con el entorno actual sin
// CLAUDE_CONFIG_DIR, sin CLAUDE_CODE_OAUTH_TOKEN heredado y sin
// ANTHROPIC_API_KEY ni ANTHROPIC_AUTH_TOKEN (así se comprueba la credencial
// que instaló copysse y no la variable que la taparía), fijando configDir y
// token (por entorno, nunca por argv) si no están vacíos.
func (t *Tool) authCmd(configDir, token string, timeout time.Duration, args ...string) sys.Cmd {
	c := sys.Cmd{Bin: t.opt.Bin, Args: args, Timeout: timeout,
		Unset: append([]string{EnvConfigDir, EnvToken}, overrideVars...)}
	if configDir != "" {
		c.Env = append(c.Env, EnvConfigDir+"="+configDir)
	}
	if token != "" {
		c.Env = append(c.Env, EnvToken+"="+token)
	}
	return c
}

func redact(s, token string) string {
	if token != "" {
		s = strings.ReplaceAll(s, token, "[token]")
	}
	return s
}

func cutDetail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	if s == "" {
		s = "sin detalles"
	}
	return s
}

// DescribeMethod explica en castellano un authMethod.
func DescribeMethod(m string) string {
	switch m {
	case MethodNone:
		return "sin sesión"
	case MethodClaudeAI:
		return "sesión de claude.ai (credenciales)"
	case MethodOAuthToken:
		return "token de larga duración (CLAUDE_CODE_OAUTH_TOKEN)"
	case MethodAPIKey:
		return "clave de API (ANTHROPIC_API_KEY o ANTHROPIC_AUTH_TOKEN)"
	case MethodKeyHelper:
		return "apiKeyHelper de settings.json"
	case MethodThirdParty:
		return "proveedor externo (Bedrock, Vertex, …)"
	case "":
		return "desconocido"
	}
	return m
}

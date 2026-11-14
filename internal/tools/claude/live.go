package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Comprobación real de la sesión (app.LiveProber): `claude auth status` no
// habla con el servidor cuando la cuenta usa CLAUDE_CODE_OAUTH_TOKEN (dice
// que hay sesión con cualquier valor), así que la única prueba de verdad es
// pedirle una respuesta mínima. Gasta un poco de la cuota de la cuenta y
// solo se ejecuta si el usuario lo pide (copysse auth status --live, o el
// botón de la app de escritorio).

// liveTimeout limita la comprobación real.
const liveTimeout = 60 * time.Second

// liveArgs es la llamada no interactiva más barata: un turno, una palabra,
// sin guardar la sesión (no aparece en /resume ni en la carpeta de la
// cuenta) y con la respuesta en JSON para saber si fue un error.
var liveArgs = []string{"-p", "ok", "--max-turns", "1", "--no-session-persistence", "--output-format", "json"}

// liveAuthHints son trozos de un error de inicio de sesión en la respuesta
// de Claude (en minúsculas). La respuesta nunca se muestra: solo se busca
// esto en ella.
var liveAuthHints = []string{"401", "403", "unauthorized", "authentication", "invalid api key", "oauth",
	"/login", "not logged in", "credential", "expired", "revoked"}

var _ app.LiveProber = (*Tool)(nil)

// liveJSON es lo que interesa de `claude -p --output-format json`.
type liveJSON struct {
	IsError bool   `json:"is_error"`
	Subtype string `json:"subtype"`
}

// ProbeLive ejecuta `claude -p ok --max-turns 1` con el mismo entorno que el
// comando de la cuenta (su carpeta y, si la usa, su llave por entorno), en
// la carpeta temporal y con 60 s como mucho. Descarta la respuesta.
func (t *Tool) ProbeLive(ctx context.Context, acc domain.Account) (app.LiveProbe, error) {
	_, token, err := t.accountToken(ctx, acc)
	if err != nil {
		return app.LiveProbe{}, err
	}
	c := t.authCmd(configDirFor(acc), token, liveTimeout, liveArgs...)
	c.Dir = os.TempDir()
	out, err := t.opt.Runner.Run(ctx, c)
	if err != nil {
		return app.LiveProbe{}, runError("-p", err)
	}
	return liveOutcome(out.ExitCode, out.Stdout, out.Stderr), nil
}

// liveOutcome clasifica la respuesta sin guardarla.
func liveOutcome(code int, stdout, stderr []byte) app.LiveProbe {
	var res liveJSON
	parsed := json.Unmarshal(bytes.TrimSpace(stdout), &res) == nil
	if code == 0 && parsed && !res.IsError {
		return app.LiveProbe{Outcome: app.LiveOK}
	}
	if code == 0 && parsed && res.Subtype == "error_max_turns" {
		// Llegó a responder (agotó el único turno): la sesión vale.
		return app.LiveProbe{Outcome: app.LiveOK}
	}
	all := strings.ToLower(string(stdout) + "\n" + string(stderr))
	for _, h := range liveAuthHints {
		if strings.Contains(all, h) {
			return app.LiveProbe{Outcome: app.LiveRejected, ExitCode: code}
		}
	}
	return app.LiveProbe{Outcome: app.LiveUnknown, ExitCode: code}
}

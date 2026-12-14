package codex

import (
	"context"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/sys"
)

// defaultTimeout limita cuánto se espera a `codex --version` y
// `codex login status`.
const defaultTimeout = 60 * time.Second

// Tool es el adaptador de Codex CLI.
type Tool struct {
	// Bin es el ejecutable de Codex ("" = "codex", buscado en PATH). Las
	// pruebas lo cambian por un script falso.
	Bin string
	// Timeout limita cada ejecución de Codex (0 = 60 s).
	Timeout time.Duration
	// Secrets escribe auth.json y su respaldo (0600 + ACL). Sin
	// Secrets.Backup no se puede reemplazar un auth.json existente.
	Secrets secretwrite.Writer
	// Runner ejecuta Codex (el valor cero sirve).
	Runner sys.Runner
	// UserHome es la carpeta personal de donde sale ~/.agents/skills ("" =
	// la del usuario actual). Las pruebas lo cambian por una carpeta temporal.
	UserHome string
}

// New devuelve el adaptador con el ejecutable "codex" del PATH y el escritor
// de secretos w.
func New(w secretwrite.Writer) *Tool { return &Tool{Secrets: w} }

var (
	_ app.Tool               = (*Tool)(nil)
	_ app.UsageProber        = (*Tool)(nil)
	_ app.SessionCatalog     = (*Tool)(nil)
	_ app.SessionExporter    = (*Tool)(nil)
	_ app.SessionImporter    = (*Tool)(nil)
	_ app.AuthProvider       = (*Tool)(nil)
	_ app.LoginGuider        = (*Tool)(nil)
	_ app.AuthLogout         = (*Tool)(nil)
	_ app.RevokeGuider       = (*Tool)(nil)
	_ app.AccountProvisioner = (*Tool)(nil)
	_ app.SecretFiler        = (*Tool)(nil)
	_ app.Resumer            = (*Tool)(nil)
	_ app.AuthModesDescriber = (*Tool)(nil)
	_ app.Describer          = (*Tool)(nil)
	_ app.AccountLayout      = Layout{}
)

// ID devuelve domain.ToolCodex.
func (t *Tool) ID() domain.ToolID { return domain.ToolCodex }

// Layout describe las carpetas CODEX_HOME de cada cuenta.
func (t *Tool) Layout() app.AccountLayout { return Layout{} }

// Detect ejecuta `codex --version`. ok=false si Codex no está instalado;
// version es "" si está pero no dice su versión.
func (t *Tool) Detect(ctx context.Context) (string, bool) {
	res, err := t.run(ctx, "", "--version")
	if err != nil {
		return "", false
	}
	f := strings.Fields(res.stdout)
	if res.code != 0 || len(f) == 0 {
		return "", true
	}
	return f[len(f)-1], true
}

func (t *Tool) bin() string {
	if t.Bin != "" {
		return t.Bin
	}
	return "codex"
}

func (t *Tool) timeout() time.Duration {
	if t.Timeout > 0 {
		return t.Timeout
	}
	return defaultTimeout
}

// DisplayName es el nombre para mostrar (app.Describer).
func (t *Tool) DisplayName() string { return "Codex" }

// Experimental dice si el soporte es experimental (app.Describer).
func (t *Tool) Experimental() bool { return false }

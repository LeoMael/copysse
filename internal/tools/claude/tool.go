package claude

import (
	"context"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
	"copysse/internal/infra/sys"
)

// Options configura el adaptador. Todos los campos son opcionales.
type Options struct {
	// Tokens guarda los tokens de larga duración; nil = sin modo token.
	Tokens app.TokenStore
	// Bin es el ejecutable de Claude Code (se busca en PATH); "" = "claude".
	Bin string
	// VerifyTimeout limita `claude auth status`; 0 = 60 s.
	VerifyTimeout time.Duration
	// Secrets escribe las credenciales y sus respaldos (0600 + ACL). Sin
	// Secrets.Backup no se puede reemplazar un secreto existente.
	Secrets secretwrite.Writer
	// Runner ejecuta claude y security (el valor cero sirve).
	Runner sys.Runner
	// StatusTTL guarda durante ese tiempo lo que dicen `claude auth status`
	// y `claude --version` (0 = sin caché; ver status_cache.go).
	StatusTTL time.Duration
}

// Tool es el adaptador de Claude Code.
type Tool struct {
	opt Options
	kc  keychain
	// interactive ejecuta un programa en la terminal del usuario
	// (Runner.RunInteractive; las pruebas lo cambian).
	interactive func(ctx context.Context, c sys.Cmd) error
	// autoTimeout limita GenerateTokenAuto (0 = tokenAutoTimeout; las
	// pruebas lo acortan).
	autoTimeout time.Duration
	// goos y getenv describen el sistema donde se crea una cuenta
	// (PlanProvision); "" y nil = runtime.GOOS y os.Getenv.
	goos   string
	getenv func(string) string
	cache  *statusCache // nil = sin caché
	// homeDir es la carpeta personal (nil = os.UserHomeDir).
	homeDir func() (string, error)
	// usageHTTP pregunta los límites en vivo (nil = defaultUsageHTTP) y
	// clock da la hora (nil = time.Now); las pruebas los cambian.
	usageHTTP usageHTTP
	clock     func() time.Time
}

var (
	_ app.Tool               = (*Tool)(nil)
	_ app.UsageProber        = (*Tool)(nil)
	_ app.SessionCatalog     = (*Tool)(nil)
	_ app.SessionExporter    = (*Tool)(nil)
	_ app.SessionImporter    = (*Tool)(nil)
	_ app.AuthProvider       = (*Tool)(nil)
	_ app.AuthLogout         = (*Tool)(nil)
	_ app.LoginGuider        = (*Tool)(nil)
	_ app.AccountProvisioner = (*Tool)(nil)
	_ app.TokenGenerator     = (*Tool)(nil)
	_ app.TokenEnvVarer      = (*Tool)(nil)
	_ app.SecretFiler        = (*Tool)(nil)
	_ app.EnvOverrider       = (*Tool)(nil)
	_ app.Resumer            = (*Tool)(nil)
	_ app.AuthModesDescriber = (*Tool)(nil)
	_ app.Describer          = (*Tool)(nil)
	_ app.TokenCommander     = (*Tool)(nil)
	_ app.BareStatuser       = (*Tool)(nil)
	_ app.SessionsRunning    = (*Tool)(nil)
	_ app.AuthModesOrderer   = (*Tool)(nil)
)

// New crea el adaptador.
func New(o Options) *Tool {
	if o.Bin == "" {
		o.Bin = "claude"
	}
	if o.VerifyTimeout == 0 {
		o.VerifyTimeout = 60 * time.Second
	}
	kc := defaultKeychain()
	kc.runner = o.Runner
	return &Tool{opt: o, kc: kc, interactive: o.Runner.RunInteractive, cache: newStatusCache(o.StatusTTL)}
}

// ID devuelve domain.ToolClaude.
func (t *Tool) ID() domain.ToolID { return domain.ToolClaude }

// Layout describe las carpetas de cuenta de Claude Code.
func (t *Tool) Layout() app.AccountLayout { return layout{} }

// Detect ejecuta `claude --version` y devuelve la primera palabra (con la
// caché de StatusTTL).
func (t *Tool) Detect(ctx context.Context) (string, bool) { return t.cachedVersion(ctx) }

func (t *Tool) detect(ctx context.Context) (string, bool) {
	out, err := t.opt.Runner.Run(ctx, sys.Cmd{Bin: t.opt.Bin, Args: []string{"--version"}, Timeout: 20 * time.Second})
	if err != nil || out.ExitCode != 0 {
		return "", false
	}
	f := strings.Fields(string(out.Stdout))
	if len(f) == 0 {
		return "", true
	}
	return f[0], true
}

// DisplayName es el nombre para mostrar (app.Describer).
func (t *Tool) DisplayName() string { return "Claude Code" }

// Experimental dice si el soporte es experimental (app.Describer).
func (t *Tool) Experimental() bool { return false }

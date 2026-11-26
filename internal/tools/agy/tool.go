package agy

// Tool: el adaptador de agy para internal/app.

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Tool es el adaptador EXPERIMENTAL de agy. Implementa app.Tool,
// app.SessionCatalog, app.SessionExporter, app.SessionImporter,
// app.LoginGuider, app.Resumer y los puertos de extensiones
// (app.ExtensionCatalog, app.ExtensionReader y app.ExtensionWriter, en
// ext_*.go), AccountLoginer y AuthStatusProvider. No exporta credenciales.
type Tool struct {
	// Bin es el ejecutable ("" = "agy" en el PATH).
	Bin string
	// Dir es la carpeta de datos cuando la cuenta no trae Home ("" =
	// DefaultDir()).
	Dir string
	// ConfigDir permite inyectar la carpeta config donde viven sus
	// extensiones de usuario ("" = hermana de la carpeta de datos, ver
	// ext_paths.go). Se inyecta en las pruebas.
	ConfigDir string
	// Runner ejecuta agy (el valor cero sirve).
	Runner sys.Runner
}

var (
	_ app.Tool            = (*Tool)(nil)
	_ app.SessionCatalog  = (*Tool)(nil)
	_ app.SessionExporter = (*Tool)(nil)
	_ app.SessionImporter = (*Tool)(nil)
	_ app.LoginGuider     = (*Tool)(nil)
	_ app.Resumer         = (*Tool)(nil)
	_ app.Describer       = (*Tool)(nil)
	_ app.SessionLogger   = (*Tool)(nil)
)

// New devuelve el adaptador con los valores por defecto.
func New() *Tool { return &Tool{} }

// ID es domain.ToolAgy.
func (t *Tool) ID() domain.ToolID { return domain.ToolAgy }

// Layout separates the Gemini root of each account.
func (t *Tool) Layout() app.AccountLayout { return layout{} }

// Detect ejecuta `agy --version` y devuelve la versión ("1.5.8").
func (t *Tool) Detect(ctx context.Context) (string, bool) {
	bin := t.Bin
	if bin == "" {
		bin = "agy"
	}
	out, err := t.Runner.Run(ctx, sys.Cmd{Bin: bin, Args: []string{"--version"}, Env: []string{"NO_COLOR=1"},
		Timeout: 30 * time.Second})
	if err != nil || out.ExitCode != 0 {
		return "", false
	}
	f := strings.Fields(string(out.Stdout))
	if len(f) == 0 {
		return "", true
	}
	return text.Sanitize(strings.TrimPrefix(f[len(f)-1], "v")), true
}

// storeFor elige la carpeta de datos: la de la cuenta, la de Tool.Dir o la
// predeterminada.
func (t *Tool) storeFor(acc domain.Account) (store, error) {
	switch {
	case acc.Home != "":
		return store{dir: filepath.Join(acc.Home, "antigravity-cli")}, nil
	case t.Dir != "":
		return store{dir: t.Dir}, nil
	}
	d, err := DefaultDir()
	if err != nil {
		return store{}, err
	}
	return store{dir: d}, nil
}

// DisplayName es el nombre para mostrar (app.Describer).
func (t *Tool) DisplayName() string { return "Antigravity CLI" }

// Experimental dice si el soporte es experimental (app.Describer).
func (t *Tool) Experimental() bool { return true }

package opencode

// Tool: el adaptador de opencode para internal/app.

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Tool es el adaptador de opencode. Implementa app.Tool, app.SessionCatalog,
// app.SessionExporter, app.NativeImporter (no app.SessionImporter),
// app.AuthProvider, app.CredentialSwitcher, app.LoginGuider,
// app.Resumer y app.AuthModesDescriber.
type Tool struct {
	Client *Client
}

var (
	_ app.Tool               = (*Tool)(nil)
	_ app.SessionCatalog     = (*Tool)(nil)
	_ app.SessionExporter    = (*Tool)(nil)
	_ app.NativeImporter     = (*Tool)(nil)
	_ app.AuthProvider       = (*Tool)(nil)
	_ app.CredentialSwitcher = (*Tool)(nil)
	_ app.LoginGuider        = (*Tool)(nil)
	_ app.Resumer            = (*Tool)(nil)
	_ app.AuthModesDescriber = (*Tool)(nil)
	_ app.Describer          = (*Tool)(nil)
)

// New devuelve el adaptador sobre c (nil = un Client por defecto).
func New(c *Client) *Tool {
	if c == nil {
		c = &Client{}
	}
	return &Tool{Client: c}
}

// ID es domain.ToolOpenCode.
func (t *Tool) ID() domain.ToolID { return domain.ToolOpenCode }

// Detect ejecuta `opencode --version` y devuelve la versión ("2.2.5").
func (t *Tool) Detect(ctx context.Context) (string, bool) {
	out, err := t.Client.output(ctx, "", "--version")
	if err != nil {
		return "", false
	}
	return parseVersion(out), true
}

// Layout es nil: opencode no elige su carpeta por una variable de cuenta;
// sus cuentas son credenciales nativas por proveedor (CredentialSwitcher).
func (t *Tool) Layout() app.AccountLayout { return nil }

// DisplayName es el nombre para mostrar (app.Describer).
func (t *Tool) DisplayName() string { return "OpenCode" }

// Experimental dice si el soporte es experimental (app.Describer).
func (t *Tool) Experimental() bool { return false }

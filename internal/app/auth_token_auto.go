package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// AutoToken genera el token de la cuenta con el TokenAutoGenerator de la
// herramienta (mostrando el flujo con ui) y lo instala como InstallToken:
// respaldo de otro token distinto, modo token en el registro y
// verificación. El token nunca sale de aquí: el resultado no lo lleva. Una
// vez generado, la instalación no se interrumpe aunque se cancele ctx.
func (a *Auth) AutoToken(ctx context.Context, tg Target, ui TokenFlowUI) (*AuthInstallResult, error) {
	if ui == nil {
		return nil, fmt.Errorf("%w: falta TokenFlowUI", ErrMisconfig)
	}
	_, gen, err := port[TokenAutoGenerator](a.d.Tools, tg.Tool, "generar un token automáticamente")
	if err != nil {
		return nil, err
	}
	_, prov, err := port[AuthProvider](a.d.Tools, tg.Tool, "instalar un token")
	if err != nil {
		return nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	token, err := gen.GenerateTokenAuto(ctx, acc, ui)
	if err != nil {
		return nil, fmt.Errorf("generar el token: %w", err)
	}
	return a.installGenerated(context.WithoutCancel(ctx), prov, tg.Tool, acc, strings.TrimSpace(token))
}

// installGenerated instala un token recién generado en acc.
func (a *Auth) installGenerated(ctx context.Context, prov AuthProvider, tool domain.ToolID, acc domain.Account, token string) (*AuthInstallResult, error) {
	if token == "" {
		return nil, fmt.Errorf("la herramienta no devolvió ningún token: %w", ErrFallback)
	}
	if t, err := lookupTool(a.d.Tools, tool); err == nil {
		if v, ok := As[TokenValidator](t); ok && v.ValidToken(token) != nil {
			return nil, fmt.Errorf("la herramienta devolvió algo que no es una llave válida: %w", ErrFallback)
		}
	}
	return a.installTokenIn(ctx, prov, tool, acc, token)
}

package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// LiveCheck es el resultado de ProbeLive.
type LiveCheck struct {
	Account  domain.Account
	Probe    LiveProbe
	ToolName string
}

// ProbeLive comprueba de verdad, contra el servidor, que la sesión de la
// cuenta tg funciona (LiveProber de la herramienta). Gasta un poco de la
// cuota de la cuenta: solo se llama si el usuario lo pide expresamente (no
// forma parte de Status). La respuesta de la herramienta se descarta.
func (a *Auth) ProbeLive(ctx context.Context, tg Target) (*LiveCheck, error) {
	_, lp, err := port[LiveProber](a.d.Tools, tg.Tool, "comprobar la sesión contra el servidor")
	if err != nil {
		return nil, err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, err
	}
	p, err := lp.ProbeLive(ctx, acc)
	if err != nil {
		return nil, fmt.Errorf("comprobar la sesión de %s: %w", acc.Name, err)
	}
	return &LiveCheck{Account: acc, Probe: p, ToolName: toolName(a.d.Tools, acc.Tool)}, nil
}

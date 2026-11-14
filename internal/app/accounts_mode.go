package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// RecordAuthMode guarda en el registro el modo de inicio de sesión de la
// cuenta (la principal se registra si hacía falta) y regenera las
// funciones de shell, que dependen de él. Las herramientas sin cuentas
// propias (sin variable de carpeta) no se registran.
func (a *Accounts) RecordAuthMode(ctx context.Context, acc domain.Account, mode domain.AuthMode) ([]string, error) {
	if !mode.Valid() {
		return nil, fmt.Errorf("modo de inicio de sesión no válido: %q", mode)
	}
	t, err := lookupTool(a.d.Tools, acc.Tool)
	if err != nil {
		return nil, err
	}
	if !Capabilities(t).Accounts {
		return nil, nil
	}
	acc.AuthMode = mode
	if acc.IsMain() {
		acc.Name, acc.Command, acc.IsDefault = domain.DefaultAccount, string(acc.Tool), true
	}
	if err := a.d.Repo.Save(ctx, acc); err != nil {
		return nil, fmt.Errorf("no se pudo guardar el registro de cuentas: %w", err)
	}
	paths, _, err := regenerate(ctx, a.d.Repo, a.d.Shell, a.d.act())
	if err != nil {
		return paths, fmt.Errorf("no se pudieron regenerar las funciones de shell: %w", err)
	}
	return paths, nil
}

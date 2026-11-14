package app

import (
	"context"
	"fmt"
	"strconv"

	"copysse/internal/domain"
)

// maxNumbered es el último número que prueba NextAccount.
const maxNumbered = 99

var _ AccountCreator = (*Accounts)(nil)

// NextAccount es la siguiente cuenta libre de la numeración de tool: el
// primer N ≥ 2 sin cuenta registrada con ese nombre, cuyo comando
// <herramienta>N no esté ocupado ni reservado y cuya carpeta (según el
// layout de la herramienta) no exista. Por ejemplo, para Claude: cuenta
// "2", comando claude2, carpeta ~/.claude-2.
func (a *Accounts) NextAccount(ctx context.Context, tool domain.ToolID) (name, command string, err error) {
	_, layout, err := multiLayout(a.d.Tools, tool)
	if err != nil {
		return "", "", err
	}
	for n := 2; n <= maxNumbered; n++ {
		name, command = strconv.Itoa(n), string(tool)+strconv.Itoa(n)
		free, err := a.numberFree(ctx, layout, tool, name, command)
		if err != nil {
			return "", "", err
		}
		if free {
			return name, command, nil
		}
	}
	return "", "", fmt.Errorf("no queda ningún número libre para otra cuenta de %s (hasta el %d): indica un nombre", tool, maxNumbered)
}

// numberFree dice si la cuenta numerada name (con su comando) se puede crear.
func (a *Accounts) numberFree(ctx context.Context, layout AccountLayout, tool domain.ToolID, name, command string) (bool, error) {
	if _, ok, err := a.d.Repo.Get(ctx, tool, name); err != nil || ok {
		if err != nil {
			return false, fmt.Errorf("leer el registro de cuentas: %w", err)
		}
		return false, nil
	}
	if a.checkCommand(ctx, command) != nil {
		return false, nil
	}
	home, err := layout.Home(name)
	if err != nil {
		return false, fmt.Errorf("carpeta de la cuenta %s: %w", name, err)
	}
	exists, err := a.d.Homes.Exists(ctx, home)
	if err != nil {
		return false, fmt.Errorf("comprobar %s: %w", home, err)
	}
	return !exists, nil
}

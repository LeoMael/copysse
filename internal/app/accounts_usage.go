package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// UsageRow son los límites de uso de una cuenta (`account usage`).
type UsageRow struct {
	Account domain.Account
	// Supported: la herramienta sabe dónde apunta sus límites (UsageReader).
	Supported bool
	// Usage es nil si no hay dato (la cuenta aún no lo apuntó o no se pudo leer).
	Usage *domain.Usage
	Err   error
}

// Usage lee los límites de uso de las cuentas de tool ("" = las mismas que
// Overview). Solo lee lo que cada herramienta dejó en disco: ni red ni
// procesos. Si dos cuentas son la misma en el proveedor (Usage.Owner), las
// dos muestran el dato más reciente, porque comparten límites.
func (a *AccountOverview) Usage(ctx context.Context, tool domain.ToolID) ([]UsageRow, error) {
	ts, err := a.overviewTools(ctx, tool)
	if err != nil {
		return nil, err
	}
	var rows []UsageRow
	for _, t := range ts {
		list, err := a.accounts.ListAccounts(ctx, t.ID())
		if err != nil {
			return nil, err
		}
		reader, ok := As[UsageReader](t)
		for _, acc := range list {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			rows = append(rows, a.usage(ctx, reader, ok, acc))
		}
	}
	shareFreshest(rows)
	return rows, nil
}

func (a *AccountOverview) usage(ctx context.Context, r UsageReader, supported bool, acc domain.Account) UsageRow {
	row := UsageRow{Account: acc, Supported: supported}
	if !supported {
		return row
	}
	if acc.Home != "" && !acc.IsMain() {
		if ok, err := a.homes.Exists(ctx, acc.Home); err != nil || !ok {
			return row
		}
	}
	u, ok, err := r.Usage(ctx, acc)
	switch {
	case err != nil:
		row.Err = fmt.Errorf("límites de %s: %w", acc.Name, err)
	case ok:
		row.Usage = &u
	}
	return row
}

// shareFreshest da a las cuentas de la misma herramienta con el mismo Owner
// el dato más reciente de todas ellas.
func shareFreshest(rows []UsageRow) {
	best := map[string]*domain.Usage{}
	key := func(r UsageRow) string {
		if r.Usage == nil || r.Usage.Owner == "" {
			return ""
		}
		return string(r.Account.Tool) + "\x00" + r.Usage.Owner
	}
	for _, r := range rows {
		if k := key(r); k != "" && (best[k] == nil || r.Usage.ReadAt.After(best[k].ReadAt)) {
			best[k] = r.Usage
		}
	}
	for i, r := range rows {
		if k := key(r); k != "" {
			u := *best[k]
			rows[i].Usage = &u
		}
	}
}

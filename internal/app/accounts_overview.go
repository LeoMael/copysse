package app

import (
	"context"
	"fmt"
	"sync"

	"copysse/internal/domain"
)

// AccountOverview arma `account list` (CLI y TUI): las cuentas con su estado
// de inicio de sesión y su número de sesiones. Se construye con
// NewAccountOverview.
type AccountOverview struct {
	tools    ToolSource
	accounts AccountLookup
	repo     AccountRepo
	homes    HomeStore
}

// NewAccountOverview valida las dependencias y construye el servicio.
func NewAccountOverview(tools ToolSource, accounts AccountLookup, repo AccountRepo, homes HomeStore) (*AccountOverview, error) {
	err := requireDeps("AccountOverview", has("Tools", tools != nil), has("Accounts", accounts != nil),
		has("Repo", repo != nil), has("Homes", homes != nil))
	if err != nil {
		return nil, err
	}
	return &AccountOverview{tools: tools, accounts: accounts, repo: repo, homes: homes}, nil
}

// OverviewRow es una fila de `account list`: la cuenta, su estado de
// inicio de sesión y cuántas sesiones tiene.
type OverviewRow struct {
	Account    domain.Account
	HomeExists bool
	Status     *domain.AuthStatus // nil si la herramienta no informa del estado
	StatusErr  error
	Sessions   int // -1 si no se pudo contar o la herramienta no tiene catálogo
}

// SessionClosed indica que la sesión copiada de la cuenta (modo creds) se
// cerró en este equipo: la herramienta lo comprobó y ya no hay sesión
// (domain.SessionClosed). Una cuenta sin carpeta no cuenta.
func (r OverviewRow) SessionClosed() bool {
	return r.Status != nil && r.StatusErr == nil && (r.HomeExists || r.Account.IsMain()) &&
		domain.SessionClosed(r.Account, *r.Status)
}

// Overview lista las cuentas de la herramienta (tool "" = de todas las que
// tienen carpetas por cuenta y se usan aquí; ver listed) con su estado y su
// número de sesiones. Las comprobaciones de cada cuenta van en paralelo.
func (a *AccountOverview) Overview(ctx context.Context, tool domain.ToolID) ([]OverviewRow, error) {
	ts, err := a.overviewTools(ctx, tool)
	if err != nil {
		return nil, err
	}
	var accs []domain.Account
	var owners []Tool
	for _, t := range ts {
		list, err := a.accounts.ListAccounts(ctx, t.ID())
		if err != nil {
			return nil, err
		}
		for _, acc := range list {
			accs, owners = append(accs, acc), append(owners, t)
		}
	}
	rows := make([]OverviewRow, len(accs))
	var wg sync.WaitGroup
	for i, acc := range accs {
		wg.Add(1)
		go func(row *OverviewRow, t Tool, acc domain.Account) {
			defer wg.Done()
			*row = a.overview(ctx, t, acc)
		}(&rows[i], owners[i], acc)
	}
	wg.Wait()
	// El registro se escribe después, de una en una (no en paralelo).
	mem := a.emails()
	for _, r := range rows {
		if r.Status != nil && r.StatusErr == nil {
			mem.remember(ctx, r.Account, *r.Status)
		}
	}
	return rows, nil
}

func (a *AccountOverview) emails() emailMemory { return emailMemory{tools: a.tools, rec: a.repo} }

// overviewTools elige las herramientas que se listan.
func (a *AccountOverview) overviewTools(ctx context.Context, tool domain.ToolID) ([]Tool, error) {
	if tool != "" {
		t, err := lookupTool(a.tools, tool)
		if err != nil {
			return nil, err
		}
		return []Tool{t}, nil
	}
	reg, err := a.repo.List(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	var out []Tool
	for _, t := range a.tools.All() {
		if a.listed(ctx, t, reg) {
			out = append(out, t)
		}
	}
	return out, nil
}

// listed indica si t sale en `account list` sin -t: solo herramientas con
// carpetas por cuenta que son la de por defecto, tienen cuentas registradas
// o ya tienen su carpeta principal (se han usado aquí). No ejecuta nada.
func (a *AccountOverview) listed(ctx context.Context, t Tool, reg []domain.Account) bool {
	if !Capabilities(t).Accounts {
		return false
	}
	if t.ID() == domain.DefaultTool || hasAccounts(reg, t.ID()) {
		return true
	}
	main, err := t.Layout().MainHome()
	if err != nil {
		return false
	}
	ok, err := a.homes.Exists(ctx, main)
	return err == nil && ok
}

func (a *AccountOverview) overview(ctx context.Context, t Tool, acc domain.Account) OverviewRow {
	row := OverviewRow{Account: acc, HomeExists: true, Sessions: -1}
	if acc.Home != "" {
		ok, err := a.homes.Exists(ctx, acc.Home)
		row.HomeExists = err == nil && ok
	}
	if !row.HomeExists && !acc.IsMain() {
		return row
	}
	if prov, ok := As[AuthStatusProvider](t); ok {
		st, err := prov.Status(ctx, acc)
		if err != nil {
			row.StatusErr = fmt.Errorf("estado de %s: %w", acc.Name, err)
		} else {
			a.emails().complete(acc, &st)
		}
		row.Status = &st
	}
	if cat, ok := As[SessionCatalog](t); ok {
		if list, _, err := cat.ListSessions(ctx, acc, SessionQuery{All: true}); err == nil {
			row.Sessions = len(list)
		}
	}
	return row
}

package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// RemoveAccountRequest pide quitar una cuenta.
type RemoveAccountRequest struct {
	Tool   domain.ToolID
	Name   string
	Logout bool // cerrar la sesión de la herramienta antes de quitarla
}

// RemoveAccountResult es el resultado de Remove.
type RemoveAccountResult struct {
	Preview      *AccountPreview
	LoggedOut    bool
	BackupDir    string // adonde se movió la carpeta; "" si no existía
	TokenDeleted bool
	Unregistered bool
	ShellFiles   []string
	Warnings     []domain.Warning // problemas no fatales (logout fallido)
}

// Remove mueve la carpeta de la cuenta a un respaldo (no la borra), borra su
// token, la quita del registro y regenera las funciones de shell.
// Tras mostrar el plan a c y confirmarlo, no se interrumpe aunque se
// cancele ctx (context.WithoutCancel).
func (a *Accounts) Remove(ctx context.Context, req RemoveAccountRequest, c Confirmer) (*RemoveAccountResult, error) {
	pv, err := a.planRemove(ctx, req)
	if err != nil {
		return nil, err
	}
	ask := domain.Confirmation{ID: domain.ConfirmRemoveAcct, Text: "¿Continuar?", Danger: true}
	if err := reviewAndConfirm(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("quitar la cuenta: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	res := &RemoveAccountResult{Preview: pv}
	a.logout(ctx, pv, res)
	if err := a.removeData(ctx, pv, res); err != nil {
		return res, err
	}
	paths, rep, err := regenerate(ctx, a.d.Repo, a.d.Shell, a.d.act())
	res.ShellFiles = paths
	if rep != nil {
		res.Warnings = append(res.Warnings, rep.Warnings...)
	}
	if err != nil {
		return res, fmt.Errorf("cuenta quitada, pero: %w", err)
	}
	return res, nil
}

func (a *Accounts) planRemove(ctx context.Context, req RemoveAccountRequest) (*AccountPreview, error) {
	if err := checkNewName(req.Name); err != nil {
		return nil, err
	}
	t, layout, err := multiLayout(a.d.Tools, req.Tool)
	if err != nil {
		return nil, err
	}
	pv, err := a.removeState(ctx, layout, req)
	if err != nil {
		return nil, err
	}
	if !pv.Registered && !pv.HomeExists && !pv.HasToken {
		return nil, fmt.Errorf("no hay ninguna cuenta %s de %s (mira copysse account list)", req.Name, req.Tool)
	}
	pv.Warnings = append(pv.Warnings, runningWarnings(ctx, t, pv)...)
	pv.Warnings = append(pv.Warnings, logoutWarnings(t, req, pv)...)
	return pv, nil
}

// logoutWarnings decide, antes de confirmar, si --logout se puede cumplir:
// solo se promete cerrar la sesión si la herramienta sabe hacerlo
// (AuthLogout) y la carpeta existe.
func logoutWarnings(t Tool, req RemoveAccountRequest, pv *AccountPreview) []domain.Warning {
	if !req.Logout {
		return nil
	}
	if _, ok := As[AuthLogout](t); !ok {
		pv.Logout = false
		return []domain.Warning{{Code: domain.WarnGeneric, Text: fmt.Sprintf(
			"--logout: %s no permite cerrar la sesión desde copysse; la sesión queda abierta en el servidor "+
				"(ciérrala desde la propia herramienta antes de quitar la cuenta)", t.ID())}}
	}
	if !pv.HomeExists {
		return []domain.Warning{{Code: domain.WarnGeneric,
			Text: "--logout: la carpeta no existe, no hay sesión que cerrar"}}
	}
	return nil
}

// removeState averigua qué existe de la cuenta: registro, carpeta y token.
func (a *Accounts) removeState(ctx context.Context, layout AccountLayout, req RemoveAccountRequest) (*AccountPreview, error) {
	acc, registered, err := a.d.Repo.Get(ctx, req.Tool, req.Name)
	if err != nil {
		return nil, fmt.Errorf("leer el registro de cuentas: %w", err)
	}
	if !registered {
		home, err := layout.Home(req.Name)
		if err != nil {
			return nil, fmt.Errorf("carpeta de la cuenta %s: %w", req.Name, err)
		}
		acc = domain.Account{Tool: req.Tool, Name: req.Name, Home: home}
	}
	exists, err := a.d.Homes.Exists(ctx, acc.Home)
	if err != nil {
		return nil, fmt.Errorf("comprobar %s: %w", acc.Home, err)
	}
	tok, err := a.d.Tokens.HasToken(ctx, req.Tool, req.Name)
	if err != nil {
		return nil, fmt.Errorf("comprobar el token de %s: %w", req.Name, err)
	}
	return &AccountPreview{Action: AccountRemove, Account: acc, Registered: registered,
		HomeExists: exists, HasToken: tok, Logout: req.Logout && exists}, nil
}

// runningWarnings avisa de sesiones abiertas con la cuenta (si hay catálogo).
func runningWarnings(ctx context.Context, t Tool, pv *AccountPreview) []domain.Warning {
	if !pv.HomeExists {
		return nil
	}
	n := runningCount(ctx, t, pv.Account)
	if n == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnSessionRunning,
		Text: text.Pluralf(n, "hay %d sesión abierta con esta cuenta; ciérrala antes",
			"hay %d sesiones abiertas con esta cuenta; ciérralas antes")}}
}

// runningCount cuenta las sesiones abiertas de la cuenta (0 si la
// herramienta no tiene catálogo o no se pudo leer).
func runningCount(ctx context.Context, t Tool, acc domain.Account) int {
	cat, ok := As[SessionCatalog](t)
	if !ok {
		return 0
	}
	list, _, err := cat.ListSessions(ctx, acc, SessionQuery{All: true})
	if err != nil {
		return 0
	}
	n := 0
	for _, s := range list {
		if s.Running {
			n++
		}
	}
	return n
}

// logout cierra la sesión si se pidió; un fallo queda como aviso.
func (a *Accounts) logout(ctx context.Context, pv *AccountPreview, res *RemoveAccountResult) {
	if !pv.Logout {
		return
	}
	t, err := lookupTool(a.d.Tools, pv.Account.Tool)
	if err != nil {
		return
	}
	lo, ok := As[AuthLogout](t)
	if !ok {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: fmt.Sprintf("%s no permite cerrar la sesión desde copysse", pv.Account.Tool)})
		return
	}
	if err := lo.Logout(ctx, pv.Account); err != nil {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: fmt.Sprintf("no se pudo cerrar la sesión: %v", err)})
		return
	}
	res.LoggedOut = true
}

func (a *Accounts) removeData(ctx context.Context, pv *AccountPreview, res *RemoveAccountResult) error {
	acc := pv.Account
	if pv.HomeExists {
		dst, err := a.d.Homes.Archive(ctx, acc.Home)
		if err != nil {
			return fmt.Errorf("mover %s al respaldo: %w", acc.Home, err)
		}
		res.BackupDir = dst
	}
	if pv.HasToken {
		if err := a.d.Tokens.DeleteToken(ctx, acc.Tool, acc.Name); err != nil {
			return fmt.Errorf("borrar el token de %s: %w", acc.Name, err)
		}
		res.TokenDeleted = true
	}
	if pv.Registered {
		if err := a.d.Repo.Delete(ctx, acc.Tool, acc.Name); err != nil {
			return fmt.Errorf("quitar %s del registro: %w", acc.Name, err)
		}
		res.Unregistered = true
	}
	return nil
}

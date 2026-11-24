package app

import (
	"context"
	"fmt"
	"strconv"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// MaxAddMany es el máximo de cuentas que crea AddMany de una vez.
const MaxAddMany = 20

// AddManyPreview son las cuentas que va a crear AddMany.
type AddManyPreview struct {
	Accounts []*AccountPreview
}

func (*AddManyPreview) isPreview() {}

// AddManyItem es el resultado de una de las cuentas de AddMany (Result
// lleva al menos Preview; Err, si esa falló).
type AddManyItem struct {
	Result *AddAccountResult
	Err    error
}

// AddManyResult es el resultado de AddMany.
type AddManyResult struct {
	Preview    *AddManyPreview
	Items      []AddManyItem
	ShellFiles []string
	Launchers  *LauncherReport
}

// Failed cuenta las cuentas que no se pudieron crear.
func (r *AddManyResult) Failed() int {
	n := 0
	for _, it := range r.Items {
		if it.Err != nil {
			n++
		}
	}
	return n
}

// AddMany crea las n cuentas siguientes de la numeración de tool (claude2,
// claude3…), cada una con la configuración que la herramienta copia por
// defecto de la principal (o sin ella, si no se puede copiar), tras mostrar
// el plan de todas a c y confirmarlo una sola vez. Una vez confirmado no se
// interrumpe: crea cada una (si una falla, sigue con las demás) y regenera
// las funciones y los lanzadores al final. El inicio de sesión de cada una
// se hace después (Login o importando).
func (a *Accounts) AddMany(ctx context.Context, tool domain.ToolID, n int, c Confirmer) (*AddManyResult, error) {
	pv, err := a.PlanAddMany(ctx, tool, n)
	if err != nil {
		return nil, err
	}
	ask := domain.Confirmation{ID: domain.ConfirmCreate, Text: fmt.Sprintf("¿Crear %s?", countAccounts(n))}
	if err := reviewAndConfirm(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("crear las cuentas: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	res := &AddManyResult{Preview: pv}
	for _, p := range pv.Accounts {
		r, err := a.create(ctx, p)
		if r == nil {
			r = &AddAccountResult{Preview: p}
		}
		res.Items = append(res.Items, AddManyItem{Result: r, Err: err})
	}
	paths, rep, err := regenerate(ctx, a.d.Repo, a.d.Shell, a.d.act())
	res.ShellFiles, res.Launchers = paths, rep
	for _, it := range res.Items {
		if it.Err == nil {
			it.Result.ShellFiles, it.Result.Launchers = paths, rep
			it.Result.Access = a.d.act().access(rep, it.Result.Preview.Account.Command)
		}
	}
	if err != nil {
		return res, fmt.Errorf("cuentas creadas, pero: %w", err)
	}
	return res, nil
}

func countAccounts(n int) string {
	if n == 1 {
		return "la cuenta"
	}
	return "las " + strconv.Itoa(n) + " cuentas"
}

// PlanAddMany describe las n cuentas siguientes de la numeración, sin crear
// nada.
func (a *Accounts) PlanAddMany(ctx context.Context, tool domain.ToolID, n int) (*AddManyPreview, error) {
	if n < 1 || n > MaxAddMany {
		return nil, fmt.Errorf("indica cuántas cuentas crear: de 1 a %d", MaxAddMany)
	}
	names, err := a.nextAccounts(ctx, tool, n)
	if err != nil {
		return nil, err
	}
	pv := &AddManyPreview{}
	for _, name := range names {
		p, err := a.planNumbered(ctx, tool, name)
		if err != nil {
			return nil, err
		}
		pv.Accounts = append(pv.Accounts, p)
	}
	return pv, nil
}

// planNumbered planifica la cuenta numerada name con la configuración por
// defecto de la principal o, si no se puede copiar, sin ella (con aviso).
func (a *Accounts) planNumbered(ctx context.Context, tool domain.ToolID, name string) (*AccountPreview, error) {
	req := AddAccountRequest{Tool: tool, Name: name, Command: string(tool) + name, From: domain.DefaultAccount,
		CopyDefaults: true}
	pv, err := a.PlanAdd(ctx, req)
	if err == nil {
		return pv, nil
	}
	req.CopyDefaults = false
	pv, err2 := a.PlanAdd(ctx, req)
	if err2 != nil {
		return nil, err2
	}
	pv.Warnings = append(pv.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: fmt.Sprintf(
		"no se puede copiar la configuración de la cuenta principal (%v): la cuenta %s se crea sin ella", err, name)})
	return pv, nil
}

// nextAccounts son los n primeros números libres de la numeración
// (NextAccount, sin repetir).
func (a *Accounts) nextAccounts(ctx context.Context, tool domain.ToolID, n int) ([]string, error) {
	_, layout, err := multiLayout(a.d.Tools, tool)
	if err != nil {
		return nil, err
	}
	var out []string
	for i := 2; i <= maxNumbered && len(out) < n; i++ {
		name := strconv.Itoa(i)
		free, err := a.numberFree(ctx, layout, tool, name, string(tool)+name)
		if err != nil {
			return nil, err
		}
		if free {
			out = append(out, name)
		}
	}
	if len(out) < n {
		return nil, fmt.Errorf(text.Plural(len(out), "solo queda %d número libre para cuentas de %s (hasta el %d)",
			"solo quedan %d números libres para cuentas de %s (hasta el %d)"), len(out), tool, maxNumbered)
	}
	return out, nil
}

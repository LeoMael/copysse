package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/domain"
)

// installDecision es lo que se decidió antes de instalar una carga: la
// opción elegida ("" si no hubo elección) y, para "new", la cuenta que hay
// que crear.
type installDecision struct {
	choice string
	add    *AddAccountRequest
}

// decide muestra la carga a c y decide: si la cuenta de destino ya tiene
// sesión y se puede crear otra, una elección (reemplazar cualquiera de las
// cuentas de la herramienta, agregar una nueva o cancelar); si no, el
// sí/no de siempre. explicit dice si el usuario nombró la cuenta de destino
// (cambia la recomendada). Sin c (Receive) no se pregunta nada: si hay
// elección, se toma la recomendada.
func (a *Auth) decide(ctx context.Context, t Tool, prov AuthProvider, pv *AuthPreview, explicit bool, c Confirmer) (installDecision, error) {
	pv.Warnings = append(pv.Warnings, a.targetNotes(ctx, pv.Account, pv.Payload.Mode)...)
	d, err := a.decideTarget(ctx, t, prov, pv, explicit, c)
	if err != nil || d.add != nil {
		return d, err
	}
	if ch := a.storedTokenChoice(ctx, pv.Account, pv.Payload.Mode); ch != nil {
		id, err := choose(ctx, c, *ch)
		if err != nil {
			return d, err
		}
		pv.ForgetToken = id == domain.OptionForget
	}
	return d, nil
}

// decideTarget es la parte de decide que elige la cuenta de destino.
func (a *Auth) decideTarget(ctx context.Context, t Tool, prov AuthProvider, pv *AuthPreview, explicit bool, c Confirmer) (installDecision, error) {
	pv.Existing = a.existingLogin(ctx, t, prov, pv.Account)
	if c != nil {
		if err := review(ctx, c, pv); err != nil {
			return installDecision{}, err
		}
	}
	tc := a.targetChoice(ctx, prov, pv, explicit)
	if tc == nil {
		if c == nil {
			return installDecision{}, nil
		}
		q := domain.Confirmation{ID: domain.ConfirmInstallAuth, Text: "¿Instalar?", Danger: pv.Payload.Mode == domain.AuthCreds}
		return installDecision{}, confirmAll(ctx, c, q)
	}
	id, err := choose(ctx, c, tc.choice)
	if err != nil {
		return installDecision{}, err
	}
	if id == domain.OptionNew {
		pv.NewAccount, pv.Account = tc.next.pv, tc.next.pv.Account
		return installDecision{choice: id, add: &tc.next.req}, nil
	}
	if name, ok := domain.ReplacedAccount(id); ok {
		for _, rt := range tc.targets {
			if rt.acc.Name == name {
				pv.Account = rt.acc
				return installDecision{choice: id}, nil
			}
		}
	}
	return installDecision{}, fmt.Errorf("%w (%s)", ErrCanceled, tc.choice.ID)
}

// existingLogin dice si la cuenta ya tiene un inicio de sesión: la
// herramienta dice que hay sesión, copysse guarda un token para ella o
// existen sus archivos de credenciales. nil = no tiene (o no se sabe).
func (a *Auth) existingLogin(ctx context.Context, t Tool, prov AuthProvider, acc domain.Account) *ExistingLogin {
	st, err := a.status(ctx, prov, acc)
	if err == nil && st.Verified && st.LoggedIn {
		return &ExistingLogin{Email: st.Email}
	}
	if has, err := a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name); (err == nil && has) || st.HasToken {
		return &ExistingLogin{}
	}
	if a.credFilesExist(ctx, t, acc) {
		return &ExistingLogin{}
	}
	return nil
}

// credFilesExist dice si existe alguno de los archivos de credenciales de
// la cuenta (SecretFiler), si se sabe comprobarlo.
func (a *Auth) credFilesExist(ctx context.Context, t Tool, acc domain.Account) bool {
	sf, ok := As[SecretFiler](t)
	if !ok || a.d.Exists == nil || acc.Home == "" {
		return false
	}
	for _, f := range sf.SecretFiles(acc) {
		if ok, err := a.d.Exists.Exists(ctx, f); err == nil && ok {
			return true
		}
	}
	return false
}

// newAccountPlan es la cuenta nueva que se ofrece: su petición (la que se
// pasará a Add) y su plan.
type newAccountPlan struct {
	req AddAccountRequest
	pv  *AccountPreview
}

// replaceTarget es una cuenta de la herramienta cuyo inicio de sesión se
// puede reemplazar, con su email si se sabe.
type replaceTarget struct {
	acc   domain.Account
	email string
}

// targetChoiceInfo es la elección y lo que hace falta para aplicarla.
type targetChoiceInfo struct {
	choice  domain.Choice
	next    *newAccountPlan
	targets []replaceTarget
}

// targetChoice es la elección entre reemplazar alguna de las cuentas de la
// herramienta, agregar una nueva o cancelar, cuando la cuenta de destino ya
// tiene sesión y se puede crear otra (hay Creator y la herramienta admite
// cuentas); nil si no hay nada que elegir.
func (a *Auth) targetChoice(ctx context.Context, prov AuthProvider, pv *AuthPreview, explicit bool) *targetChoiceInfo {
	if pv.Existing == nil || a.d.Creator == nil {
		return nil
	}
	next := a.planNewAccount(ctx, pv.Account.Tool)
	if next == nil {
		return nil
	}
	targets := a.replaceTargets(ctx, prov, pv.Account, pv.Existing.Email)
	named := ""
	if explicit {
		named = pv.Account.Name
	}
	ch := authTargetChoice(pv.Account, pv.Existing.Email, targets, pv.Payload.Email, next.pv.Account,
		next.pv.Provision != nil, named)
	return &targetChoiceInfo{choice: ch, next: next, targets: targets}
}

// planNewAccount planifica la cuenta nueva: copia la configuración por
// defecto de la principal y, si no se puede (p. ej. la principal no tiene
// carpeta), ninguna. nil si no se puede crear.
func (a *Auth) planNewAccount(ctx context.Context, tool domain.ToolID) *newAccountPlan {
	for _, req := range []AddAccountRequest{{Tool: tool, CopyDefaults: true}, {Tool: tool}} {
		newPV, err := a.d.Creator.PlanAdd(ctx, req)
		if err != nil || newPV == nil {
			continue
		}
		req.Name, req.Command = newPV.Account.Name, newPV.Account.Command
		return &newAccountPlan{req: req, pv: newPV}
	}
	return nil
}

// replaceTargets son las cuentas de la herramienta (la principal primero,
// luego en el orden del registro; la de destino, siempre), con el email de
// cada una si la herramienta lo dice. current es el de la cuenta de destino.
func (a *Auth) replaceTargets(ctx context.Context, prov AuthProvider, target domain.Account, current string) []replaceTarget {
	accs, err := a.d.Accounts.ListAccounts(ctx, target.Tool)
	if err != nil {
		accs = nil
	}
	if !slices.ContainsFunc(accs, func(x domain.Account) bool { return x.Name == target.Name }) {
		accs = append(accs, target)
	}
	slices.SortStableFunc(accs, func(x, y domain.Account) int { return boolOrder(y.IsMain(), x.IsMain()) })
	out := make([]replaceTarget, 0, len(accs))
	for _, acc := range accs {
		rt := replaceTarget{acc: target, email: current}
		if acc.Name != target.Name {
			rt.acc = acc
			rt.email = ""
			if st, err := a.status(ctx, prov, acc); err == nil && st.Verified && st.LoggedIn {
				rt.email = st.Email
			}
		}
		out = append(out, rt)
	}
	return out
}

// capitalize pone en mayúscula la primera letra ("la cuenta…" → "La cuenta…").
func capitalize(s string) string {
	if strings.HasPrefix(s, "la ") {
		return "L" + s[1:]
	}
	return "La cuenta " + s
}

// boolOrder ordena false antes que true.
func boolOrder(x, y bool) int {
	switch {
	case x == y:
		return 0
	case x:
		return 1
	}
	return -1
}

// recommendedTarget es la opción recomendada: la cuenta que el usuario
// nombró (named, como en auth receive); si no, una cuya email conocida
// coincide con la de la carga; si no, agregar la cuenta nueva.
func recommendedTarget(targets []replaceTarget, incoming, named string) string {
	if named != "" {
		return domain.ReplaceOption(named)
	}
	for _, rt := range targets {
		if incoming != "" && rt.email != "" && strings.EqualFold(rt.email, incoming) {
			return domain.ReplaceOption(rt.acc.Name)
		}
	}
	return domain.OptionNew
}

// activeLauncher es el comando de la cuenta activa si no es la principal
// ("" si la herramienta a secas abre la principal).
func activeLauncher(targets []replaceTarget) string {
	for _, rt := range targets {
		if rt.acc.Active && !rt.acc.IsMain() {
			return rt.acc.Launcher()
		}
	}
	return ""
}

// replaceLabel es la opción "reemplazar" de acc. Si otra cuenta está
// activa, la principal no se llama por su comando (que abre la activa).
func replaceLabel(acc domain.Account, active string) (label, detail string) {
	detail = fmt.Sprintf("Instala el inicio de sesión en `%s`; el que tenga ahora queda en un respaldo.", acc.Launcher())
	if acc.IsMain() && active != "" {
		return "Reemplazar la cuenta principal", fmt.Sprintf("Instala el inicio de sesión en la cuenta principal (con "+
			"respaldo). Ojo: `%s` abre ahora `%s`, no la principal.", acc.Tool, active)
	}
	return fmt.Sprintf("Reemplazar `%s`", acc.Launcher()), detail
}

// authTargetChoice arma la pregunta: reemplazar cada cuenta (la principal
// primero), agregar la cuenta nueva next o cancelar.
func authTargetChoice(acc domain.Account, current string, targets []replaceTarget, incoming string, next domain.Account,
	copies bool, named string) domain.Choice {
	rec := recommendedTarget(targets, incoming, named)
	opts := make([]domain.ChoiceOption, 0, len(targets)+2)
	active := activeLauncher(targets)
	for _, rt := range targets {
		id := domain.ReplaceOption(rt.acc.Name)
		label, detail := replaceLabel(rt.acc, active)
		opts = append(opts, domain.ChoiceOption{ID: id, Recommended: id == rec,
			Label: label + inParens(rt.email), Detail: detail})
	}
	with := ""
	if copies {
		with = " con la configuración de la principal"
	}
	opts = append(opts,
		domain.ChoiceOption{ID: domain.OptionNew, Recommended: rec == domain.OptionNew,
			Label: fmt.Sprintf("Agregar como cuenta nueva (`%s`)", next.Launcher()),
			Detail: fmt.Sprintf("Crea la cuenta `%s` (carpeta %s)%s e instala ahí el inicio de sesión. "+
				"Las demás no cambian.", next.Launcher(), next.Home, with)},
		domain.ChoiceOption{ID: domain.OptionCancel, Label: "Cancelar", Detail: "No se instala nada."})
	name, _ := replaceLabel(acc, active)
	name = strings.TrimPrefix(name, "Reemplazar ")
	return domain.Choice{ID: domain.ChoiceAuthTarget, Options: opts,
		Text: fmt.Sprintf("%s%s ya tiene un inicio de sesión. ¿Dónde instalo el que traes?", capitalize(name), inParens(current))}
}

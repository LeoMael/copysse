package app

import (
	"context"
	"fmt"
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
// sesión y se puede crear otra, una elección (nueva, reemplazar, cancelar);
// si no, el sí/no de siempre. explicit dice si el usuario nombró la cuenta
// de destino (cambia la recomendada). Sin c (Receive) no se pregunta nada:
// si hay elección, se toma la recomendada.
func (a *Auth) decide(ctx context.Context, t Tool, prov AuthProvider, pv *AuthPreview, explicit bool, c Confirmer) (installDecision, error) {
	pv.Existing = a.existingLogin(ctx, t, prov, pv.Account)
	if c != nil {
		if err := review(ctx, c, pv); err != nil {
			return installDecision{}, err
		}
	}
	ch, next := a.targetChoice(ctx, pv, explicit)
	if ch == nil {
		if c == nil {
			return installDecision{}, nil
		}
		q := domain.Confirmation{ID: domain.ConfirmInstallAuth, Text: "¿Instalar?", Danger: pv.Payload.Mode == domain.AuthCreds}
		return installDecision{}, confirmAll(ctx, c, q)
	}
	id, err := choose(ctx, c, *ch)
	if err != nil {
		return installDecision{}, err
	}
	switch id {
	case domain.OptionNew:
		pv.NewAccount, pv.Account = next.pv, next.pv.Account
		return installDecision{choice: id, add: &next.req}, nil
	case domain.OptionReplace:
		return installDecision{choice: id}, nil
	}
	return installDecision{}, fmt.Errorf("%w (%s)", ErrCanceled, ch.ID)
}

// existingLogin dice si la cuenta ya tiene un inicio de sesión: la
// herramienta dice que hay sesión, copysse guarda un token para ella o
// existen sus archivos de credenciales. nil = no tiene (o no se sabe).
func (a *Auth) existingLogin(ctx context.Context, t Tool, prov AuthProvider, acc domain.Account) *ExistingLogin {
	st, err := prov.Status(ctx, acc)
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

// targetChoice es la elección entre agregar, reemplazar o cancelar cuando
// la cuenta de destino ya tiene sesión y se puede crear otra (hay Creator y
// la herramienta admite cuentas); nil si no hay nada que elegir. Devuelve
// también la cuenta nueva planificada: copia la configuración por defecto
// de la principal y, si no se puede (p. ej. la principal no tiene
// carpeta), ninguna.
func (a *Auth) targetChoice(ctx context.Context, pv *AuthPreview, explicit bool) (*domain.Choice, *newAccountPlan) {
	if pv.Existing == nil || a.d.Creator == nil {
		return nil, nil
	}
	for _, req := range []AddAccountRequest{{Tool: pv.Account.Tool, CopyDefaults: true}, {Tool: pv.Account.Tool}} {
		newPV, err := a.d.Creator.PlanAdd(ctx, req)
		if err != nil || newPV == nil {
			continue
		}
		next := newPV.Account
		req.Name, req.Command = next.Name, next.Command
		ch := authTargetChoice(pv.Account, pv.Existing.Email, pv.Payload.Email, next, newPV.Provision != nil, explicit)
		return &ch, &newAccountPlan{req: req, pv: newPV}
	}
	return nil, nil
}

// authTargetChoice arma la pregunta. Reemplazar es lo recomendado si el
// usuario nombró la cuenta de destino (explicit, como en auth receive) o si
// se sabe que ambos emails son el mismo; si no, agregar la cuenta nueva.
func authTargetChoice(acc domain.Account, current, incoming string, next domain.Account, copies, explicit bool) domain.Choice {
	replace := explicit || current != "" && incoming != "" && strings.EqualFold(current, incoming)
	who := ""
	if current != "" {
		who = " (" + current + ")"
	}
	with := ""
	if copies {
		with = " con la configuración de la principal"
	}
	return domain.Choice{ID: domain.ChoiceAuthTarget,
		Text: fmt.Sprintf("La cuenta `%s`%s ya tiene un inicio de sesión. ¿Qué hago con el que traes?", acc.Launcher(), who),
		Options: []domain.ChoiceOption{
			{ID: domain.OptionNew, Label: "Agregar como cuenta nueva", Recommended: !replace,
				Detail: fmt.Sprintf("Crea la cuenta `%s` (carpeta %s)%s e instala ahí el inicio de sesión. "+
					"La de `%s` no cambia.", next.Launcher(), next.Home, with, acc.Launcher())},
			{ID: domain.OptionReplace, Label: fmt.Sprintf("Reemplazar la de `%s`", acc.Launcher()), Recommended: replace,
				Detail: "Sustituye el inicio de sesión actual" + who + "; el anterior queda en un respaldo."},
			{ID: domain.OptionCancel, Label: "Cancelar", Detail: "No se instala nada."},
		}}
}

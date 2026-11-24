package app

import (
	"context"

	"copysse/internal/domain"
)

// EmailRecorder guarda el último email conocido de una cuenta (lo implementa
// AccountRepo). El email nunca es un secreto.
type EmailRecorder interface {
	SetEmail(ctx context.Context, tool domain.ToolID, name, email string) error
}

// emailMemory recuerda en el registro de cuentas el último email que dio el
// estado de cada cuenta y lo usa cuando el estado no lo dice (p. ej. un
// token de solo inferencia). Los adaptadores nunca escriben el registro: lo
// hace la app con lo que devuelve AuthProvider.Status.
type emailMemory struct {
	tools ToolSource
	rec   EmailRecorder // nil = no recuerda ni completa
}

// status es prov.Status de acc con el email completado y recordado.
func (m emailMemory) status(ctx context.Context, prov AuthStatusProvider, acc domain.Account) (domain.AuthStatus, error) {
	st, err := prov.Status(ctx, acc)
	if err != nil {
		return st, err
	}
	m.complete(acc, &st)
	m.remember(ctx, acc, st)
	return st, nil
}

// complete marca el origen del email y, si la cuenta tiene sesión por el
// token de copysse y el estado no da email, pone el último conocido.
func (m emailMemory) complete(acc domain.Account, st *domain.AuthStatus) {
	switch {
	case st.Email != "" && st.EmailSource == domain.EmailNone:
		st.EmailSource = domain.EmailFromStatus
	case st.Email == "" && m.rec != nil && st.Verified && st.LoggedIn && st.ViaToken && acc.Email != "":
		st.Email, st.EmailSource = acc.Email, domain.EmailFromRemembered
	}
}

// forget borra el email recordado de acc (al instalar otro secreto, que
// puede ser de otra cuenta). Como remember, es best effort.
func (m emailMemory) forget(ctx context.Context, acc domain.Account) {
	if m.rec == nil || acc.Email == "" {
		return
	}
	if t, ok := m.tools.Get(acc.Tool); !ok || !Capabilities(t).Accounts {
		return
	}
	_ = m.rec.SetEmail(context.WithoutCancel(ctx), acc.Tool, mainOrName(acc), "")
}

func mainOrName(acc domain.Account) string {
	if acc.IsMain() {
		return domain.DefaultAccount
	}
	return acc.Name
}

// remember guarda en el registro el email que dio el estado si es nuevo.
// Es una caché para mostrarlo: si no se puede guardar, no pasa nada.
func (m emailMemory) remember(ctx context.Context, acc domain.Account, st domain.AuthStatus) {
	if m.rec == nil || !st.Verified || !st.LoggedIn || st.EmailSource == domain.EmailFromRemembered {
		return
	}
	email := domain.PlausibleEmail(st.Email)
	if email == "" || email == acc.Email {
		return
	}
	if t, ok := m.tools.Get(acc.Tool); !ok || !Capabilities(t).Accounts {
		return
	}
	_ = m.rec.SetEmail(context.WithoutCancel(ctx), acc.Tool, mainOrName(acc), email)
}

package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// authFor decide qué cuenta viaja (§5.3). Solo la llave de acceso: dura,
// no rota y se puede revocar sin tocar la cuenta; «Copiar mi sesión»
// dejaría la sesión entera en claro en el servidor y a uno de los dos
// equipos fuera en la próxima renovación, así que en un traspaso no se
// ofrece. auto: si la cuenta de allí ya tiene sesión, nada; si aquí hay
// una llave guardada, la llave; si no, nada, con un aviso para iniciar
// sesión allí.
func (h *Handoff) authFor(ctx context.Context, mode string, pl *handoffPlan, r *HandoffFacts) (string, []domain.Warning, error) {
	switch mode {
	case "creds":
		return "", nil, usageHint("en un traspaso solo viaja la llave de acceso: «Copiar mi sesión» dejaría tu sesión "+
			"entera en el servidor y a uno de los dos equipos fuera al renovarla", " (usa --auth token)")
	case domain.HandoffAuthNone, domain.HandoffAuthLogin:
		return mode, loginWarning(pl, r), nil
	case domain.HandoffAuthToken:
		if err := h.canSendToken(ctx, pl); err != nil {
			return "", nil, err
		}
		return domain.HandoffAuthToken, nil, nil
	case "", "auto":
		if r != nil && r.LoggedIn {
			return domain.HandoffAuthNone, nil, nil
		}
		if h.canSendToken(ctx, pl) == nil {
			return domain.HandoffAuthToken, nil, nil
		}
		return domain.HandoffAuthNone, loginWarning(pl, r), nil
	}
	return "", nil, usageError("--auth es auto, none, login o token, no %q", mode)
}

// canSendToken: la herramienta usa una llave por variable de entorno y la
// cuenta de aquí tiene una guardada.
func (h *Handoff) canSendToken(ctx context.Context, pl *handoffPlan) error {
	name, _ := Describe(pl.lc.tool)
	if _, ok := As[TokenEnvVarer](pl.lc.tool); !ok {
		return usageHint(name+" no tiene llave de acceso", ": inicia sesión en el servidor (--auth none)", StepHandoffLogin)
	}
	has, err := h.d.Hub.d.Auth.d.Tokens.HasToken(ctx, pl.lc.tool.ID(), pl.lc.acc.Name)
	if err != nil {
		return err
	}
	if !has {
		return usageHint("la cuenta "+pl.lc.acc.Name+" no tiene llave de acceso guardada", fmt.Sprintf(": créala con "+
			"«copysse auth token setup%s» o inicia sesión en el servidor (--auth none)", accountFlag(pl.lc.acc)),
			StepNewToken, StepHandoffLogin)
	}
	return nil
}

func accountFlag(acc domain.Account) string {
	if acc.IsMain() {
		return ""
	}
	return " --account " + acc.Name
}

// loginWarning: la cuenta del servidor no tiene sesión y no viaja llave.
func loginWarning(pl *handoffPlan, r *HandoffFacts) []domain.Warning {
	if r != nil && r.LoggedIn {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnHandoffLogin, Text: fmt.Sprintf("la cuenta %s del servidor no tiene sesión y "+
		"no viaja ninguna llave: engánchate a la sesión del agente e inicia sesión allí", pl.account)}}
}

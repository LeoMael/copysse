package app

import (
	"fmt"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// pickDelivery elige la entrega pendiente pedida o la más reciente. Una sin
// frase nunca se elige sola: se pide por su id y diciendo que se acepta así.
func pickDelivery(idx *domain.HubIndex, req AccountPullRequest, now time.Time) (*domain.HubDelivery, error) {
	list, expired := pendingDeliveries(idx, req, now)
	if len(list) == 0 {
		return nil, noDelivery(expired)
	}
	if req.Delivery == "" {
		if err := unnamedDelivery(list, req.NoPassphrase); err != nil {
			return nil, err
		}
	}
	pick := list[0]
	for _, d := range list {
		if d.CreatedAt.After(pick.CreatedAt) {
			pick = d
		}
	}
	return pick, deliveryAgrees(pick, req.NoPassphrase)
}

// pendingDeliveries son las pendientes que pide req; expired, si alguna caducó.
func pendingDeliveries(idx *domain.HubIndex, req AccountPullRequest, now time.Time) (list []*domain.HubDelivery, expired bool) {
	for _, d := range idx.Accounts {
		if (req.Delivery != "" && d.ID != req.Delivery) || (req.Local.Tool != "" && d.Tool != req.Local.Tool) {
			continue
		}
		switch d.State(now) {
		case domain.DeliveryPending:
			list = append(list, d)
		case domain.DeliveryExpired:
			expired = true
		}
	}
	return list, expired
}

func noDelivery(expired bool) error {
	if expired {
		base := fmt.Sprintf("%v: caducó (y el servidor ya la borró); sube otra", ErrDeliveryGone)
		return WithSteps(fmt.Errorf("%w: caducó (y el servidor ya la borró); sube otra con «copysse push --account»",
			ErrDeliveryGone), base)
	}
	return fmt.Errorf("%w: no hay entregas de cuenta pendientes en el servidor", ErrDeliveryGone)
}

// unnamedDelivery: sin id no se elige nada si entre lo pendiente hay alguna
// sin frase, o si se pidió una sin frase.
func unnamedDelivery(list []*domain.HubDelivery, noPass bool) error {
	var ids []string
	none := false
	for _, d := range list {
		none = none || d.NoPassphrase()
		ids = append(ids, shownDelivery(d))
	}
	if !none && !noPass {
		return nil
	}
	return usageHint("di cuál se instala: una entrega sin frase nunca se elige sola. Pendientes: "+strings.Join(ids, ", "),
		" (copysse pull --account --delivery ID; míralas con «copysse server account ls»)")
}

// deliveryAgrees: que vaya o no sin frase tiene que ser lo que se pidió.
func deliveryAgrees(d *domain.HubDelivery, noPass bool) error {
	id := shownDelivery(d)
	switch {
	case d.NoPassphrase() && !noPass:
		return usageHint(fmt.Sprintf("la entrega %s va sin frase y no se pidió así: no se puede comprobar quién la dejó", id),
			" (si sabes que es tuya: copysse pull --account --no-delivery-passphrase --delivery "+id+")")
	case !d.NoPassphrase() && noPass:
		return usageHint(fmt.Sprintf("la entrega %s lleva frase y se pidió una sin frase", id), ": quita --no-delivery-passphrase")
	}
	return nil
}

// shownDelivery es el id de d para enseñarlo (viene del registro).
func shownDelivery(d *domain.HubDelivery) string { return text.Trunc(text.Sanitize(d.ID), 40) }

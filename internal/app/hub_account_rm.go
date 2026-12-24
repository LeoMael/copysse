package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// AuthHubRemove es borrar una entrega del servidor.
const AuthHubRemove AuthAction = "server_account_rm"

// AccountRemoveRequest es `server account rm`.
type AccountRemoveRequest struct {
	Server    string
	Workspace string // "" = el último usado o, si no está ahí, donde esté
	ID        string
	DryRun    bool
}

// AccountRemoveResult es el resultado de RemoveDelivery.
type AccountRemoveResult struct {
	Server   string
	Rev      int
	Delivery DeliveryLine
	DryRun   bool
	Preview  *HubAccountPreview
}

// RemoveDelivery borra del espacio personal una entrega de cuenta: su objeto
// cifrado y su línea del registro. La cuenta de este equipo, y la de quien ya
// la instaló, siguen igual. Se confirma en el índice con la misma comprobación
// que las subidas.
func (h *Hub) RemoveDelivery(ctx context.Context, req AccountRemoveRequest, c Confirmer) (*AccountRemoveResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	v, err := h.openWith(ctx, HubTarget{Server: req.Server, Workspace: req.Workspace}, func(idx *domain.HubIndex) bool {
		return findDelivery(idx, req.ID) != nil
	})
	if err != nil {
		return nil, notJoined(domain.Server{Name: req.Server}, err)
	}
	d := findDelivery(v.index, req.ID)
	if d == nil {
		return nil, usageHint(fmt.Sprintf("no hay ninguna entrega de cuenta %s en %s", text.Sanitize(req.ID), v.srv.Name),
			" (míralas con «copysse server account ls»)")
	}
	line := DeliveryLine{Delivery: *d, State: d.State(h.now()), Space: v.space}
	pv := &HubAccountPreview{Action: AuthHubRemove, Server: v.srv, Space: v.space, Delivery: d}
	res := &AccountRemoveResult{Server: v.srv.Name, Rev: v.head.Rev, Delivery: line, DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, deliveryRemoveAsk(v, line)); err != nil {
		return nil, err
	}
	res.Rev, err = h.dropDelivery(ctx, v, *d)
	return res, err
}

func deliveryRemoveAsk(v *view, l DeliveryLine) domain.Confirmation {
	what := "Nadie podrá instalarla ya."
	if l.State != domain.DeliveryPending {
		what = "Ya no se podía instalar: solo se quita del registro."
	}
	return domain.Confirmation{ID: domain.ConfirmServerAccountRm, Text: fmt.Sprintf("¿Borrar de %s la entrega %s (%s, cuenta %s)? "+
		"%s La cuenta de cada equipo no se toca.", v.srv.Name, l.Delivery.ID, l.Delivery.Tool,
		text.Trunc(text.Sanitize(l.Delivery.Account), 60), what)}
}

func findDelivery(idx *domain.HubIndex, id string) *domain.HubDelivery {
	for _, d := range idx.Accounts {
		if d.ID == id && id != "" {
			return d
		}
	}
	return nil
}

// deliveryObjects son los archivos de una entrega, en el orden en que se
// borran: otro equipo puede devolver a su sitio a la vez la que apartó (pasa de
// X.taken a X), así que primero X.taken, y otra vez al final por si la apartó
// en medio.
func deliveryObjects(d domain.HubDelivery) []string {
	obj := "credenciales/" + d.Object
	return []string{obj + ".taken", obj, obj + ".taken"}
}

// dropDelivery publica el índice sin la entrega y borra su objeto (también el
// que otro equipo esté tomando).
func (h *Hub) dropDelivery(ctx context.Context, v *view, d domain.HubDelivery) (int, error) {
	rev, err := h.retryCommit(ctx, v, func(next *domain.HubIndex) HubCommit {
		var keep []*domain.HubDelivery
		for _, o := range next.Accounts {
			if o.ID != d.ID {
				keep = append(keep, o)
			}
		}
		next.Accounts = keep
		return HubCommit{Drop: deliveryObjects(d)}
	})
	if err == nil || surelyNotCommitted(err) {
		return rev, err
	}
	// Se perdió la respuesta: se vuelve a mirar, como al borrar conversaciones.
	if ctx.Err() != nil || h.reload(ctx, v) != nil || findDelivery(v.index, d.ID) != nil {
		return 0, unknownRemoval(err)
	}
	// Ya no está en el registro, pero la orden pudo morir antes de borrar el
	// objeto: se borra otra vez (si ya no estaba, no pasa nada).
	rev, derr := h.retryCommit(ctx, v, func(*domain.HubIndex) HubCommit { return HubCommit{Drop: deliveryObjects(d)} })
	if derr != nil {
		return 0, unknownRemoval(errors.Join(err, derr))
	}
	return rev, nil
}

// surelyNotCommitted: el fallo dice seguro que el servidor no confirmó nada.
func surelyNotCommitted(err error) bool {
	for _, e := range notCommitted {
		if errors.Is(err, e) {
			return true
		}
	}
	return errors.Is(err, ErrHubStale)
}

package app

import (
	"context"

	"copysse/internal/domain"
)

// EditIndex confirma el índice del espacio cambiado por edit: lo que haría un
// copysse anterior, o un miembro del grupo con otro programa.
func EditIndex(ctx context.Context, h *Hub, tg HubTarget, edit func(*domain.HubIndex)) error {
	v, err := h.open(ctx, tg)
	if err != nil {
		return err
	}
	next, err := cloneIndex(v.index)
	if err != nil {
		return err
	}
	edit(next)
	_, err = h.commit(ctx, v, next, HubCommit{})
	return err
}

// DeliveryObjects es el orden en que se borra una entrega.
var DeliveryObjects = deliveryObjects

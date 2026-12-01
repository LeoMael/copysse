package app

import (
	"context"

	"copysse/internal/domain"
)

// EditExtIndex publica en el espacio de las extensiones el índice que deja
// edit, como lo haría otro equipo con la llave.
func EditExtIndex(ctx context.Context, h *Hub, edit func(*domain.HubIndex)) error {
	v, err := h.openExts(ctx, HubTarget{})
	if err != nil {
		return err
	}
	next, err := cloneIndex(v.index)
	if err != nil {
		return err
	}
	edit(next)
	_, err = h.commit(ctx, v.view, next, HubCommit{})
	return err
}

package app

import (
	"context"
	"errors"
	"time"

	"copysse/internal/domain"
)

// ErrExtTrashDamaged: lo que hay en la papelera no es lo que entró.
var ErrExtTrashDamaged = errors.New("lo que hay en la papelera no está como se guardó (le falta algo o cambió)")

// ExtTrash es la papelera de extensiones de este equipo (infra/extstore:
// <config>/ext-trash). Los métodos que escriben cogen un candado exclusivo
// entre procesos: si otro lo tiene, ErrTrashBusy.
type ExtTrash interface {
	// PutExt mueve las extensiones (Path es de dónde salen), todas o
	// ninguna, y las devuelve con su ID. Ninguna se ve en la papelera hasta
	// que están todas.
	PutExt(ctx context.Context, items []domain.ExtTrashed) ([]domain.ExtTrashed, error)
	// ListExt las lista, la última primero; lo ilegible es un aviso. Nunca
	// borra nada.
	ListExt(ctx context.Context) ([]domain.ExtTrashed, []domain.Warning, error)
	// BrokenExt son las que no se pueden leer: no salen en ListExt ni caducan.
	BrokenExt(ctx context.Context) ([]domain.TrashBroken, error)
	// RestoreExt la devuelve a dst sin pisar nada (fsplan.ErrExists). Si no
	// está como se guardó es ErrExtTrashDamaged, salvo con damaged.
	RestoreExt(ctx context.Context, id, dst string, damaged bool) error
	// DeleteExt las borra para siempre.
	DeleteExt(ctx context.Context, ids []string) error
	// SweepExt borra las que caducaron (domain.ExtTrashed.Expires) y se vieron
	// caducadas hace domain.TrashGrace o más. held son las caducadas que no se
	// borran porque no están como se guardaron.
	SweepExt(ctx context.Context, now time.Time) (deleted, held int, err error)
}

// ExtFavorites guarda las favoritas de este equipo, por tipo y nombre
// (infra/extstore: <config>/ext-favorites.json).
type ExtFavorites interface {
	LoadFavorites(ctx context.Context) ([]domain.ExtRef, error)
	SaveFavorites(ctx context.Context, refs []domain.ExtRef) error
}

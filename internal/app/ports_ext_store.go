package app

import (
	"context"

	"copysse/internal/domain"
)

// ExtTrash es la papelera de extensiones de este equipo (infra/extstore:
// <config>/ext-trash).
type ExtTrash interface {
	// PutExt mueve las extensiones (Path es de dónde salen), todas o
	// ninguna, y las devuelve con su ID.
	PutExt(ctx context.Context, items []domain.ExtTrashed) ([]domain.ExtTrashed, error)
	// ListExt las lista, la última primero; lo ilegible es un aviso.
	ListExt(ctx context.Context) ([]domain.ExtTrashed, []domain.Warning, error)
	// RestoreExt la devuelve a dst sin pisar nada (fsplan.ErrExists).
	RestoreExt(ctx context.Context, id, dst string) error
	// DeleteExt las borra para siempre.
	DeleteExt(ctx context.Context, ids []string) error
}

// ExtFavorites guarda las favoritas de este equipo, por tipo y nombre
// (infra/extstore: <config>/ext-favorites.json).
type ExtFavorites interface {
	LoadFavorites(ctx context.Context) ([]domain.ExtRef, error)
	SaveFavorites(ctx context.Context, refs []domain.ExtRef) error
}

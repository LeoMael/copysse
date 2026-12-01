package app

import (
	"context"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// maxFavorites limita las favoritas guardadas.
const maxFavorites = 1000

// FavoriteList son las favoritas, por su clave, sin repetir y en orden.
func (s *Skills) FavoriteList(ctx context.Context) ([]domain.ExtRef, error) {
	refs, err := s.d.Favorites.LoadFavorites(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer las favoritas: %w", err)
	}
	var out []domain.ExtRef
	seen := map[string]bool{}
	for _, r := range refs {
		if checkFavorite(r) == nil && !seen[r.Key()] {
			seen[r.Key()] = true
			out = append(out, domain.ExtRef{Kind: r.Kind, Name: r.Name})
		}
	}
	slices.SortStableFunc(out, func(a, b domain.ExtRef) int {
		if a.Key() < b.Key() {
			return -1
		}
		return 1
	})
	return out, nil
}

// FavoriteAdd marca refs como favoritas (por tipo y nombre, en cualquier
// cuenta y herramienta) y devuelve las que hay.
func (s *Skills) FavoriteAdd(ctx context.Context, refs []domain.ExtRef) ([]domain.ExtRef, error) {
	for _, r := range refs {
		if err := checkFavorite(r); err != nil {
			return nil, err
		}
	}
	return s.editFavorites(ctx, func(all []domain.ExtRef) ([]domain.ExtRef, error) {
		for _, r := range refs {
			all = append(all, domain.ExtRef{Kind: r.Kind, Name: r.Name})
		}
		if len(all) > maxFavorites {
			return nil, usageError("hay demasiadas favoritas (el máximo es %d)", maxFavorites)
		}
		return all, nil
	})
}

// FavoriteRemove las desmarca; una que no lo era es un error de uso.
func (s *Skills) FavoriteRemove(ctx context.Context, refs []domain.ExtRef) ([]domain.ExtRef, error) {
	return s.editFavorites(ctx, func(all []domain.ExtRef) ([]domain.ExtRef, error) {
		for _, r := range refs {
			i := slices.IndexFunc(all, func(o domain.ExtRef) bool { return o.Key() == r.Key() })
			if i < 0 {
				return nil, usageError("%s no está en las favoritas", text.Sanitize(r.Key()))
			}
			all = slices.Delete(all, i, i+1)
		}
		return all, nil
	})
}

func (s *Skills) editFavorites(ctx context.Context, edit func([]domain.ExtRef) ([]domain.ExtRef, error)) ([]domain.ExtRef, error) {
	all, err := s.FavoriteList(ctx)
	if err != nil {
		return nil, err
	}
	if all, err = edit(all); err != nil {
		return nil, err
	}
	if err := s.d.Favorites.SaveFavorites(ctx, all); err != nil {
		return nil, fmt.Errorf("guardar las favoritas: %w", err)
	}
	return s.FavoriteList(ctx)
}

func (s *Skills) isFavorite(ctx context.Context, key string) (bool, error) {
	all, err := s.FavoriteList(ctx)
	return slices.ContainsFunc(all, func(r domain.ExtRef) bool { return r.Key() == key }), err
}

// checkFavorite: un tipo conocido y un nombre corto y sin caracteres raros.
func checkFavorite(r domain.ExtRef) error {
	if !r.Kind.Valid() || !plainName(r.Name) {
		return usageError("no es una extensión válida: %q", text.Sanitize(string(r.Kind)+":"+r.Name))
	}
	return nil
}

// plainName: el nombre de una extensión, para guardarlo o enseñarlo.
func plainName(name string) bool {
	return name != "" && len(name) <= 512 && text.Sanitize(name) == name
}

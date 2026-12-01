package extstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// Favorites es app.ExtFavorites. Path "" = <config>/ext-favorites.json.
type Favorites struct{ Path string }

var _ app.ExtFavorites = Favorites{}

const favFormat = 1

type favFile struct {
	Format    int      `json:"format"`
	Favorites []favRef `json:"favorites"`
}

type favRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// LoadFavorites devuelve las guardadas (vacío si no hay archivo).
func (f Favorites) LoadFavorites(ctx context.Context) ([]domain.ExtRef, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := configPath(f.Path, "ext-favorites.json")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d favFile
	if err := json.Unmarshal(data, &d); err != nil || d.Format != favFormat {
		return nil, fmt.Errorf("%s está dañado o es de otra versión", p)
	}
	var out []domain.ExtRef
	for _, r := range d.Favorites {
		out = append(out, domain.ExtRef{Kind: domain.ExtKind(r.Kind), Name: r.Name})
	}
	return out, nil
}

// SaveFavorites las guarda (0600, reemplazo atómico).
func (f Favorites) SaveFavorites(ctx context.Context, refs []domain.ExtRef) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p, err := configPath(f.Path, "ext-favorites.json")
	if err != nil {
		return err
	}
	d := favFile{Format: favFormat, Favorites: []favRef{}}
	for _, r := range refs {
		d.Favorites = append(d.Favorites, favRef{Kind: string(r.Kind), Name: r.Name})
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return secret.ReplaceFile(p, append(data, '\n'))
}

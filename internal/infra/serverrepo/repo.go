// Package serverrepo guarda los servidores registrados en servers.json, en
// la carpeta de configuración de copysse (0600; sin secretos: el acceso lo
// da ssh). Implementa app.ServerRepo.
package serverrepo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
)

// FileName es el registro de servidores.
const FileName = "servers.json"

const format = 1

// Repo es app.ServerRepo. Dir "" = sys.ConfigDir().
type Repo struct{ Dir string }

var _ app.ServerRepo = Repo{}

type file struct {
	Format  int             `json:"format"`
	Servers []domain.Server `json:"servers"`
}

func (r Repo) path() (string, error) {
	if r.Dir != "" {
		return filepath.Join(r.Dir, FileName), nil
	}
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, FileName), nil
}

// ListServers devuelve los servidores por nombre. Sin archivo, ninguno.
func (r Repo) ListServers(ctx context.Context) ([]domain.Server, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := r.path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", p, err)
	}
	var f file
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil || f.Format != format {
		return nil, fmt.Errorf("%s está dañado o es de otra versión de copysse", p)
	}
	for _, s := range f.Servers {
		if err := s.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
	}
	sort.Slice(f.Servers, func(i, j int) bool { return f.Servers[i].Name < f.Servers[j].Name })
	return f.Servers, nil
}

// SaveServer añade o reemplaza s por su nombre. Si s es el de por
// defecto, los demás dejan de serlo.
func (r Repo) SaveServer(ctx context.Context, s domain.Server) error {
	if err := s.Validate(); err != nil {
		return err
	}
	list, err := r.ListServers(ctx)
	if err != nil {
		return err
	}
	out := []domain.Server{s}
	for _, o := range list {
		if o.Name == s.Name {
			continue
		}
		if s.Default {
			o.Default = false
		}
		out = append(out, o)
	}
	return r.write(out)
}

// RemoveServer quita el servidor name (no falla si no estaba).
func (r Repo) RemoveServer(ctx context.Context, name string) error {
	list, err := r.ListServers(ctx)
	if err != nil {
		return err
	}
	out := list[:0]
	for _, o := range list {
		if o.Name != name {
			out = append(out, o)
		}
	}
	return r.write(out)
}

func (r Repo) write(list []domain.Server) error {
	p, err := r.path()
	if err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	data, err := json.MarshalIndent(file{Format: format, Servers: list}, "", "  ")
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(p, append(data, '\n'))
}

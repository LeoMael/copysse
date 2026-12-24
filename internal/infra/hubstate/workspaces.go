package hubstate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/lockfile"
	"copysse/internal/infra/secret"
)

var _ app.WorkspaceMemory = Store{}

// memoFile es lo que este equipo recuerda de los workspaces de un servidor. No
// puede chocar con un espacio: sus archivos acaban en .key o en .state.
const memoFile = "workspaces.json"

// LoadMemo (app.WorkspaceMemory); vacío si no hay nada anotado.
func (s Store) LoadMemo(ctx context.Context, server string) (domain.WorkspaceMemo, error) {
	m := domain.WorkspaceMemo{Format: domain.WorkspaceMemoFormat, Known: map[string]domain.WorkspaceSeen{}}
	if err := ctx.Err(); err != nil {
		return m, err
	}
	dir, err := s.serverDir(server)
	if err != nil {
		return m, err
	}
	p := filepath.Join(dir, memoFile)
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	// Dañado es un error: de aquí sale si un workspace se vio cifrado.
	if err := json.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("%s está dañado: %w", p, err)
	}
	if m.Format != domain.WorkspaceMemoFormat {
		return m, fmt.Errorf("%s es de otra versión de copysse (%d)", p, m.Format)
	}
	if m.Known == nil {
		m.Known = map[string]domain.WorkspaceSeen{}
	}
	return m, nil
}

// UpdateMemo (app.WorkspaceMemory).
func (s Store) UpdateMemo(ctx context.Context, server string, change func(*domain.WorkspaceMemo)) error {
	dir, err := s.serverDir(server)
	if err != nil {
		return err
	}
	l, err := lockfile.Acquire(ctx, filepath.Join(dir, ".workspaces.lock"), lockfile.DefaultWait)
	if err != nil {
		return err
	}
	defer l.Release()
	m, err := s.LoadMemo(ctx, server)
	if err != nil {
		return err
	}
	change(&m)
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(filepath.Join(dir, memoFile), append(data, '\n'))
}

// ForgetSpace (app.WorkspaceMemory).
func (s Store) ForgetSpace(ctx context.Context, server, space string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	had := false
	for _, ext := range []string{keyExt, stateExt} {
		p, err := s.file(server, space, ext)
		if err != nil {
			return had, err
		}
		err = os.Remove(p)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return had, err
		}
		had = had || (err == nil && ext == keyExt)
	}
	return had, nil
}

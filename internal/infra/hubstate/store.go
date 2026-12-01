// Package hubstate guarda en este equipo lo que se sabe de cada espacio de
// un servidor (docs/SERVIDOR.md §2.2 y §2.4): la identidad del espacio
// (<config>/hub/<servidor>/<espacio>.key) y lo último sincronizado
// (<espacio>.state.json). Todo 0600 en una carpeta 0700, escrito con el
// escritor único de secretos.
package hubstate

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
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/lockfile"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
)

// Store es app.HubState y app.SpaceKeys. Dir "" = <config>/hub.
type Store struct{ Dir string }

var (
	_ app.HubState  = Store{}
	_ app.SpaceKeys = Store{}
)

const (
	keyExt   = ".key"
	stateExt = ".state.json"
	lockExt  = ".state.lock"
)

func (s Store) serverDir(server string) (string, error) {
	if err := domain.ValidServerName(server); err != nil {
		return "", err
	}
	root := s.Dir
	if root == "" {
		d, err := sys.ConfigDir()
		if err != nil {
			return "", err
		}
		root = filepath.Join(d, "hub")
	}
	return filepath.Join(root, server), nil
}

func (s Store) file(server, space, ext string) (string, error) {
	if err := domain.ValidSpaceName(space); err != nil {
		return "", err
	}
	dir, err := s.serverDir(server)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, space+ext), nil
}

// Load devuelve el estado guardado (vacío si no hay).
func (s Store) Load(ctx context.Context, server, space string) (domain.SyncState, error) {
	st := domain.SyncState{Chats: map[string]*domain.SyncBase{}}
	if err := ctx.Err(); err != nil {
		return st, err
	}
	p, err := s.file(server, space, stateExt)
	if err != nil {
		return st, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return domain.SyncState{}, fmt.Errorf("%s está dañado: %w", p, err)
	}
	if st.Chats == nil {
		st.Chats = map[string]*domain.SyncBase{}
	}
	return st, nil
}

// Save guarda el estado (0600).
func (s Store) Save(ctx context.Context, server, space string, st domain.SyncState) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p, err := s.file(server, space, stateExt)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(p, append(data, '\n'))
}

// Update (app.HubState).
func (s Store) Update(ctx context.Context, server, space string, change func(*domain.SyncState)) error {
	p, err := s.file(server, space, lockExt)
	if err != nil {
		return err
	}
	l, err := lockfile.Acquire(ctx, p, lockfile.DefaultWait)
	if err != nil {
		return err
	}
	defer l.Release()
	st, err := s.Load(ctx, server, space)
	if err != nil {
		return err
	}
	change(&st)
	return s.Save(ctx, server, space, st)
}

// LoadKey lee la identidad del espacio; app.ErrNotConnected si no está.
func (s Store) LoadKey(ctx context.Context, server, space string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	p, err := s.file(server, space, keyExt)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		base := fmt.Sprintf("%v (%s en %s)", app.ErrNotConnected, space, server)
		return "", app.WithSteps(fmt.Errorf("%w (%s en %s): conéctalo con «copysse server add»", app.ErrNotConnected, space, server),
			base, app.StepServers)
	}
	if err != nil {
		return "", err
	}
	defer clear(data)
	return string(bytes.TrimSpace(data)), nil
}

// SaveKey guarda la identidad del espacio (0600, secretwrite).
func (s Store) SaveKey(ctx context.Context, server, space, identity string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p, err := s.file(server, space, keyExt)
	if err != nil {
		return err
	}
	data := []byte(identity + "\n")
	defer clear(data)
	return secret.WriteFileAtomic(p, data)
}

// KnownSpaces son los espacios de server con llave en este equipo.
func (s Store) KnownSpaces(ctx context.Context, server string) ([]string, error) {
	dir, err := s.serverDir(server)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if name, ok := strings.CutSuffix(e.Name(), keyExt); ok && domain.ValidSpaceName(name) == nil {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, ctx.Err()
}

// RemoveServer borra las llaves y el estado de server.
func (s Store) RemoveServer(ctx context.Context, server string) (int, error) {
	known, err := s.KnownSpaces(ctx, server)
	if err != nil {
		return 0, err
	}
	dir, err := s.serverDir(server)
	if err != nil {
		return 0, err
	}
	if err := os.RemoveAll(dir); err != nil {
		return 0, err
	}
	return len(known), nil
}

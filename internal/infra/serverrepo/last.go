package serverrepo

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// LastFileName guarda el último servidor usado. Va aparte de servers.json
// porque un copysse anterior rechazaría allí un campo que no conoce.
const LastFileName = "servers-last.json"

type lastFile struct {
	Format int       `json:"format"`
	Name   string    `json:"name"`
	At     time.Time `json:"at"`
}

var _ app.ServerMemory = Repo{}

func (r Repo) lastPath() (string, error) {
	p, err := r.path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(p), LastFileName), nil
}

// LastUsed es el último servidor usado, "" si no hay o ya no está registrado.
// Un archivo dañado no impide nada: es solo un recuerdo.
func (r Repo) LastUsed(ctx context.Context) (string, error) {
	p, err := r.lastPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var f lastFile
	if json.Unmarshal(data, &f) != nil || domain.ValidServerName(f.Name) != nil {
		return "", nil
	}
	list, err := r.ListServers(ctx)
	if err != nil {
		return "", err
	}
	for _, s := range list {
		if s.Name == f.Name {
			return f.Name, nil
		}
	}
	return "", nil
}

// SetLastUsed recuerda name; si ya era el último, no escribe.
func (r Repo) SetLastUsed(ctx context.Context, name string) error {
	if err := domain.ValidServerName(name); err != nil {
		return err
	}
	if last, err := r.LastUsed(ctx); err == nil && last == name {
		return nil
	}
	p, err := r.lastPath()
	if err != nil {
		return err
	}
	data, err := json.Marshal(lastFile{Format: format, Name: name, At: time.Now().UTC().Truncate(time.Second)})
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(p, append(data, '\n'))
}

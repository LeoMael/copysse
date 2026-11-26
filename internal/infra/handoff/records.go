package handoff

import (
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
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
)

// recordsDir es la carpeta de los traspasos de este equipo, en la de
// configuración de copysse.
const recordsDir = "handoffs"

// Records es app.HandoffRecords: un <id>.json (0600) por traspaso en
// marcha, sin secretos. Dir "" = sys.ConfigDir()/handoffs.
type Records struct{ Dir string }

var _ app.HandoffRecords = Records{}

func (r Records) dir() (string, error) {
	if r.Dir != "" {
		return r.Dir, nil
	}
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, recordsDir), nil
}

// List devuelve los traspasos por fecha de inicio.
func (r Records) List(ctx context.Context) ([]domain.HandoffRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, err := r.dir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []domain.HandoffRecord
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || domain.ValidHandoffID(id) != nil || !e.Type().IsRegular() {
			continue
		}
		rec, err := readRecord(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.Before(out[j].StartedAt) })
	return out, nil
}

func readRecord(p string) (*domain.HandoffRecord, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var rec domain.HandoffRecord
	if err := decodeStrict(data, &rec); err != nil || domain.ValidHandoffID(rec.ID) != nil {
		return nil, fmt.Errorf("%s está dañado o es de otra versión de copysse", p)
	}
	return &rec, nil
}

// Save guarda (o reemplaza) el traspaso.
func (r Records) Save(ctx context.Context, rec domain.HandoffRecord) error {
	if err := domain.ValidHandoffID(rec.ID); err != nil {
		return err
	}
	dir, err := r.dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(filepath.Join(dir, rec.ID+".json"), append(data, '\n'))
}

// Remove olvida el traspaso (no falla si no estaba).
func (r Records) Remove(ctx context.Context, id string) error {
	if err := domain.ValidHandoffID(id); err != nil {
		return err
	}
	dir, err := r.dir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(dir, id+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

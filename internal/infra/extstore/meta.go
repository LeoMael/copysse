package extstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

const (
	metaName   = "meta.json"
	metaFormat = 1
	maxMeta    = 1 << 20
)

var idRe = regexp.MustCompile(`^x-[0-9]{8}-[0-9]{6}-[0-9a-f]{8}$`)

// validID: los ids son nombres de carpeta, así que solo valen los nuestros.
func validID(id string) bool { return idRe.MatchString(id) }

type meta struct {
	Format      int       `json:"format"`
	Tool        string    `json:"tool"`
	Account     string    `json:"account,omitempty"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Scope       string    `json:"scope"`
	Description string    `json:"description,omitempty"`
	Hash        string    `json:"hash,omitempty"`
	Size        int64     `json:"size"`
	Path        string    `json:"path"`
	Link        bool      `json:"link,omitempty"`
	DeletedAt   time.Time `json:"deleted_at"`
}

func writeMeta(dir string, t domain.ExtTrashed) error {
	data, err := json.MarshalIndent(meta{Format: metaFormat, Tool: string(t.Tool), Account: t.Account, Kind: string(t.Kind),
		Name: t.Name, Scope: string(t.Scope), Description: t.Description, Hash: t.Hash, Size: t.Size, Path: t.Path,
		Link: t.Link, DeletedAt: t.DeletedAt.UTC()}, "", "  ")
	if err != nil {
		return err
	}
	return secret.WriteFileAtomic(filepath.Join(dir, metaName), append(data, '\n'))
}

// readMeta lee una entrada y comprueba su forma: lo que dice de rutas lo
// vuelve a comprobar la app antes de restaurar.
func readMeta(dir string) (domain.ExtTrashed, error) {
	data, err := readSmall(filepath.Join(dir, metaName))
	if err != nil {
		return domain.ExtTrashed{}, err
	}
	var m meta
	if err := json.Unmarshal(data, &m); err != nil {
		return domain.ExtTrashed{}, err
	}
	t := domain.ExtTrashed{ID: filepath.Base(dir), Tool: domain.ToolID(m.Tool), Account: m.Account, Kind: domain.ExtKind(m.Kind),
		Name: m.Name, Scope: domain.ExtScope(m.Scope), Description: m.Description, Hash: m.Hash, Size: m.Size, Path: m.Path,
		Link: m.Link, DeletedAt: m.DeletedAt}
	t.Stamp = modTime(filepath.Join(dir, metaName))
	switch {
	case m.Format != metaFormat:
		return t, fmt.Errorf("formato %d no soportado", m.Format)
	case !t.Tool.Valid() || !t.Kind.Valid() || !t.Scope.Valid() || t.Name == "" || t.DeletedAt.IsZero():
		return t, errors.New("datos no válidos")
	case !filepath.IsAbs(t.Path) || filepath.Clean(t.Path) != t.Path:
		return t, errors.New("ruta de origen no válida")
	}
	if _, err := os.Lstat(filepath.Join(dir, dataName)); err != nil {
		return t, errors.New("falta el contenido")
	}
	return t, nil
}

// modTime es la fecha del archivo (cero si no se sabe).
func modTime(p string) time.Time {
	fi, err := os.Lstat(p)
	if err != nil {
		return time.Time{}
	}
	return fi.ModTime()
}

func readSmall(p string) ([]byte, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxMeta+1))
	if err == nil && len(data) > maxMeta {
		err = errors.New("demasiado grande")
	}
	return data, err
}

// Package trash es la papelera de conversaciones de copysse (app.TrashStore):
// <config>/trash/<id>/ con manifest.json (0600) y lo movido en files/. Cada
// carpeta es 0700. Mueve con fsx (que sabe ir a otro sistema de archivos),
// deshace si algo falla a mitad y nunca pisa al restaurar. No sigue enlaces
// ni sale de la carpeta de la cuenta.
package trash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/owned"
	"copysse/internal/infra/sys"
)

const (
	dirName      = "trash"
	manifestName = "manifest.json"
	filesName    = "files"
	deleting     = ".del-" // una entrada a medio borrar
	maxManifest  = 256 << 20
)

// Store es la papelera. El valor cero usa <config>/trash y los renombrados
// reales (las pruebas inyectan fallos con Mover).
type Store struct {
	Dir   string
	Mover fsx.Mover
}

var _ app.TrashStore = Store{}

func (s Store) root() (string, error) {
	if s.Dir != "" {
		return s.Dir, nil
	}
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, dirName), nil
}

// entryDir es la carpeta de una entrada.
func (s Store) entryDir(id string) (string, error) {
	if err := domain.ValidTrashID(id); err != nil {
		return "", err
	}
	root, err := s.root()
	if err != nil {
		return "", err
	}
	if err := realDir(root); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	return filepath.Join(root, id), nil
}

// realDir exige que d sea una carpeta de verdad.
func realDir(d string) error {
	fi, err := os.Lstat(d)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s no es una carpeta (¿un enlace?): no la uso", d)
	}
	return nil
}

// Measure (app.TrashStore).
func (Store) Measure(ctx context.Context, base string, p app.SessionPurge) (*app.OwnedFiles, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return owned.New(base).Files(p)
}

// List (app.TrashStore). Borra del todo lo que un borrado dejó a medias.
func (s Store) List(ctx context.Context) ([]domain.TrashEntry, []domain.Warning, error) {
	root, err := s.root()
	if err != nil {
		return nil, nil, err
	}
	if err := realDir(root); errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	var out []domain.TrashEntry
	var warns []domain.Warning
	for _, d := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if strings.HasPrefix(d.Name(), deleting) {
			_ = os.RemoveAll(filepath.Join(root, d.Name()))
		}
		if !d.IsDir() || domain.ValidTrashID(d.Name()) != nil {
			continue
		}
		e, err := readManifest(filepath.Join(root, d.Name()))
		if err != nil {
			warns = append(warns, domain.Warning{Code: domain.WarnPartial, Text: err.Error()})
			continue
		}
		out = append(out, *e)
	}
	slices.SortStableFunc(out, func(a, b domain.TrashEntry) int { return b.At.Compare(a.At) })
	return out, warns, nil
}

// Delete (app.TrashStore).
func (s Store) Delete(ctx context.Context, id string) error {
	dir, err := s.load(ctx, id)
	if err != nil {
		return err
	}
	gone := filepath.Join(filepath.Dir(dir), deleting+id)
	if err := os.Rename(dir, gone); err != nil {
		return fmt.Errorf("borrar %s de la papelera: %w", id, err)
	}
	if err := os.RemoveAll(gone); err != nil {
		return fmt.Errorf("borrar %s de la papelera: %w", id, err)
	}
	return nil
}

// load comprueba que la entrada existe y devuelve su carpeta.
func (s Store) load(ctx context.Context, id string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir, err := s.entryDir(id)
	if err != nil {
		return "", err
	}
	if err := realDir(dir); errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%s %w", id, app.ErrTrashMissing)
	} else if err != nil {
		return "", err
	}
	return dir, nil
}

// readManifest lee y valida el manifiesto de la entrada dir.
func readManifest(dir string) (*domain.TrashEntry, error) {
	p := filepath.Join(dir, manifestName)
	bad := fmt.Errorf("%s está dañado o es de otra versión de copysse", p)
	fi, err := os.Lstat(p)
	if err != nil {
		return nil, fmt.Errorf("papelera: %w", err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxManifest {
		return nil, bad
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("papelera: %w", err)
	}
	var e domain.TrashEntry
	if json.Unmarshal(data, &e) != nil || e.Format != domain.TrashFormat || e.ID != filepath.Base(dir) ||
		len(e.Files) == 0 || !filepath.IsAbs(e.Base) {
		return nil, bad
	}
	for _, rel := range relPaths(e) {
		if !filepath.IsLocal(filepath.FromSlash(rel)) {
			return nil, bad
		}
	}
	return &e, nil
}

func relPaths(e domain.TrashEntry) []string {
	var out []string
	for _, f := range e.Files {
		out = append(out, f.Path)
	}
	for _, l := range e.Lines {
		out = append(out, l.Path)
	}
	return out
}

func writeManifest(dir string, e domain.TrashEntry) error {
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteAtomic(filepath.Join(dir, manifestName), append(data, '\n'), 0o600)
}

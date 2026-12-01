// Package trash es la papelera de conversaciones de copysse (app.TrashStore):
// <config>/trash/<id>/ con manifest.json (0600) y lo movido en files/. Cada
// carpeta es 0700. Mueve con fsx (que sabe ir a otro sistema de archivos),
// deshace si algo falla a mitad y nunca pisa al restaurar. No sigue enlaces
// ni sale de la carpeta de la cuenta.
//
// Lo que escribe coge el candado <config>/trash.lock. Una entrada se prepara
// en .new-<id> y toma su nombre cuando está entera; si copysse muere antes,
// el siguiente que coge el candado la hace visible (settle).
package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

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
	moving       = ".new-" // una entrada a medio mover
	maxManifest  = 256 << 20
)

// Store es la papelera. El valor cero usa <config>/trash y los renombrados
// reales (las pruebas inyectan fallos con Mover).
type Store struct {
	Dir   string
	Mover fsx.Mover
	Wait  time.Duration // espera del candado (0 = lockfile.DefaultWait)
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

// List (app.TrashStore). Si nadie más usa la papelera, antes arregla lo que
// una orden que murió dejó a medias.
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
	if l, err := s.lock(ctx, noWait); err == nil {
		l.Release()
	}
	return list(ctx, root)
}

// list da las entradas enteras de root.
func list(ctx context.Context, root string) ([]domain.TrashEntry, []domain.Warning, error) {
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
		dir := filepath.Join(root, d.Name())
		if !d.IsDir() || domain.ValidTrashID(d.Name()) != nil {
			continue
		}
		e, err := readEntry(dir)
		if err != nil {
			if _, gone := os.Lstat(dir); !errors.Is(gone, fs.ErrNotExist) {
				warns = append(warns, domain.Warning{Code: domain.WarnPartial, Text: err.Error()})
			}
			continue
		}
		out = append(out, *e)
	}
	slices.SortStableFunc(out, func(a, b domain.TrashEntry) int { return b.At.Compare(a.At) })
	return out, warns, nil
}

// Delete (app.TrashStore).
func (s Store) Delete(ctx context.Context, id string) error {
	dir, l, err := s.lockEntry(ctx, id)
	if err != nil {
		return err
	}
	defer l.Release()
	return discard(dir)
}

// discard borra la entrada dir del todo, con las copias a medias que dejara.
func discard(dir string) error {
	if e, err := readManifest(dir); err == nil {
		newMover(Store{}, dir, *e).dropParts()
	}
	return remove(dir)
}

// Broken (app.TrashStore).
func (s Store) Broken(ctx context.Context) ([]domain.TrashBroken, error) {
	root, err := s.root()
	if err != nil {
		return nil, err
	}
	if err := realDir(root); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []domain.TrashBroken
	for _, d := range dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dir := filepath.Join(root, d.Name())
		if !d.IsDir() || domain.ValidTrashID(d.Name()) != nil {
			continue
		}
		if _, err := readManifest(dir); err != nil && there(dir) {
			out = append(out, owned.Broken(dir, err))
		}
	}
	return out, nil
}

// remove borra la entrada dir del todo (con el candado cogido).
func remove(dir string) error {
	id := filepath.Base(dir)
	gone := filepath.Join(filepath.Dir(dir), deleting+id)
	if err := os.RemoveAll(gone); err != nil {
		return fmt.Errorf("borrar %s de la papelera: %w", id, err)
	}
	if err := fsx.Rename(dir, gone); err != nil {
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

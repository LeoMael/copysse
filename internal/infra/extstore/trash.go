package extstore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/ids"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/owned"
)

// Trash es app.ExtTrash: una carpeta por extensión, <id>/, con meta.json y lo
// movido en data. Dir "" = <config>/ext-trash. Lo que escribe coge el candado
// <config>/ext-trash.lock. Una entrada se prepara en .new-<id> y toma su nombre
// cuando está entera; si copysse muere antes, el siguiente que coge el candado
// la hace visible (settle).
type Trash struct {
	Dir string
	// Mover mueve lo que entra y lo que vuelve (las pruebas le inyectan
	// fallos); el valor cero es el real.
	Mover fsx.Mover
	// NewID da el identificador de cada entrada (nil = uno al azar).
	NewID func(now time.Time) string
	// Wait es la espera del candado (0 = lockfile.DefaultWait).
	Wait time.Duration
}

var _ app.ExtTrash = Trash{}

const (
	dataName = "data"
	moving   = ".new-" // una entrada a medio mover
	deleting = ".del-" // una entrada a medio borrar
)

func (t Trash) root() (string, error) { return configPath(t.Dir, "ext-trash") }

// PutExt mueve a la papelera las extensiones de items (Path es de dónde
// salen), todas o ninguna: si una falla, las anteriores vuelven a su sitio. Lo
// que no puede volver se queda en la papelera, a la vista.
func (t Trash) PutExt(ctx context.Context, items []domain.ExtTrashed) (_ []domain.ExtTrashed, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, l, err := t.lock(ctx, t.wait())
	if err != nil {
		return nil, err
	}
	defer l.Release()
	var out []domain.ExtTrashed
	for _, it := range items {
		if err = ctx.Err(); err == nil {
			it.ID = t.newID(it.DeletedAt)
			err = t.put(root, &it)
		}
		if err != nil {
			return nil, errors.Join(fmt.Errorf("mover %s a la papelera: %w", it.Path, err), t.undo(root, out))
		}
		out = append(out, it)
	}
	for _, it := range out {
		if err := publish(root, it.ID); err != nil {
			return nil, errors.Join(err, t.undo(root, out))
		}
	}
	return out, nil
}

// put prepara una entrada oculta: guarda meta.json y mueve la extensión. Si el
// movimiento falla no deja rastro en la papelera.
func (t Trash) put(root string, it *domain.ExtTrashed) error {
	fi, err := os.Lstat(it.Path)
	if err != nil {
		return err
	}
	it.Link = fi.Mode()&fs.ModeSymlink != 0
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(root, 0o700); err != nil {
		return err
	}
	if there(filepath.Join(root, it.ID)) {
		return fmt.Errorf("%s ya está en la papelera", it.ID)
	}
	dir := filepath.Join(root, moving+it.ID)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	if err := writeMeta(dir, *it); err != nil {
		return errors.Join(err, dropEmpty(dir))
	}
	if _, err := t.Mover.MoveAside(it.Path, dir, dataName); err != nil {
		if there(filepath.Join(dir, dataName)) { // otro disco: se copió entera, pero el original no se pudo borrar
			return errors.Join(err, publish(root, it.ID), fmt.Errorf("la copia completa quedó en la papelera (%s)", it.ID))
		}
		return errors.Join(err, dropEmpty(dir))
	}
	return nil
}

// undo devuelve a su sitio lo movido por un PutExt que falló; lo que no puede
// volver se queda en la papelera, a la vista.
func (t Trash) undo(root string, items []domain.ExtTrashed) error {
	var errs []error
	for i := len(items) - 1; i >= 0; i-- {
		dir := filepath.Join(root, moving+items[i].ID)
		if !there(dir) {
			dir = filepath.Join(root, items[i].ID)
		}
		if err := t.moveBack(dir, items[i].Path); err != nil {
			errs = append(errs, fmt.Errorf("%s quedó en la papelera (%s): %w", items[i].Path, items[i].ID, err), publish(root, items[i].ID))
		}
	}
	return errors.Join(errs...)
}

// ListExt son las extensiones de la papelera, la última primero. Una entrada
// que no se puede leer es un aviso: sigue ahí. Si nadie más la usa, antes
// arregla lo que una orden que murió dejó a medias.
func (t Trash) ListExt(ctx context.Context) ([]domain.ExtTrashed, []domain.Warning, error) {
	root, err := t.root()
	if err != nil {
		return nil, nil, err
	}
	if !there(root) {
		return nil, nil, nil
	}
	if _, l, err := t.lock(ctx, noWait); err == nil {
		l.Release()
	}
	return list(ctx, root)
}

func list(ctx context.Context, root string) ([]domain.ExtTrashed, []domain.Warning, error) {
	ents, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var out []domain.ExtTrashed
	var warns []domain.Warning
	for _, e := range ents {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if !e.IsDir() || !validID(e.Name()) {
			continue
		}
		it, err := readMeta(filepath.Join(root, e.Name()))
		if err != nil {
			if there(filepath.Join(root, e.Name())) { // si no, se fue mientras tanto
				warns = append(warns, domain.Warning{Code: domain.WarnPartial,
					Text: fmt.Sprintf("la entrada %s de la papelera no se puede leer: %v", e.Name(), err)})
			}
			continue
		}
		it.Damaged = whole(filepath.Join(root, e.Name()), it) != nil
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DeletedAt.After(out[j].DeletedAt) })
	return out, warns, nil
}

// RestoreExt devuelve la entrada a dst. Nunca pisa: si dst existe es
// fsplan.ErrExists y la entrada sigue en la papelera.
func (t Trash) RestoreExt(ctx context.Context, id, dst string, damaged bool) error {
	dir, l, err := t.lockEntry(ctx, id)
	if err != nil {
		return err
	}
	defer l.Release()
	it, err := readMeta(dir)
	switch {
	case err != nil && !damaged:
		return err
	case err == nil && there(dst):
		return t.finishHalf(dir, dst, it)
	case !damaged:
		if err := whole(dir, it); err != nil {
			return fmt.Errorf("%w; está en %s", err, filepath.Join(dir, dataName))
		}
	}
	return t.moveBack(dir, dst)
}

// DeleteExt borra para siempre las entradas.
func (t Trash) DeleteExt(ctx context.Context, idList []string) error {
	for _, id := range idList {
		if err := t.deleteOne(ctx, id); err != nil {
			return fmt.Errorf("borrar %s de la papelera: %w", id, err)
		}
	}
	return nil
}

func (t Trash) deleteOne(ctx context.Context, id string) error {
	dir, l, err := t.lockEntry(ctx, id)
	if err != nil {
		return err
	}
	defer l.Release()
	return discard(dir)
}

// discard borra la entrada dir del todo, con las copias a medias que dejara.
func discard(dir string) error {
	if it, _ := readMeta(dir); it.Path != "" {
		dropPartsFor(dir, it.Path)
	}
	return remove(dir)
}

// BrokenExt (app.ExtTrash).
func (t Trash) BrokenExt(ctx context.Context) ([]domain.TrashBroken, error) {
	root, err := t.root()
	if err != nil || !there(root) {
		return nil, err
	}
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []domain.TrashBroken
	for _, e := range ents {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dir := filepath.Join(root, e.Name())
		if !e.IsDir() || !validID(e.Name()) {
			continue
		}
		if _, err := readMeta(dir); err != nil && there(dir) {
			out = append(out, owned.Broken(dir, err))
		}
	}
	return out, nil
}

// remove borra la entrada dir del todo, con el candado cogido. Antes le quita
// el nombre: a medio borrar ya no se ve ni se puede restaurar.
func remove(dir string) error {
	gone := filepath.Join(filepath.Dir(dir), deleting+filepath.Base(dir))
	if err := removeTree(gone); err != nil {
		return err
	}
	if err := fsx.Rename(dir, gone); err != nil {
		return err
	}
	return removeTree(gone)
}

// removeTree borra dir; si dentro hay carpetas sin permiso de escritura, se lo
// da antes (nunca a través de un enlace).
func removeTree(dir string) error {
	if err := os.RemoveAll(dir); err == nil {
		return nil
	}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if d != nil && d.IsDir() {
			_ = os.Chmod(p, 0o700)
		}
		if err != nil && !errors.Is(err, fs.ErrPermission) {
			return err
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.RemoveAll(dir)
}

func (t Trash) newID(now time.Time) string {
	if t.NewID != nil {
		return t.NewID(now)
	}
	return "x-" + now.UTC().Format("20060102-150405") + "-" + strings.ReplaceAll(ids.NewUUID(), "-", "")[:8]
}

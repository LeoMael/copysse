package extstore

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/ids"
	"copysse/internal/infra/fsx"
)

// Trash es app.ExtTrash: una carpeta por extensión, <id>/, con meta.json y lo
// movido en data. Dir "" = <config>/ext-trash.
type Trash struct {
	Dir string
	// Mover mueve lo que entra y lo que vuelve (las pruebas le inyectan
	// fallos); el valor cero es el real.
	Mover fsx.Mover
	// NewID da el identificador de cada entrada (nil = uno al azar).
	NewID func(now time.Time) string
}

var _ app.ExtTrash = Trash{}

const dataName = "data"

func (t Trash) root() (string, error) { return configPath(t.Dir, "ext-trash") }

// PutExt mueve a la papelera las extensiones de items (Path es de dónde
// salen), todas o ninguna: si una falla, las anteriores vuelven a su sitio.
func (t Trash) PutExt(ctx context.Context, items []domain.ExtTrashed) (out []domain.ExtTrashed, err error) {
	root, err := t.root()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, t.undo(root, out))
			out = nil
		}
	}()
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		it.ID = t.newID(it.DeletedAt)
		if err := t.put(root, &it); err != nil {
			return out, fmt.Errorf("mover %s a la papelera: %w", it.Path, err)
		}
		out = append(out, it)
	}
	return out, nil
}

// put guarda meta.json y mueve la extensión. Si el movimiento falla no deja
// rastro en la papelera.
func (t Trash) put(root string, it *domain.ExtTrashed) error {
	fi, err := os.Lstat(it.Path)
	if err != nil {
		return err
	}
	it.Link = fi.Mode()&fs.ModeSymlink != 0
	if err := t.ensure(root); err != nil {
		return err
	}
	dir := filepath.Join(root, it.ID)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return err
	}
	if err := writeMeta(dir, *it); err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	if _, err := t.Mover.MoveAside(it.Path, dir, dataName); err != nil {
		return errors.Join(err, dropFailed(dir))
	}
	return nil
}

// dropFailed quita una entrada cuyo movimiento falló, salvo que tenga
// contenido: se copió entero (otro disco) y no se pudo borrar el original, o
// solo a medias; esa copia es lo único completo.
func dropFailed(dir string) error {
	if _, err := os.Lstat(filepath.Join(dir, dataName)); err == nil {
		return fmt.Errorf("la copia completa quedó en la papelera (%s)", filepath.Base(dir))
	}
	return os.RemoveAll(dir)
}

// ensure crea la papelera con 0700 (y la cierra si era más abierta).
func (t Trash) ensure(root string) error {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	return os.Chmod(root, 0o700)
}

// undo devuelve a su sitio lo movido por un PutExt que falló.
func (t Trash) undo(root string, items []domain.ExtTrashed) error {
	var errs []error
	for i := len(items) - 1; i >= 0; i-- {
		if err := t.moveBack(root, items[i].ID, items[i].Path); err != nil {
			errs = append(errs, fmt.Errorf("%s quedó en la papelera (%s): %w", items[i].Path, items[i].ID, err))
		}
	}
	return errors.Join(errs...)
}

// ListExt son las extensiones de la papelera, la última primero. Una entrada
// que no se puede leer es un aviso: sigue ahí.
func (t Trash) ListExt(ctx context.Context) ([]domain.ExtTrashed, []domain.Warning, error) {
	root, err := t.root()
	if err != nil {
		return nil, nil, err
	}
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
			warns = append(warns, domain.Warning{Code: domain.WarnPartial,
				Text: fmt.Sprintf("la entrada %s de la papelera no se puede leer: %v", e.Name(), err)})
			continue
		}
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DeletedAt.After(out[j].DeletedAt) })
	return out, warns, nil
}

// RestoreExt devuelve la entrada a dst. Nunca pisa: si dst existe es
// fsplan.ErrExists y la entrada sigue en la papelera.
func (t Trash) RestoreExt(ctx context.Context, id, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	root, err := t.root()
	if err != nil {
		return err
	}
	if !validID(id) {
		return fmt.Errorf("entrada de la papelera no válida: %q", id)
	}
	return t.moveBack(root, id, dst)
}

// moveBack mueve data de la entrada a dst y borra la entrada.
func (t Trash) moveBack(root, id, dst string) error {
	dir := filepath.Join(root, id)
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s: %w", dst, fsplan.ErrExists)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if _, err := t.Mover.MoveAside(filepath.Join(dir, dataName), filepath.Dir(dst), filepath.Base(dst)); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

// DeleteExt borra para siempre las entradas.
func (t Trash) DeleteExt(ctx context.Context, idList []string) error {
	root, err := t.root()
	if err != nil {
		return err
	}
	for _, id := range idList {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validID(id) {
			return fmt.Errorf("entrada de la papelera no válida: %q", id)
		}
		if err := removeEntry(filepath.Join(root, id)); err != nil {
			return fmt.Errorf("borrar %s de la papelera: %w", id, err)
		}
	}
	return nil
}

// removeEntry borra una entrada; si dentro hay carpetas sin permiso de
// escritura, se lo da antes (nunca a través de un enlace).
func removeEntry(dir string) error {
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
	return "x-" + now.UTC().Format("20060102-150405") + "-" + ids.NewUUID()[:8]
}

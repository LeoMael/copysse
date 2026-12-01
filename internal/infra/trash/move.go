package trash

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/owned"
)

// storedRel es dónde queda rel (de la cuenta base) dentro de files/: la ruta
// absoluta original sin su unidad, para que se vea de dónde salió.
func storedRel(base, rel string) string {
	base = strings.TrimLeft(base[len(filepath.VolumeName(base)):], `/\`)
	return filepath.Join(filesName, base, filepath.FromSlash(rel))
}

// mover mueve los archivos de una entrada y sabe deshacerlo.
type mover struct {
	s    Store
	dir  string // carpeta de la entrada
	base string // carpeta de la cuenta
	done []domain.TrashFile
}

func (m *mover) live(f domain.TrashFile) string {
	return filepath.Join(m.base, filepath.FromSlash(f.Path))
}

func (m *mover) stored(f domain.TrashFile) string {
	return filepath.Join(m.dir, storedRel(m.base, f.Path))
}

// out mueve f de la cuenta a la papelera.
func (m *mover) out(f domain.TrashFile) error {
	ok, err := owned.Reachable(m.base, m.live(f))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s está tras un enlace: no se mueve", m.live(f))
	}
	if _, err := m.s.Mover.MoveAside(m.live(f), m.dir, storedRel(m.base, f.Path)); err != nil {
		return err
	}
	m.done = append(m.done, f)
	return nil
}

// back devuelve f a la cuenta, sin pisar nada.
func (m *mover) back(f domain.TrashFile) error {
	if err := m.free(f); err != nil {
		return err
	}
	src, dst := m.stored(f), m.live(f)
	if !f.Dir {
		// Un enlace duro no pisa nunca: ni aunque el destino aparezca ahora.
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return err
		}
		if err := os.Link(src, dst); err == nil {
			return os.Remove(src)
		} else if errors.Is(err, fs.ErrExist) {
			return conflict(dst)
		}
	}
	_, err := m.s.Mover.MoveAside(src, filepath.Dir(dst), filepath.Base(dst))
	return err
}

// free exige que en el destino de f no haya nada y que no esté tras un enlace.
func (m *mover) free(f domain.TrashFile) error {
	dst := m.live(f)
	ok, err := owned.Reachable(m.base, dst)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s está tras un enlace: no se restaura", dst)
	}
	if _, err := os.Lstat(dst); err == nil {
		return conflict(dst)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func conflict(p string) error { return fmt.Errorf("%s %w: no se pisa", p, app.ErrTrashConflict) }

// undo deshace lo movido a la papelera, lo último primero. Sigue aunque algo
// falle: lo que no se pudo devolver sigue en la papelera.
func (m *mover) undo() error {
	var errs []error
	for i := len(m.done) - 1; i >= 0; i-- {
		errs = append(errs, m.back(m.done[i]))
	}
	m.done = nil
	return errors.Join(errs...)
}

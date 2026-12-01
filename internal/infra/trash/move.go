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
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/owned"
)

// storedRel es dónde queda rel (de la cuenta base) dentro de files/: la ruta
// absoluta original sin su unidad, para que se vea de dónde salió.
func storedRel(base, rel string) string {
	base = strings.TrimLeft(base[len(filepath.VolumeName(base)):], `/\`)
	return filepath.Join(filesName, base, filepath.FromSlash(rel))
}

// mover mueve los archivos de una entrada, en los dos sentidos.
type mover struct {
	mv  fsx.Mover
	dir string // carpeta de la entrada
	e   domain.TrashEntry
}

func newMover(s Store, dir string, e domain.TrashEntry) *mover {
	mv := s.Mover
	mv.Part = fsx.DefaultPart + e.ID + "-"
	return &mover{mv: mv, dir: dir, e: e}
}

func (m *mover) live(f domain.TrashFile) string {
	return filepath.Join(m.e.Base, filepath.FromSlash(f.Path))
}

func (m *mover) stored(f domain.TrashFile) string {
	return filepath.Join(m.dir, storedRel(m.e.Base, f.Path))
}

// out mueve f de la cuenta a la papelera.
func (m *mover) out(f domain.TrashFile) error {
	if err := m.reachable(f); err != nil {
		return err
	}
	_, err := m.mv.MoveAside(m.live(f), m.dir, storedRel(m.e.Base, f.Path))
	return err
}

// reachable exige que a f, en la cuenta, se llegue sin pasar por un enlace.
func (m *mover) reachable(f domain.TrashFile) error {
	ok, err := owned.Reachable(m.e.Base, m.live(f))
	if err == nil && !ok {
		err = fmt.Errorf("%s está tras un enlace: no se toca", m.live(f))
	}
	return err
}

// back mueve src (en la papelera) a dst (en la cuenta), donde no hay nada.
func (m *mover) back(src, dst string) error {
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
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
	_, err = m.mv.MoveAside(src, filepath.Dir(dst), filepath.Base(dst))
	return err
}

func conflict(p string) error { return fmt.Errorf("%s %w: no se pisa", p, app.ErrTrashConflict) }

// dropParts borra las copias a medias entre discos de esta entrada que dejó
// una orden que murió: el original de cada una sigue entero (fsx.Mover.Part).
// Al mezclar carpetas se copia también dentro de ellas (merge.go).
func (m *mover) dropParts() {
	for _, f := range m.e.Files {
		places := []string{m.stored(f)}
		if m.reachable(f) == nil {
			places = append(places, m.live(f))
		}
		for _, p := range places {
			m.dropPartsIn(filepath.Dir(p))
			if f.Dir {
				m.dropPartsUnder(p)
			}
		}
	}
}

// dropPartsIn borra las que están directamente en dir.
func (m *mover) dropPartsIn(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() && m.isPart(e.Name()) {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

// dropPartsUnder borra las que están bajo dir, sin seguir enlaces.
func (m *mover) dropPartsUnder(dir string) {
	if realDir(dir) != nil {
		return
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || !m.isPart(d.Name()) {
			return nil
		}
		_ = os.RemoveAll(p)
		return fs.SkipDir
	})
}

func (m *mover) isPart(name string) bool { return strings.HasPrefix(name, fsx.DefaultPart+m.e.ID+"-") }

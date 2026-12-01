package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/domain"
)

// Restore (app.TrashStore). Comprueba todos los destinos antes de mover
// nada. Lo restaurado queda con la fecha de ahora: las herramientas borran
// conversaciones viejas por la fecha del archivo.
func (s Store) Restore(ctx context.Context, id, base string) (*domain.TrashEntry, error) {
	dir, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	e, err := readManifest(dir)
	if err != nil {
		return nil, err
	}
	if filepath.Clean(base) != e.Base {
		return nil, fmt.Errorf("la conversación salió de %s y la cuenta %s está ahora en %s: no se restaura en otra carpeta",
			e.Base, e.Account, base)
	}
	m := &mover{s: s, dir: dir, base: e.Base}
	here, err := m.pending(e.Files)
	if err != nil {
		return nil, err
	}
	if err := m.restore(here, *e); err != nil {
		return nil, err
	}
	return e, os.RemoveAll(dir)
}

// pending son los archivos que siguen en la papelera. Una entrada a medias
// (copysse murió al moverla) tiene los demás todavía en su sitio.
func (m *mover) pending(files []domain.TrashFile) ([]domain.TrashFile, error) {
	var out []domain.TrashFile
	for _, f := range files {
		_, err := os.Lstat(m.stored(f))
		if err == nil {
			if err := m.free(f); err != nil {
				return nil, err
			}
			out = append(out, f)
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if _, err := os.Lstat(m.live(f)); err != nil {
			return nil, fmt.Errorf("a la papelera le falta %s: %w", f.Path, err)
		}
	}
	return out, nil
}

// restore devuelve los archivos y las líneas; si algo falla, lo ya devuelto
// vuelve a la papelera.
func (m *mover) restore(files []domain.TrashFile, e domain.TrashEntry) error {
	var done []domain.TrashFile
	err := func() error {
		for _, f := range files {
			if err := m.back(f); err != nil {
				return fmt.Errorf("restaurar: %w", err)
			}
			done = append(done, f)
		}
		return putLines(e)
	}()
	if err == nil {
		now := time.Now()
		for _, f := range done {
			_ = os.Chtimes(m.live(f), now, now)
		}
		return nil
	}
	for i := len(done) - 1; i >= 0; i-- {
		err = errors.Join(err, m.out(done[i]))
	}
	return err
}

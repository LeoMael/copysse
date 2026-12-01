package trash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/app"
)

// Restore (app.TrashStore). Comprueba todos los destinos antes de mover
// nada. Lo restaurado queda con la fecha de ahora: las herramientas borran
// conversaciones viejas por la fecha del archivo.
func (s Store) Restore(ctx context.Context, id, base string, partial bool) (*app.TrashBack, error) {
	dir, l, err := s.lockEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	defer l.Release()
	e, err := readEntry(dir)
	if err != nil {
		return nil, err
	}
	if filepath.Clean(base) != e.Base {
		return nil, fmt.Errorf("la conversación salió de %s y la cuenta %s está ahora en %s: no se restaura en otra carpeta",
			e.Base, e.Account, base)
	}
	mode := strict
	if partial {
		mode = beside
	}
	m := newMover(s, dir, *e)
	m.dropParts()
	aside, err := m.restore(mode)
	if err != nil {
		return nil, err
	}
	out := &app.TrashBack{Entry: *e, Aside: aside, Dir: dir}
	if holdsFiles(filepath.Join(dir, filesName)) {
		out.Left = true // el manifiesto no lo nombra: no se borra
		return out, nil
	}
	return out, remove(dir)
}

// restore devuelve los archivos y las líneas; si algo falla, lo ya devuelto
// vuelve a la papelera.
func (m *mover) restore(mode mergeMode) ([]string, error) {
	p, err := m.plan(mode)
	if err != nil {
		return nil, err
	}
	if err := p.apply(); err != nil {
		return nil, err
	}
	if err := putLines(m.e); err != nil {
		return nil, errors.Join(err, p.undo(p.moves))
	}
	now := time.Now()
	for _, s := range p.moves {
		_ = os.Chtimes(s.dst, now, now)
	}
	return p.aside, p.finish()
}

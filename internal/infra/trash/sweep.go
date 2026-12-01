package trash

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

// sweepName guarda cuándo se vio caducada por primera vez cada entrada.
const (
	sweepName = "sweep.json"
	maxSweep  = 16 << 20
)

// sweepState es sweepName.
type sweepState struct {
	Last time.Time            `json:"last"` // el último barrido
	Seen map[string]time.Time `json:"seen"`
}

// Sweep (app.TrashStore). Una entrada se borra si se vio caducada hace
// domain.TrashGrace o más y sigue estándolo: si el reloj retrocede (estaba
// adelantado), la cuenta empieza otra vez.
func (s Store) Sweep(ctx context.Context, now time.Time) (app.TrashSweep, error) {
	var out app.TrashSweep
	root, err := s.root()
	if err != nil {
		return out, err
	}
	if err := realDir(root); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	l, err := s.lock(ctx, s.wait())
	if err != nil {
		return out, err
	}
	defer l.Release()
	entries, _, err := list(ctx, root)
	if err != nil {
		return out, err
	}
	old := readSweep(root)
	next, due := old.next(entries, now, &out.Held)
	var errs []error
	for _, id := range due {
		if err := discard(filepath.Join(root, id)); err != nil {
			errs = append(errs, err)
		} else {
			out.Deleted++
		}
	}
	return out, errors.Join(append(errs, writeSweep(root, old, next))...)
}

// next es el estado tras mirar entries y los ids que toca borrar; en held
// cuenta las que caducaron y no se borran.
func (st sweepState) next(entries []domain.TrashEntry, now time.Time, held *int) (sweepState, []string) {
	if now.Before(st.Last) {
		st.Seen = nil
	}
	out := sweepState{Last: now, Seen: map[string]time.Time{}}
	var due []string
	for _, e := range entries {
		seen := st.Seen[e.ID]
		switch {
		case !e.Expired(now):
		case e.State() != domain.TrashOK:
			*held++
		case seen.IsZero() || seen.After(now):
			out.Seen[e.ID] = now
		case now.Sub(seen) < domain.TrashGrace:
			out.Seen[e.ID] = seen
		default:
			due = append(due, e.ID)
		}
	}
	return out, due
}

// readSweep da lo guardado; si no se puede leer, nada se ha visto caducado.
func readSweep(root string) sweepState {
	var st sweepState
	p := filepath.Join(root, sweepName)
	if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() || fi.Size() > maxSweep {
		return st
	}
	if data, err := os.ReadFile(p); err != nil || json.Unmarshal(data, &st) != nil {
		return sweepState{}
	}
	return st
}

// writeSweep no crea el archivo si no hay nada que apuntar.
func writeSweep(root string, old, next sweepState) error {
	if len(next.Seen) == 0 && old.Last.IsZero() {
		return nil
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	return fsx.WriteAtomic(filepath.Join(root, sweepName), data, 0o600)
}

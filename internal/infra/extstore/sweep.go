package extstore

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

// sweepName guarda cuándo se vio caducada por primera vez cada entrada, con las
// reglas de la papelera de conversaciones (infra/trash).
const (
	sweepName = "sweep.json"
	maxSweep  = 4 << 20
)

type sweepState struct {
	Last time.Time            `json:"last"` // el último barrido
	Seen map[string]time.Time `json:"seen"`
}

// SweepExt borra lo que se vio caducado hace domain.TrashGrace o más y sigue
// estándolo: si el reloj retrocede (estaba adelantado), la cuenta empieza otra
// vez. Lo que no está como se guardó no caduca.
func (t Trash) SweepExt(ctx context.Context, now time.Time) (deleted, held int, err error) {
	root, err := t.root()
	if err != nil || !there(root) {
		return 0, 0, err
	}
	_, l, err := t.lock(ctx, t.wait())
	if err != nil {
		return 0, 0, err
	}
	defer l.Release()
	items, _, err := list(ctx, root)
	if err != nil {
		return 0, 0, err
	}
	old := readSweep(root)
	if now.Before(old.Last) {
		old.Seen = nil
	}
	next := sweepState{Last: now, Seen: map[string]time.Time{}}
	var errs []error
	for _, it := range items {
		dir := filepath.Join(root, it.ID)
		switch {
		case now.Before(it.Expires()):
		case it.Damaged:
			held++
		case !next.due(it.ID, old.Seen[it.ID], now):
		default:
			if err := discard(dir); err != nil {
				errs = append(errs, err)
				continue
			}
			deleted++
		}
	}
	return deleted, held, errors.Join(append(errs, writeSweep(root, old, next))...)
}

// due dice si una caducada ya se puede borrar: se vio caducada (seen) hace
// domain.TrashGrace o más. Si no, la apunta.
func (st *sweepState) due(id string, seen, now time.Time) bool {
	if seen.IsZero() || seen.After(now) {
		seen = now
	}
	if now.Sub(seen) >= domain.TrashGrace {
		return true
	}
	st.Seen[id] = seen
	return false
}

// readSweep da lo guardado; si no se puede leer, nada se ha visto caducado.
func readSweep(root string) sweepState {
	p := filepath.Join(root, sweepName)
	if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() || fi.Size() > maxSweep {
		return sweepState{}
	}
	var st sweepState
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

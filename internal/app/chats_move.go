package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// maxRetries es cuántas veces se repite si algo cambia justo al moverlo.
const maxRetries = 3

// moveAll mueve todas o ninguna. Antes vuelve a medirlas: con run.skip, la
// que cambió desde la vista previa se queda (y se dice); sin él, no se mueve
// ninguna.
func (c *Chats) moveAll(ctx context.Context, run trashRun, items []trashItem) ([]domain.TrashEntry, error) {
	moved := []domain.TrashEntry{}
	for tries := 0; len(items) > 0; tries++ {
		still, err := c.unchanged(ctx, run, items)
		if err != nil || len(still) == 0 {
			return moved, err
		}
		var late []trashItem // las que cambian a última hora
		out, err := c.d.Trash.Put(ctx, c.puts(still, &late)...)
		if err == nil {
			return out, nil
		}
		touchedNow := errors.Is(err, ErrChatTouched) && tries < maxRetries // la siguiente vuelta dice cuál
		if !run.skip || errors.Is(err, ErrTrashLeft) || !touchedNow && !errors.Is(err, errLate) {
			return nil, leftHint(err)
		}
		for _, it := range late {
			run.pv.keep(it, lateReason(err))
		}
		items = without(still, late)
	}
	return moved, nil
}

// leftHint dice cómo recuperar lo que quedó en la papelera al deshacer.
func leftHint(err error) error {
	if !errors.Is(err, ErrTrashLeft) {
		return err
	}
	return WithSteps(fmt.Errorf("%w («copysse session trash restore ID --partial» lo devuelve sin pisar nada)", err), err.Error())
}

// errLate marca que una conversación dejó de poder moverse justo antes.
var errLate = errors.New("dejó de poder moverse")

// lateError es por qué; es errLate.
type lateError struct{ error }

func (e lateError) Is(target error) bool { return target == errLate }
func (e lateError) Unwrap() error        { return e.error }

func lateReason(err error) error {
	var late lateError
	if errors.As(err, &late) {
		return late.error
	}
	return err
}

// puts prepara los movimientos. La comprobación de antes de mover apunta en
// late la que ya no se puede.
func (c *Chats) puts(items []trashItem, late *[]trashItem) []TrashPut {
	var out []TrashPut
	for _, it := range items {
		ch, at, first := it.row.Chat, c.now(), true
		out = append(out, TrashPut{Files: it.files, Seen: &it.seen,
			Entry: domain.TrashEntry{ID: domain.NewTrashID(at, c.d.Rand()), At: at.UTC(), Tool: ch.Tool, Account: it.row.Account.Name,
				Base: it.row.Account.Home, Chat: ch.ID, Title: ch.Label(), Cwd: ch.Cwd, LastUsed: ch.Used()},
			Check: func(ctx context.Context) error {
				err := c.stillFree(ctx, it)
				if err != nil && first {
					*late = append(*late, it)
					err = lateError{err}
				}
				first = false
				return err
			}})
	}
	return out
}

// unchanged vuelve a mirar qué le pertenece a cada una (también quién más usa
// sus planes) y deja fuera lo que ya no es lo que se enseñó. Se miran todas de
// una vez: cada llamada puede leer la cuenta entera.
func (c *Chats) unchanged(ctx context.Context, run trashRun, items []trashItem) ([]trashItem, error) {
	rows := make([]ChatRow, len(items))
	for i, it := range items {
		rows[i] = it.row
	}
	all, err := c.items(ctx, rows)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return c.unchangedApart(ctx, run, items, err)
	}
	now := map[chatKey]trashItem{}
	for _, it := range all {
		now[it.row.key()] = it
	}
	var out []trashItem
	for _, it := range items {
		n := now[it.row.key()]
		if n.seen.Same(it.seen) && slices.Equal(n.files.IDs, it.files.IDs) {
			out = append(out, n)
			continue
		}
		if !run.skip {
			return nil, touched(it.row)
		}
		run.pv.keep(it, touched(it.row))
	}
	return out, nil
}

// unchangedApart busca la que no se pudo mirar (err), partiendo por la
// mitad: las demás se siguen mirando juntas.
func (c *Chats) unchangedApart(ctx context.Context, run trashRun, items []trashItem, err error) ([]trashItem, error) {
	if len(items) > 1 {
		half := len(items) / 2
		first, err := c.unchanged(ctx, run, items[:half])
		if err != nil {
			return nil, err
		}
		second, err := c.unchanged(ctx, run, items[half:])
		return append(first, second...), err
	}
	if !run.skip {
		return nil, errors.Join(touched(items[0].row), err)
	}
	run.pv.keep(items[0], touched(items[0].row))
	return nil, nil
}

// keep pasa una de las que se iban a mover a las que se quedan.
func (pv *TrashPreview) keep(it trashItem, why error) {
	pv.Chats = slices.DeleteFunc(pv.Chats, func(r ChatRow) bool { return r.key() == it.row.key() })
	pv.Size -= it.row.Chat.Size
	pv.Kept = append(pv.Kept, KeptChat{Row: it.row, Err: why})
}

func without(items, drop []trashItem) []trashItem {
	return slices.DeleteFunc(slices.Clone(items), func(it trashItem) bool {
		return slices.ContainsFunc(drop, func(d trashItem) bool { return d.row.key() == it.row.key() })
	})
}

package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// TrashList es lo que hay en la papelera.
type TrashList struct {
	Entries  []domain.TrashEntry // la más reciente primero
	Size     int64
	Expired  int // caducadas que se acaban de borrar
	Warnings []domain.Warning
}

// Trash lista la papelera y borra lo caducado.
func (c *Chats) Trash(ctx context.Context) (*TrashList, error) {
	n, serr := c.sweep(ctx)
	entries, ws, err := c.d.Trash.List(ctx)
	if err != nil {
		return nil, err
	}
	out := &TrashList{Entries: entries, Size: trashSize(entries), Expired: n, Warnings: ws}
	if serr != nil {
		out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnPartial, Text: "no se pudo borrar lo caducado: " + serr.Error()})
	}
	return out, nil
}

func trashSize(es []domain.TrashEntry) int64 {
	var n int64
	for _, e := range es {
		n += e.Size
	}
	return n
}

// sweep borra las entradas caducadas y dice cuántas. Solo lo llaman las
// órdenes de la papelera, nunca otras.
func (c *Chats) sweep(ctx context.Context) (int, error) {
	entries, _, err := c.d.Trash.List(ctx)
	if err != nil {
		return 0, err
	}
	n, now := 0, c.now()
	var errs []error
	for _, e := range entries {
		if !e.Expired(now) {
			continue
		}
		if err := c.d.Trash.Delete(ctx, e.ID); err != nil {
			errs = append(errs, err)
		} else {
			n++
		}
	}
	return n, errors.Join(errs...)
}

// TrashRestored es una conversación que volvió de la papelera.
type TrashRestored struct {
	Entry    domain.TrashEntry
	Account  domain.Account
	Expired  int
	Warnings []domain.Warning
}

// Restore devuelve una conversación a su cuenta. ref es su id de papelera, el
// de la conversación o el principio de cualquiera de los dos. Nunca pisa
// nada: si el destino existe es ErrTrashConflict.
func (c *Chats) Restore(ctx context.Context, ref string) (*TrashRestored, error) {
	e, err := c.trashEntry(ctx, ref)
	if err != nil {
		return nil, err
	}
	acc, err := c.d.Accounts.Resolve(ctx, e.Tool, e.Account)
	if err != nil {
		return nil, fmt.Errorf("la cuenta de la que salió: %w", err)
	}
	done, err := c.d.Trash.Restore(context.WithoutCancel(ctx), e.ID, acc.Home)
	if err != nil {
		return nil, err
	}
	out := &TrashRestored{Entry: *done, Account: acc}
	if out.Expired, err = c.sweep(ctx); err != nil {
		out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnPartial, Text: "no se pudo borrar lo caducado: " + err.Error()})
	}
	return out, nil
}

// trashEntry busca una entrada de la papelera (código 2 si no hay o hay varias).
func (c *Chats) trashEntry(ctx context.Context, ref string) (*domain.TrashEntry, error) {
	entries, _, err := c.d.Trash.List(ctx)
	if err != nil {
		return nil, err
	}
	shown := text.Trunc(text.Sanitize(ref), 60)
	if len(ref) < minRef {
		return nil, usageError("«%s» no es un id de la papelera", shown)
	}
	var found []domain.TrashEntry
	for _, e := range entries {
		if e.ID == ref || e.Chat == ref {
			found = append(found, e)
		}
	}
	if len(found) == 0 {
		found = slices.DeleteFunc(entries, func(e domain.TrashEntry) bool {
			return !strings.HasPrefix(e.ID, ref) && !strings.HasPrefix(e.Chat, ref)
		})
	}
	switch len(found) {
	case 0:
		return nil, WithSteps(fmt.Errorf("%w: %s %w (mírala con «copysse session trash list»)", ErrUsage, shown, ErrTrashMissing),
			shown+" "+ErrTrashMissing.Error())
	case 1:
		return &found[0], nil
	}
	return nil, usageError("«%s» está %d veces en la papelera: usa el id de papelera entero", shown, len(found))
}

// EmptyTrashRequest es vaciar la papelera: todo o lo que lleva en ella al
// menos OlderThan.
type EmptyTrashRequest struct {
	OlderThan time.Duration
	DryRun    bool
}

// EmptyTrashPreview es lo que se va a borrar para siempre.
type EmptyTrashPreview struct {
	Entries  []domain.TrashEntry
	Size     int64
	Warnings []domain.Warning
	DryRun   bool
}

func (*EmptyTrashPreview) isPreview() {}

// EmptyTrashResult es lo borrado.
type EmptyTrashResult struct {
	Deleted []domain.TrashEntry
	Freed   int64
	Preview *EmptyTrashPreview
}

// EmptyTrash borra para siempre. Pide la confirmación de peligro
// trash_empty, y borra solo lo que se enseñó.
func (c *Chats) EmptyTrash(ctx context.Context, req EmptyTrashRequest, cf Confirmer) (*EmptyTrashResult, error) {
	if cf == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if req.OlderThan < 0 {
		return nil, usageError("antigüedad no válida")
	}
	entries, ws, err := c.d.Trash.List(ctx)
	if err != nil {
		return nil, err
	}
	now := c.now()
	entries = slices.DeleteFunc(entries, func(e domain.TrashEntry) bool {
		return req.OlderThan > 0 && now.Sub(e.At) < req.OlderThan
	})
	pv := &EmptyTrashPreview{Entries: entries, Size: trashSize(entries), Warnings: ws, DryRun: req.DryRun}
	res := &EmptyTrashResult{Deleted: []domain.TrashEntry{}, Preview: pv}
	if req.DryRun || len(entries) == 0 {
		return res, review(ctx, cf, pv)
	}
	n := len(entries)
	ask := domain.Confirmation{ID: domain.ConfirmTrashEmpty, Danger: true, Text: fmt.Sprintf("Se %s para siempre %s de la papelera (%s). "+
		"No se puede deshacer. ¿Borrar?", text.Plural(n, "borra", "borran"), text.Pluralf(n, "%d conversación", "%d conversaciones"),
		text.HumanSize(pv.Size))}
	if err := gateAsk(ctx, cf, pv, ask); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if err := c.d.Trash.Delete(ctx, e.ID); err != nil {
			return nil, fmt.Errorf("se borraron %d de %d: %w", len(res.Deleted), n, err)
		}
		res.Deleted, res.Freed = append(res.Deleted, e), res.Freed+e.Size
	}
	return res, nil
}

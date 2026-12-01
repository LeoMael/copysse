package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// TrashRequest son las conversaciones que se mueven a la papelera.
type TrashRequest struct {
	Refs   []ChatRef
	DryRun bool
}

// PruneRequest es limpiar por antigüedad: las que List daría con List, sin
// las que no se pueden mover. List.OlderThan es obligatorio.
type PruneRequest struct {
	List   ChatListRequest
	DryRun bool
}

// KeptChat es una conversación que la limpieza deja donde está.
type KeptChat struct {
	Row ChatRow
	Err error // por qué (ErrChatOpen, ErrChatHandedOff, ErrUnsupported)
}

// TrashPreview es lo que se va a mover a la papelera.
type TrashPreview struct {
	Chats    []ChatRow // Chat.Size es lo que ocupa todo lo suyo
	Kept     []KeptChat
	Size     int64
	Warnings []domain.Warning
	DryRun   bool
}

func (*TrashPreview) isPreview() {}

// TrashResult es lo movido a la papelera.
type TrashResult struct {
	Moved   []domain.TrashEntry
	Expired int // entradas caducadas que se borraron de paso
	Preview *TrashPreview
}

// trashItem es una conversación lista para moverse.
type trashItem struct {
	row   ChatRow
	files ChatFiles
}

// Remove mueve conversaciones a la papelera. Se rechaza entera si alguna no
// existe, es ambigua, está abierta o traspasada, o su herramienta no sabe
// borrarlas. Si una falla a mitad, las ya movidas vuelven a su sitio.
func (c *Chats) Remove(ctx context.Context, req TrashRequest, cf Confirmer) (*TrashResult, error) {
	if len(req.Refs) == 0 {
		return nil, usageError("elige al menos una conversación")
	}
	var rows []ChatRow
	for _, ref := range req.Refs {
		row, _, err := c.find(ctx, ref)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(rows, func(r ChatRow) bool { return r.key() == row.key() }) {
			rows = append(rows, *row)
		}
	}
	g, err := c.guard(ctx, rows...)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if err := g.removable(r); err != nil {
			return nil, err
		}
	}
	return c.trash(ctx, rows, &TrashPreview{DryRun: req.DryRun}, cf)
}

// Prune mueve a la papelera las conversaciones sin usar desde hace tiempo.
func (c *Chats) Prune(ctx context.Context, req PruneRequest, cf Confirmer) (*TrashResult, error) {
	if req.List.OlderThan <= 0 {
		return nil, usageError("di desde hace cuánto no se usan (por ejemplo 90d)")
	}
	list, err := c.List(ctx, req.List)
	if err != nil {
		return nil, err
	}
	g, err := c.guard(ctx, list.Rows...)
	if err != nil {
		return nil, err
	}
	pv := &TrashPreview{DryRun: req.DryRun, Warnings: list.Warnings}
	var rows []ChatRow
	for _, r := range list.Rows {
		if err := g.removable(r); err != nil {
			pv.Kept = append(pv.Kept, KeptChat{Row: r, Err: err})
			continue
		}
		rows = append(rows, r)
	}
	return c.trash(ctx, rows, pv, cf)
}

// trash pregunta y mueve rows (ya comprobadas).
func (c *Chats) trash(ctx context.Context, rows []ChatRow, pv *TrashPreview, cf Confirmer) (*TrashResult, error) {
	if cf == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	items, err := c.items(ctx, rows, pv)
	if err != nil {
		return nil, err
	}
	res := &TrashResult{Moved: []domain.TrashEntry{}, Preview: pv}
	if pv.DryRun || len(items) == 0 {
		return res, review(ctx, cf, pv)
	}
	if err := gateAsk(ctx, cf, pv, trashAsk(pv)); err != nil {
		return nil, err
	}
	if res.Moved, err = c.moveAll(ctx, items); err != nil {
		return nil, err
	}
	res.Expired, err = c.sweep(ctx)
	if err != nil {
		pv.Warnings = append(pv.Warnings, domain.Warning{Code: domain.WarnPartial, Text: "no se pudo borrar lo caducado de la papelera: " + err.Error()})
	}
	return res, nil
}

func trashAsk(pv *TrashPreview) domain.Confirmation {
	n := len(pv.Chats)
	return domain.Confirmation{ID: domain.ConfirmSessionRm, Text: fmt.Sprintf("Se %s a la papelera de copysse %s (%s), y se %s "+
		"restaurar durante %d días. ¿Seguir?", text.Plural(n, "mueve", "mueven"), text.Pluralf(n, "%d conversación", "%d conversaciones"),
		text.HumanSize(pv.Size), text.Plural(n, "puede", "pueden"), int(domain.TrashTTL/(24*time.Hour)))}
}

// items pregunta a cada herramienta qué le pertenece a cada conversación, lo
// mide y completa la vista previa.
func (c *Chats) items(ctx context.Context, rows []ChatRow, pv *TrashPreview) ([]trashItem, error) {
	var items []trashItem
	for _, group := range byAccount(rows) {
		owner, err := c.owner(group[0].Chat.Tool)
		if err != nil {
			return nil, err
		}
		chats := make([]domain.Chat, len(group))
		for i, r := range group {
			chats[i] = r.Chat
		}
		files, err := owner.ChatFiles(ctx, group[0].Account, chats)
		if err != nil {
			return nil, fmt.Errorf("ver qué archivos mover: %w", err)
		}
		for i, r := range group {
			found, err := c.d.Trash.Measure(ctx, r.Account.Home, files[i].Owned)
			if err != nil {
				return nil, err
			}
			r.Chat.Size = found.Size()
			pv.add(r, found.Skipped)
			items = append(items, trashItem{row: r, files: files[i]})
		}
	}
	ws, err := c.copyWarnings(ctx, rows)
	pv.Warnings = append(pv.Warnings, ws...)
	return items, err
}

func (pv *TrashPreview) add(r ChatRow, skipped []string) {
	pv.Chats, pv.Size = append(pv.Chats, r), pv.Size+r.Chat.Size
	for _, p := range skipped {
		pv.Warnings = append(pv.Warnings, domain.Warning{Code: domain.WarnLeftBehind,
			Text: "no se mueve " + p + " (está tras un enlace o no es un archivo normal)"})
	}
}

// byAccount agrupa las filas por herramienta y cuenta, sin cambiar su orden.
func byAccount(rows []ChatRow) [][]ChatRow {
	var out [][]ChatRow
	for _, r := range rows {
		i := slices.IndexFunc(out, func(g []ChatRow) bool {
			return g[0].Chat.Tool == r.Chat.Tool && g[0].Account.Name == r.Account.Name
		})
		if i < 0 {
			out = append(out, []ChatRow{r})
		} else {
			out[i] = append(out[i], r)
		}
	}
	return out
}

func (c *Chats) owner(tool domain.ToolID) (ChatOwner, error) {
	t, err := lookupTool(c.d.Tools, tool)
	if err != nil {
		return nil, err
	}
	o, ok := As[ChatOwner](t)
	if !ok {
		return nil, c.unsupported(tool, "borrar conversaciones")
	}
	return o, nil
}

// copyWarnings dice qué copias quedan: la del servidor no se toca, y si no
// se sabe de ninguna, es la única.
func (c *Chats) copyWarnings(ctx context.Context, rows []ChatRow) ([]domain.Warning, error) {
	only, kept, newer := 0, 0, 0
	for _, r := range rows {
		if r.Hub != nil {
			kept++
			if r.Hub.Status != SyncUpToDate {
				newer++
			}
			continue
		}
		other, err := c.elsewhere(ctx, r)
		if err != nil {
			return nil, err
		}
		if !other {
			only++
		}
	}
	var out []domain.Warning
	if only > 0 {
		out = append(out, domain.Warning{Code: domain.WarnOnlyCopy, Text: text.Pluralf(only, "de %d conversación no se sabe",
			"de %d conversaciones no se sabe") + " que haya otra copia: al vaciar la papelera se pierde para siempre"})
	}
	if kept > 0 {
		out = append(out, domain.Warning{Code: domain.WarnServerCopyKept, Text: text.Pluralf(kept, "%d conversación está también",
			"%d conversaciones están también") + " en tu servidor: esa copia no se toca"})
	}
	if newer > 0 {
		out = append(out, domain.Warning{Code: domain.WarnOnlyCopy, Text: text.Pluralf(newer, "%d conversación cambió aquí",
			"%d conversaciones cambiaron aquí") + " después de la última subida: lo nuevo no está en el servidor"})
	}
	return out, nil
}

// elsewhere dice si otra cuenta de la herramienta tiene la conversación.
func (c *Chats) elsewhere(ctx context.Context, r ChatRow) (bool, error) {
	scopes, err := c.scopes(ctx, Target{Tool: r.Chat.Tool})
	if err != nil {
		return false, err
	}
	for _, s := range scopes {
		if s.acc.Name == r.Account.Name {
			continue
		}
		if found, err := lookFor(ctx, s, r.Chat.ID); err == nil && len(found) > 0 {
			return true, nil
		}
	}
	return false, ctx.Err()
}

// moveAll mueve todas o ninguna.
func (c *Chats) moveAll(ctx context.Context, items []trashItem) ([]domain.TrashEntry, error) {
	var moved []domain.TrashEntry
	for _, it := range items {
		e, err := c.moveOne(ctx, it)
		if err != nil {
			return nil, errors.Join(err, c.putBack(moved))
		}
		moved = append(moved, *e)
	}
	return moved, nil
}

func (c *Chats) moveOne(ctx context.Context, it trashItem) (*domain.TrashEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ch, at := it.row.Chat, c.now()
	return c.d.Trash.Put(ctx, TrashPut{Files: it.files,
		Entry: domain.TrashEntry{ID: domain.NewTrashID(at, c.d.Rand()), At: at.UTC(), Tool: ch.Tool, Account: it.row.Account.Name,
			Base: it.row.Account.Home, Chat: ch.ID, Title: ch.Label(), Cwd: ch.Cwd, LastUsed: ch.Used()},
		Check: func(ctx context.Context) error { return c.stillFree(ctx, it) }})
}

// putBack devuelve lo ya movido cuando otra falla.
func (c *Chats) putBack(moved []domain.TrashEntry) error {
	var errs []error
	for _, e := range slices.Backward(moved) {
		if _, err := c.d.Trash.Restore(context.Background(), e.ID, e.Base); err != nil {
			errs = append(errs, fmt.Errorf("%s sigue en la papelera: %w", e.ID, err))
		}
	}
	return errors.Join(errs...)
}

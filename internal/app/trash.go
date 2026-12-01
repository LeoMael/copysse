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
	Expired  int // pasaron su fecha: las borrará un próximo rm o prune, o abrir la app
	Broken   []domain.TrashBroken
	Warnings []domain.Warning
}

// Trash lista la papelera. Nunca borra.
func (c *Chats) Trash(ctx context.Context) (*TrashList, error) {
	entries, _, err := c.d.Trash.List(ctx) // sus avisos son lo mismo que Broken
	if err != nil {
		return nil, err
	}
	broken, err := c.d.Trash.Broken(ctx)
	if err != nil {
		return nil, err
	}
	out := &TrashList{Entries: entries, Size: trashSize(entries), Broken: broken, Warnings: brokenWarning(broken)}
	held, now := 0, c.now()
	for _, e := range entries {
		switch {
		case !e.Expired(now):
		case e.State() == domain.TrashOK:
			out.Expired++
		default:
			held++
		}
	}
	out.Warnings = append(out.Warnings, heldWarning(held)...)
	return out, nil
}

// heldWarning avisa de las que pasaron su fecha y no se borran solas.
func heldWarning(n int) []domain.Warning {
	if n == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnTrashHeld, Text: text.Pluralf(n, "%d conversación de la papelera ya caducó pero está incompleta "+
		"o en su sitio hay otra cosa: no se borra sola", "%d conversaciones de la papelera ya caducaron pero están incompletas o en su sitio hay "+
		"otra cosa: no se borran solas")}}
}

// brokenWarning dice dónde está y cómo se quita lo que no se puede leer.
func brokenWarning(bs []domain.TrashBroken) []domain.Warning {
	if len(bs) == 0 {
		return nil
	}
	var paths []string
	for _, b := range bs {
		paths = append(paths, text.Sanitize(b.Path))
	}
	return []domain.Warning{{Code: domain.WarnTrashHeld, Text: text.Pluralf(len(bs), "%d entrada de la papelera no se puede leer",
		"%d entradas de la papelera no se pueden leer") + ": ni se restauran ni caducan; mira si queda algo tuyo en " + strings.Join(paths, ", ") +
		" y, si no, se borran al vaciar la papelera"}}
}

// SweepTrash borra lo que ya caducó (al abrir la app), con las salvaguardas de
// siempre: el candado, la gracia de un día y nada incompleto.
func (c *Chats) SweepTrash(ctx context.Context) (int, error) {
	sw, err := c.d.Trash.Sweep(ctx, c.now())
	return sw.Deleted, err
}

func trashSize(es []domain.TrashEntry) int64 {
	var n int64
	for _, e := range es {
		n += e.Size
	}
	return n
}

// TrashRestored es una conversación que volvió de la papelera.
type TrashRestored struct {
	Entry    domain.TrashEntry
	Account  domain.Account
	Aside    []string // lo que chocaba y quedó al lado, con otro nombre
	Warnings []domain.Warning
}

// RestoreRequest es qué se restaura. Ref es su id de papelera, el de la
// conversación o el principio de cualquiera de los dos. Con Partial se
// devuelve lo que falta y lo que choca queda al lado, con otro nombre.
type RestoreRequest struct {
	Ref     string
	Partial bool
}

// Restore devuelve una conversación a su cuenta. Nunca pisa nada: si en el
// destino hay otra cosa es ErrTrashConflict (salvo con Partial).
func (c *Chats) Restore(ctx context.Context, req RestoreRequest) (*TrashRestored, error) {
	e, err := c.trashEntry(ctx, req.Ref)
	if err != nil {
		return nil, err
	}
	acc, err := c.d.Accounts.Resolve(ctx, e.Tool, e.Account)
	if err != nil {
		return nil, fmt.Errorf("la cuenta de la que salió: %w", err)
	}
	if err := c.ownPaths(*e); err != nil {
		return nil, err
	}
	done, err := c.d.Trash.Restore(context.WithoutCancel(ctx), e.ID, acc.Home, req.Partial)
	if errors.Is(err, ErrTrashConflict) && !req.Partial {
		return nil, WithSteps(fmt.Errorf("%w (con --partial se devuelve lo demás y lo que choca queda al lado, con otro nombre)", err),
			err.Error())
	}
	if err != nil {
		return nil, err
	}
	out := &TrashRestored{Entry: done.Entry, Account: acc, Aside: done.Aside}
	for _, p := range done.Entry.Check.Missing {
		out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnPartial, Text: "no estaba en la papelera ni en la cuenta: " + p})
	}
	if done.Left {
		out.Warnings = append(out.Warnings, domain.Warning{Code: domain.WarnPartial,
			Text: "en la papelera queda algo que no se reconoce y no se ha borrado: " + done.Dir})
	}
	return out, nil
}

// ownPaths exige que todo lo que nombra e tenga la forma de lo que su
// herramienta da como propio de una conversación (el manifiesto pudo
// cambiarlo otro programa).
func (c *Chats) ownPaths(e domain.TrashEntry) error {
	owner, err := c.owner(e.Tool)
	if err != nil {
		return err
	}
	bad := func(p string) error {
		return fmt.Errorf("%s nombra %s, que no es de una conversación: no se restaura", e.ID, text.Sanitize(p))
	}
	for _, f := range e.Files {
		if !owner.OwnsPath(f.Path, false) {
			return bad(f.Path)
		}
	}
	for _, l := range e.Lines {
		if !owner.OwnsPath(l.Path, true) {
			return bad(l.Path)
		}
	}
	return nil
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
	Broken   []domain.TrashBroken // las que no se pueden leer
	Size     int64
	Warnings []domain.Warning
	DryRun   bool
}

func (*EmptyTrashPreview) isPreview() {}

// EmptyTrashResult es lo borrado.
type EmptyTrashResult struct {
	Deleted []domain.TrashEntry
	Broken  []domain.TrashBroken // borradas sin poder leerlas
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
	pv, err := c.emptyPreview(ctx, req)
	if err != nil {
		return nil, err
	}
	res := &EmptyTrashResult{Deleted: []domain.TrashEntry{}, Preview: pv}
	if req.DryRun || len(pv.Entries)+len(pv.Broken) == 0 {
		return res, review(ctx, cf, pv)
	}
	ask := domain.Confirmation{ID: domain.ConfirmTrashEmpty, Danger: true, Text: emptyAsk(len(pv.Entries), "%d conversación", "%d conversaciones",
		len(pv.Broken), pv.Size)}
	if err := gateAsk(ctx, cf, pv, ask); err != nil {
		return nil, err
	}
	for _, e := range pv.Entries {
		if err := c.d.Trash.Delete(ctx, e.ID); err != nil {
			return nil, fmt.Errorf("se borraron %d de %d: %w", len(res.Deleted), len(pv.Entries), err)
		}
		res.Deleted, res.Freed = append(res.Deleted, e), res.Freed+e.Size
	}
	for _, b := range pv.Broken {
		if err := c.d.Trash.Delete(ctx, b.ID); err != nil {
			return nil, err
		}
		res.Broken, res.Freed = append(res.Broken, b), res.Freed+b.Size
	}
	return res, nil
}

// emptyPreview es lo que borraría EmptyTrash.
func (c *Chats) emptyPreview(ctx context.Context, req EmptyTrashRequest) (*EmptyTrashPreview, error) {
	entries, _, err := c.d.Trash.List(ctx)
	if err != nil {
		return nil, err
	}
	broken, err := c.d.Trash.Broken(ctx)
	if err != nil {
		return nil, err
	}
	now := c.now()
	entries = slices.DeleteFunc(entries, func(e domain.TrashEntry) bool {
		return req.OlderThan > 0 && (e.Since().IsZero() || now.Sub(e.Since()) < req.OlderThan)
	})
	broken = oldBroken(broken, now, req.OlderThan)
	return &EmptyTrashPreview{Entries: entries, Broken: broken, Size: trashSize(entries) + brokenSize(broken), DryRun: req.DryRun}, nil
}

// oldBroken son las que llevan en la papelera al menos older (0 = todas).
func oldBroken(bs []domain.TrashBroken, now time.Time, older time.Duration) []domain.TrashBroken {
	return slices.DeleteFunc(bs, func(b domain.TrashBroken) bool {
		return older > 0 && (b.Since().IsZero() || now.Sub(b.Since()) < older)
	})
}

func brokenSize(bs []domain.TrashBroken) int64 {
	var n int64
	for _, b := range bs {
		n += b.Size
	}
	return n
}

// emptyAsk es la pregunta de vaciar una papelera.
func emptyAsk(n int, one, many string, broken int, size int64) string {
	var what []string
	if n > 0 {
		what = append(what, text.Pluralf(n, one, many))
	}
	if broken > 0 {
		what = append(what, text.Pluralf(broken, "%d entrada que no se puede leer", "%d entradas que no se pueden leer"))
	}
	return fmt.Sprintf("Se %s para siempre %s de la papelera (%s). No se puede deshacer. ¿Borrar?", text.Plural(n+broken, "borra", "borran"),
		strings.Join(what, " y "), text.HumanSize(size))
}

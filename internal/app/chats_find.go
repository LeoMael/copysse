package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// find busca una conversación, con su estado. Ninguna o varias es un error
// de uso (código 2).
func (c *Chats) find(ctx context.Context, ref ChatRef) (*ChatRow, []domain.Warning, error) {
	ref, err := c.parseRef(ref)
	if err != nil {
		return nil, nil, err
	}
	scopes, err := c.scopes(ctx, Target{Tool: ref.Tool, Account: ref.Account})
	if err != nil {
		return nil, nil, err
	}
	rows, errs := c.matches(ctx, scopes, ref.ID)
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	shown := text.Sanitize(ref.ID)
	switch {
	case len(rows) == 1:
	case len(rows) > 1:
		return nil, nil, usageHint("«"+shown+"» puede ser más de una conversación ("+text.Sanitize(places(rows))+")",
			": usa el id completo, --account o -t")
	case len(errs) > 0:
		return nil, nil, fmt.Errorf("buscar la conversación %s: %w", shown, errors.Join(errs...))
	default:
		return nil, nil, usageHint("no hay ninguna conversación "+shown+" en este equipo", " (míralas con «copysse session list»)")
	}
	one := &ChatList{Rows: rows}
	ws := c.annotate(ctx, scopes, one)
	return &one.Rows[0], ws, ctx.Err()
}

// parseRef separa «herramienta:id» y exige un id con sentido.
func (c *Chats) parseRef(ref ChatRef) (ChatRef, error) {
	if tool, id, ok := strings.Cut(ref.ID, ":"); ok {
		if _, known := c.d.Tools.Get(domain.ToolID(tool)); known && (ref.Tool == "" || string(ref.Tool) == tool) {
			ref.Tool, ref.ID = domain.ToolID(tool), id
		}
	}
	if len(ref.ID) < minRef || len(ref.ID) > 200 {
		return ref, usageError("«%s» no es un id: usa el id o sus %d primeros caracteres como poco", text.Trunc(text.Sanitize(ref.ID), 60), minRef)
	}
	return ref, nil
}

// matches son las conversaciones de scopes que se llaman o empiezan por id;
// si alguna se llama así, solo esas.
func (c *Chats) matches(ctx context.Context, scopes []chatScope, id string) ([]ChatRow, []error) {
	var rows []ChatRow
	var errs []error
	for _, s := range scopes {
		chats, err := lookFor(ctx, s, id)
		if err != nil {
			if !absent(ctx, s.tool) {
				errs = append(errs, err)
			}
			continue
		}
		rows = append(rows, newRows(s, chats)...)
	}
	exact := slices.DeleteFunc(slices.Clone(rows), func(r ChatRow) bool { return !strings.EqualFold(r.Chat.ID, id) })
	if len(exact) > 0 {
		return exact, errs
	}
	return rows, errs
}

// lookFor busca id en una cuenta.
func lookFor(ctx context.Context, s chatScope, id string) ([]domain.Chat, error) {
	if cat, ok := As[ChatCatalog](s.tool); ok {
		return cat.FindChats(ctx, s.acc, id)
	}
	cat, _ := As[SessionCatalog](s.tool)
	found, err := cat.FindSession(ctx, s.acc, id)
	return plainChats(found), err
}

func places(rows []ChatRow) string {
	var out []string
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%s %s en la cuenta %s", r.Chat.Tool, shortID(r.Chat.ID), r.Account.Name))
	}
	if len(out) > 4 {
		out = append(out[:4], "…")
	}
	return strings.Join(out, ", ")
}

// ChatDetail es una conversación con todo lo que se sabe de ella.
type ChatDetail struct {
	Row ChatRow
	// Files es lo que le pertenece (nil si la herramienta no lo dice) y
	// Skipped, lo que no se toca por estar tras un enlace.
	Files    []OwnedFile
	Skipped  []string
	Warnings []domain.Warning
}

// Info da los datos exactos de una conversación: lee su registro entero.
func (c *Chats) Info(ctx context.Context, ref ChatRef) (*ChatDetail, error) {
	row, ws, err := c.find(ctx, ref)
	if err != nil {
		return nil, err
	}
	t, err := lookupTool(c.d.Tools, row.Chat.Tool)
	if err != nil {
		return nil, err
	}
	out := &ChatDetail{Row: *row, Warnings: ws}
	if in, ok := As[ChatInspector](t); ok {
		if out.Row.Chat, err = in.InspectChat(ctx, row.Account, row.Chat); err != nil {
			return nil, err
		}
		out.Row.Chat.Tool = t.ID()
	}
	owner, ok := As[ChatOwner](t)
	if !ok {
		return out, nil
	}
	files, err := owner.ChatFiles(ctx, row.Account, []domain.Chat{row.Chat})
	if err != nil {
		return nil, err
	}
	found, err := c.d.Trash.Measure(ctx, row.Account.Home, files[0].Owned)
	if err != nil {
		return nil, err
	}
	out.Files, out.Skipped, out.Row.Chat.Size = found.Files, found.Skipped, found.Size()
	return out, nil
}

// DefaultPage es cuántos mensajes da Show si no se dice.
const DefaultPage = 200

// ChatTranscript es una página de una conversación.
type ChatTranscript struct {
	Row      ChatRow
	Page     domain.Transcript
	Warnings []domain.Warning
}

// Show lee los mensajes de una conversación, por páginas. El texto no es
// confiable: quien lo muestre en una terminal o una ventana lo sanea.
func (c *Chats) Show(ctx context.Context, ref ChatRef, p TranscriptPage) (*ChatTranscript, error) {
	row, ws, err := c.find(ctx, ref)
	if err != nil {
		return nil, err
	}
	t, err := lookupTool(c.d.Tools, row.Chat.Tool)
	if err != nil {
		return nil, err
	}
	rd, ok := As[TranscriptReader](t)
	if !ok {
		return nil, c.unsupported(t.ID(), "leer el chat")
	}
	if p.Limit < 0 {
		return nil, usageError("el número de mensajes no puede ser negativo")
	}
	if p.Limit == 0 {
		p.Limit = DefaultPage
	}
	page, err := rd.ReadTranscript(ctx, row.Account, row.Chat, p)
	if err != nil {
		return nil, err
	}
	return &ChatTranscript{Row: *row, Page: *page, Warnings: ws}, nil
}

package app

import (
	"context"
	"slices"

	"copysse/internal/domain"
)

// WorkspaceLine es un workspace visto desde este equipo.
type WorkspaceLine struct {
	domain.WorkspaceInfo
	// Open: se puede leer aquí (sin cifrar, o con su llave en este equipo).
	Open bool
	// PlainOK: aquí ya se aceptó subir a él sin cifrar.
	PlainOK bool
	// Downgraded: este equipo lo vio con frase y ahora sale sin cifrar. No se usa.
	Downgraded bool
	// Con Items: lo que hay dentro (nil si no se miró o no se pudo leer; Err
	// dice por qué).
	Chats, Skills *int
	Deliveries    []DeliveryLine
	Err           error
}

// WorkspaceListRequest es `space ls`.
type WorkspaceListRequest struct {
	Server string
	Items  bool // contar lo de dentro de los que se pueden leer
}

// WorkspaceListResult es lo que hay en el servidor, sin abrir nada.
type WorkspaceListResult struct {
	Server     domain.Server
	Last       string // el último usado aquí ("" = ninguno)
	Workspaces []WorkspaceLine
	Loose      domain.LooseInfo
}

// List dice qué workspaces hay y cuáles están abiertos en este equipo.
func (w *Workspaces) List(ctx context.Context, req WorkspaceListRequest) (*WorkspaceListResult, error) {
	h := w.d.Hub
	srv, err := resolveFor(ctx, h.d.Servers, req.Server, "")
	if err != nil {
		return nil, err
	}
	list, loose, err := h.listSpaces(ctx, srv)
	if err != nil {
		return nil, err
	}
	memo, err := h.d.Memo.LoadMemo(ctx, srv.Name)
	if err != nil {
		return nil, err
	}
	keys, err := h.d.Keys.KnownSpaces(ctx, srv.Name)
	if err != nil {
		return nil, err
	}
	out := &WorkspaceListResult{Server: srv, Last: memo.Last}
	if loose != nil {
		out.Loose = *loose
	}
	if out.Last == "" && slices.Contains(keys, domain.PersonalSpace) {
		out.Last = domain.PersonalSpace
	}
	for _, info := range list {
		l := workspaceLine(srv, info, memo.Known[info.Name], slices.Contains(keys, info.Name))
		if req.Items && l.Open {
			w.count(ctx, srv, &l)
		}
		out.Workspaces = append(out.Workspaces, l)
	}
	return out, ctx.Err()
}

// workspaceLine junta lo que dice el servidor con lo que se sabe aquí.
func workspaceLine(srv domain.Server, info domain.WorkspaceInfo, seen domain.WorkspaceSeen, hasKey bool) WorkspaceLine {
	l := WorkspaceLine{WorkspaceInfo: info, PlainOK: seen.PlainOK && !info.Encrypted, Open: hasKey || !info.Encrypted}
	if !info.Encrypted && (seen.Encrypted || hasKey) {
		l.Downgraded, l.Open, l.Err = true, false, spaceDowngrade(srv, info.Name)
	}
	return l
}

// count mira dentro de un workspace.
func (w *Workspaces) count(ctx context.Context, srv domain.Server, l *WorkspaceLine) {
	h, tg := w.d.Hub, HubTarget{Server: srv.Name, Workspace: l.Name}
	v, err := h.open(ctx, tg)
	if err != nil {
		l.Err = err
		return
	}
	chats, exts := 0, v.index.Exts
	for _, ch := range v.index.Chats {
		if ch.Head() != nil {
			chats++
		}
	}
	l.Chats, l.Deliveries = &chats, h.deliveryLines(v)
	if extSpaceOf(v.space) != v.space {
		x, err := h.openExts(ctx, tg)
		if err != nil {
			l.Err = err
			return
		}
		exts = x.index.Exts
	}
	skills := len(exts)
	l.Skills = &skills
}

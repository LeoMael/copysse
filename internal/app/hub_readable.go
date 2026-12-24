package app

import (
	"context"

	"copysse/internal/domain"
)

// spacePlace es un sitio del servidor donde hay cosas guardadas, y cómo se lee.
type spacePlace struct {
	srv domain.Server
	tg  HubTarget
	// locked: va con frase y no está abierto aquí.
	locked bool
}

func workspacePlace(srv domain.Server, name string, locked bool) spacePlace {
	return spacePlace{srv: srv, tg: HubTarget{Server: srv.Name, Workspace: name}, locked: locked}
}

// places son los workspaces de un servidor propio (o el grupo, en el de un
// grupo). Los que van con frase y no se abrieron aquí salen con locked. No
// cambia cuál es el último usado.
func (h *Hub) places(ctx context.Context, srv domain.Server) ([]spacePlace, error) {
	if srv.Team != "" {
		return []spacePlace{{srv: srv, tg: HubTarget{Server: srv.Name, Space: srv.Team}}}, nil
	}
	if h.d.Spaces == nil || h.d.Memo == nil {
		return []spacePlace{workspacePlace(srv, domain.PersonalSpace, false)}, nil
	}
	list, _, err := h.listSpaces(ctx, srv)
	if err != nil {
		return nil, err
	}
	keys, err := h.d.Keys.KnownSpaces(ctx, srv.Name)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, k := range keys {
		have[k] = true
	}
	out := make([]spacePlace, 0, len(list))
	for _, w := range list {
		out = append(out, workspacePlace(srv, w.Name, w.Encrypted && !have[w.Name]))
		delete(have, w.Name)
	}
	for _, k := range keys { // abierto aquí y ya no está allí: que se diga
		if have[k] {
			out = append(out, workspacePlace(srv, k, false))
		}
	}
	return out, nil
}

// openWith abre el espacio de tg. Si no se nombró un workspace y has dice que lo
// que se busca no está en el último usado, lo busca en los demás que se pueden
// leer aquí; si no está en ninguno, queda el último usado.
func (h *Hub) openWith(ctx context.Context, tg HubTarget, has func(*domain.HubIndex) bool) (*view, error) {
	first, err := h.open(ctx, tg)
	if tg.Workspace != "" || teamOf(tg) != "" || (err == nil && has(first.index)) {
		return first, err
	}
	srv, serr := resolveFor(ctx, h.d.Servers, tg.Server, "")
	if serr != nil {
		return nil, serr
	}
	if v := h.searchPlaces(ctx, srv, has); v != nil {
		return v, nil
	}
	return first, err
}

// searchPlaces es el primer workspace legible en el que has (nil si ninguno).
func (h *Hub) searchPlaces(ctx context.Context, srv domain.Server, has func(*domain.HubIndex) bool) *view {
	ps, err := h.places(ctx, srv)
	if err != nil {
		return nil
	}
	for _, p := range ps {
		if p.locked {
			continue
		}
		if v, err := h.open(ctx, p.tg); err == nil && has(v.index) {
			return v
		}
	}
	return nil
}

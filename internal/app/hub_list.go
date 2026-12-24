package app

import "context"

// ListOnly limita lo que enseña List.
type ListOnly string

// Filtros de `pull --list`.
const (
	ListAll    ListOnly = ""       // lo del servidor y lo que solo está aquí
	ListRemote ListOnly = "remote" // solo lo que está de verdad en el servidor
	ListLocal  ListOnly = "local"  // solo lo que falta subir
)

// HubListResult es `pull --list`: cada chat del servidor y de este equipo
// con su estado, sin bajar nada.
type HubListResult struct {
	Server string
	Space  string
	Team   bool
	Plain  bool // el workspace va sin cifrar
	Rev    int
	Only   ListOnly
	Chats  []HubChatLine
}

// List compara el servidor con este equipo para la misma selección que
// Pull (y, sin ids, también lo que solo está aquí). Solo lee el índice.
func (h *Hub) List(ctx context.Context, req PullRequest) (*HubListResult, error) {
	v, err := h.openUsed(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	items, err := h.pullItems(ctx, v, req)
	if err != nil {
		return nil, err
	}
	res := &HubListResult{Server: v.srv.Name, Space: v.space, Team: v.team, Plain: v.plain, Rev: v.head.Rev, Only: req.Only}
	for _, it := range items {
		if req.Only != ListLocal || uploads(it.status) {
			res.Chats = append(res.Chats, chatLine(it.chat, it.status))
		}
	}
	if req.Only == ListLocal || (req.Only == ListAll && len(req.IDs) == 0) {
		local, err := h.localOnly(ctx, v, req)
		if err != nil {
			return nil, err
		}
		res.Chats = append(res.Chats, local...)
	}
	h.redactLines(v, res.Chats)
	return res, h.saveState(ctx, v)
}

// localOnly son los chats de la selección que no están en el servidor.
func (h *Hub) localOnly(ctx context.Context, v *view, req PullRequest) ([]HubChatLine, error) {
	sel, err := h.selection(ctx, req.Local, req.IDs, req.All, req.ProjectDir)
	if err != nil {
		return nil, err
	}
	chats, err := h.localChats(ctx, sel)
	if err != nil {
		return nil, err
	}
	var out []HubChatLine
	for _, lc := range chats {
		if v.index.Chats[lc.key()] != nil {
			continue
		}
		st, err := h.stat(lc)
		if err != nil {
			return nil, err
		}
		out = append(out, localLine(pushItem{lc: lc, stat: st, status: SyncLocalOnly}))
	}
	return out, nil
}

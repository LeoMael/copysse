package app

import "context"

// HubListResult es `pull --list`: cada chat del servidor y de este equipo
// con su estado, sin bajar nada.
type HubListResult struct {
	Server string
	Space  string
	Rev    int
	Chats  []HubChatLine
}

// List compara el servidor con este equipo para la misma selección que
// Pull (y, sin ids, también lo que solo está aquí). Solo lee el índice.
func (h *Hub) List(ctx context.Context, req PullRequest) (*HubListResult, error) {
	v, err := h.open(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	items, err := h.pullItems(ctx, v, req)
	if err != nil {
		return nil, err
	}
	res := &HubListResult{Server: v.srv.Name, Space: v.space, Rev: v.head.Rev}
	for _, it := range items {
		res.Chats = append(res.Chats, chatLine(it.chat, it.status))
	}
	defer func() { h.redactLines(v, res.Chats) }()
	if len(req.IDs) > 0 {
		return res, h.saveState(ctx, v)
	}
	sel, err := h.selection(ctx, req.Local, nil, req.All, req.ProjectDir)
	if err != nil {
		return nil, err
	}
	chats, err := h.localChats(ctx, sel)
	if err != nil {
		return nil, err
	}
	for _, lc := range chats {
		if v.index.Chats[lc.key()] != nil {
			continue
		}
		st, err := h.stat(lc)
		if err != nil {
			return nil, err
		}
		res.Chats = append(res.Chats, localLine(pushItem{lc: lc, stat: st, status: SyncLocalOnly}))
	}
	return res, h.saveState(ctx, v)
}

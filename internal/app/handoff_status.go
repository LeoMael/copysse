package app

import (
	"context"

	"copysse/internal/domain"
)

// HandoffStatusRequest es `copysse handoff status`.
type HandoffStatusRequest struct {
	Server     string
	ProjectDir string // "" = todos (con All también)
	All        bool
}

// HandoffLine es un traspaso en marcha con lo que dice el servidor.
type HandoffLine struct {
	Record domain.HandoffRecord
	Live   domain.HandoffLive
	Attach []string
	Err    string // no se pudo preguntar al servidor
}

// Status pregunta al servidor, con una llamada ssh por servidor, por cada
// traspaso guardado aquí (§5.6).
func (h *Handoff) Status(ctx context.Context, req HandoffStatusRequest) ([]HandoffLine, error) {
	recs, err := h.selectRecords(ctx, req)
	if err != nil {
		return nil, err
	}
	byServer := map[string][]domain.HandoffRecord{}
	var order []string
	for _, r := range recs {
		if byServer[r.Server] == nil {
			order = append(order, r.Server)
		}
		byServer[r.Server] = append(byServer[r.Server], r)
	}
	out := []HandoffLine{}
	for _, name := range order {
		out = append(out, h.serverStatus(ctx, name, byServer[name])...)
	}
	return out, nil
}

func (h *Handoff) selectRecords(ctx context.Context, req HandoffStatusRequest) ([]domain.HandoffRecord, error) {
	list, err := h.d.Records.List(ctx)
	if err != nil {
		return nil, err
	}
	root := ""
	if req.ProjectDir != "" && !req.All {
		if _, root, err = h.projectRoot(ctx, req.ProjectDir); err != nil {
			return nil, err
		}
	}
	var out []domain.HandoffRecord
	for _, r := range list {
		if (req.Server == "" || r.Server == req.Server) && (root == "" || r.Root == root) {
			out = append(out, r)
		}
	}
	return out, nil
}

// serverStatus pregunta por los traspasos de un servidor.
func (h *Handoff) serverStatus(ctx context.Context, name string, recs []domain.HandoffRecord) []HandoffLine {
	out := make([]HandoffLine, len(recs))
	ids := make([]string, len(recs))
	for i, r := range recs {
		out[i] = HandoffLine{Record: r, Live: domain.HandoffLive{ID: r.ID, State: domain.HandoffMissing}}
		ids[i] = r.ID
	}
	srv, err := h.server(ctx, name)
	if err != nil {
		return withErr(out, err)
	}
	live, err := h.d.Link.States(ctx, srv, recs[0].Bin, ids)
	if err != nil {
		return withErr(out, err)
	}
	for i := range out {
		out[i].Attach = h.d.Link.Attach(srv, out[i].Record.Tmux)
		for _, l := range live {
			if l.ID == out[i].Record.ID {
				out[i].Live = l
			}
		}
	}
	return out
}

func withErr(ls []HandoffLine, err error) []HandoffLine {
	for i := range ls {
		ls[i].Err = err.Error()
	}
	return ls
}

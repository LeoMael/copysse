package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"copysse/internal/domain"
)

// Motivos por los que no se pudo mirar todo lo que hay abierto en el servidor
// (ServerSessionsResult.Missing).
const (
	MissingCopysse = "no_copysse"
	OldCopysse     = "old_copysse"
)

// ServerSessionsDeps son las dependencias de ServerSessions; todas
// obligatorias.
type ServerSessionsDeps struct {
	Handoff *Handoff // los traspasos de este equipo, el servidor y la sonda
	Remote  RemoteSessions
}

// ServerSessions enseña lo que hay abierto en el servidor (los traspasos, de
// cualquier equipo, y las conversaciones y agentes abiertos por el usuario
// ssh), entra, lo para o lo manda a la papelera de allí. Nunca por la puerta
// de un grupo. Se construye con NewServerSessions.
type ServerSessions struct{ d ServerSessionsDeps }

// NewServerSessions valida las dependencias.
func NewServerSessions(d ServerSessionsDeps) (*ServerSessions, error) {
	if err := requireDeps("ServerSessions", has("Handoff", d.Handoff != nil), has("Remote", d.Remote != nil)); err != nil {
		return nil, err
	}
	return &ServerSessions{d: d}, nil
}

// ServerSessionsRequest es `server sessions`.
type ServerSessionsRequest struct {
	Server string
	All    bool // también las conversaciones cerradas
}

// RemoteHandoff es un traspaso del servidor.
type RemoteHandoff struct {
	domain.HandoffThere
	// Record es el de este equipo (nil = lo pasó otro: solo se trae desde él).
	Record *domain.HandoffRecord
	Attach []string // nil si no está en tmux
	Err    string   // no se pudo mirar
}

// Here: lo pasó este equipo.
func (h RemoteHandoff) Here() bool { return h.Record != nil }

// ServerSessionsResult es lo que hay abierto en el servidor. Lo que no se pudo
// mirar lleva su error y lo demás se enseña igual.
type ServerSessionsResult struct {
	Server    domain.Server
	Copysse   CopysseThere
	Missing   string // "" | MissingCopysse | OldCopysse: conviene instalarlo o actualizarlo
	Handoffs  []RemoteHandoff
	Sessions  []RemoteChat
	Processes []domain.RemoteProc // agentes sin conversación conocida ni traspaso
	Truncated bool
	// HandoffsErr y SessionsErr: no se pudo mirar esa parte.
	HandoffsErr, SessionsErr error
}

// RemoteChat es una conversación del servidor; Handoff, el traspaso del que es.
type RemoteChat struct {
	domain.RemoteSession
	Handoff string
}

// place es el servidor y el copysse de allí.
type place struct {
	srv   domain.Server
	bin   string // "" = no hay copysse allí
	there CopysseThere
}

// place resuelve el servidor (nunca el de un grupo) y lo sondea.
func (x *ServerSessions) place(ctx context.Context, name string) (*place, error) {
	h := x.d.Handoff
	srv, err := h.server(ctx, name)
	if err != nil {
		return nil, err
	}
	f, err := h.d.Prober.Probe(ctx, srv)
	if err != nil {
		return nil, err
	}
	if f.Gate {
		return nil, usageError("%s entra por la puerta de un grupo: allí no se miran las sesiones", srv.Name)
	}
	p := &place{srv: srv, there: copysseThere(f, h.d.Version)}
	if srv.Bin != "" || f.CopyssePath != "" {
		p.bin = remoteBin(srv, f)
	}
	return p, nil
}

// List mira lo que hay abierto. Solo lee.
func (x *ServerSessions) List(ctx context.Context, req ServerSessionsRequest) (*ServerSessionsResult, error) {
	p, err := x.place(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	return x.list(ctx, p, req.All)
}

func (x *ServerSessions) list(ctx context.Context, p *place, all bool) (*ServerSessionsResult, error) {
	res := &ServerSessionsResult{Server: p.srv, Copysse: p.there}
	recs, err := x.records(ctx, p.srv)
	if err != nil {
		return nil, err
	}
	if p.bin == "" {
		res.Missing = MissingCopysse
		res.Handoffs = onlyRecords(recs)
		return res, nil
	}
	var there domain.RemoteThere
	res.Handoffs, there, res.HandoffsErr = x.handoffs(ctx, p, recs)
	res.Truncated = there.Truncated
	open, err := x.d.Remote.Sessions(ctx, p.srv, p.bin, all)
	if err != nil {
		res.SessionsErr = err
	} else {
		confirmProcs(open, there)
		res.Truncated = res.Truncated || open.Truncated
		res.Sessions, res.Processes = splitOpen(open, res.Handoffs)
	}
	for _, e := range []error{res.HandoffsErr, res.SessionsErr} {
		if errors.Is(e, ErrRemoteOld) {
			res.Missing = OldCopysse
		}
	}
	return res, ctx.Err()
}

// records son los traspasos de este equipo en el servidor, por id.
func (x *ServerSessions) records(ctx context.Context, srv domain.Server) (map[string]domain.HandoffRecord, error) {
	list, err := x.d.Handoff.d.Records.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer los traspasos de este equipo: %w", err)
	}
	out := map[string]domain.HandoffRecord{}
	for _, r := range list {
		if r.Server == srv.Name {
			out[r.ID] = r
		}
	}
	return out, nil
}

// handoffs son los del servidor, y lo que dijo con los agentes abiertos. Con un
// copysse que no los sabe listar, solo los de este equipo (por su id) y el
// error. Si no caben todos, los de este equipo que falten se preguntan aparte.
func (x *ServerSessions) handoffs(ctx context.Context, p *place, recs map[string]domain.HandoffRecord) ([]RemoteHandoff, domain.RemoteThere, error) {
	there, err := x.d.Remote.There(ctx, p.srv, p.bin)
	if errors.Is(err, ErrRemoteOld) {
		return x.known(ctx, p, recs), domain.RemoteThere{}, err
	}
	if err != nil {
		return onlyRecords(recs), domain.RemoteThere{}, err
	}
	var out []RemoteHandoff
	for _, t := range there.Handoffs {
		h := RemoteHandoff{HandoffThere: t, Err: t.LiveErr}
		if r, ok := recs[t.ID]; ok && (r.Tmux == t.Tmux || t.Unreadable) {
			h.Record = &r
		}
		if t.Live.State != domain.HandoffMissing && !t.Unreadable {
			h.Attach = x.d.Handoff.d.Link.Attach(p.srv, t.Tmux)
		}
		out = append(out, h)
	}
	if there.Truncated {
		left := maps.Clone(recs)
		for _, t := range there.Handoffs {
			delete(left, t.ID)
		}
		out = append(out, x.known(ctx, p, left)...)
	}
	return out, *there, nil
}

// confirmProcs pone a los procesos la hora de inicio que dio `handoff list`, que
// solo lista los que son de verdad una herramienta, y se la quita a los que no
// están ahí: sin ella no se pueden parar.
func confirmProcs(open *domain.RemoteOpen, there domain.RemoteThere) {
	confirm := func(p *domain.RemoteProc) {
		if p == nil {
			return
		}
		i := slices.IndexFunc(there.Agents, func(a domain.RemoteProc) bool { return a.PID == p.PID && a.Tool == p.Tool })
		switch {
		case i < 0 && !there.Truncated:
			p.Started = time.Time{}
		case i >= 0 && p.Started.IsZero():
			p.Started = there.Agents[i].Started
		}
	}
	for i := range open.Sessions {
		confirm(open.Sessions[i].Open)
	}
	for i := range open.Processes {
		confirm(&open.Processes[i])
	}
}

// known pregunta por los traspasos de este equipo, como `handoff status`.
func (x *ServerSessions) known(ctx context.Context, p *place, recs map[string]domain.HandoffRecord) []RemoteHandoff {
	list := make([]domain.HandoffRecord, 0, len(recs))
	for _, h := range onlyRecords(recs) {
		list = append(list, *h.Record)
	}
	if len(list) == 0 {
		return nil
	}
	var out []RemoteHandoff
	for _, l := range x.d.Handoff.serverStatus(ctx, p.srv.Name, list) {
		h := ofRecord(l.Record)
		h.Live, h.Err, h.LiveErr = l.Live, l.Err, l.Err
		if l.Live.State != domain.HandoffMissing {
			h.Attach = l.Attach
		}
		out = append(out, h)
	}
	return out
}

func onlyRecords(recs map[string]domain.HandoffRecord) []RemoteHandoff {
	var out []RemoteHandoff
	for _, id := range sortedIDs(recs) {
		out = append(out, ofRecord(recs[id]))
	}
	return out
}

func sortedIDs(recs map[string]domain.HandoffRecord) []string {
	var ids []string
	for id := range recs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func ofRecord(r domain.HandoffRecord) RemoteHandoff {
	return RemoteHandoff{Record: &r, HandoffThere: domain.HandoffThere{ID: r.ID, Tool: r.Tool, Chat: r.Chat, Account: r.RemoteAccount,
		Work: r.Work, Tmux: r.Tmux, Started: r.StartedAt, Live: domain.HandoffLive{ID: r.ID, State: domain.HandoffMissing}}}
}

// splitOpen separa lo que es de un traspaso: su conversación lo dice y su proceso
// no se repite como agente suelto.
func splitOpen(open *domain.RemoteOpen, hs []RemoteHandoff) ([]RemoteChat, []domain.RemoteProc) {
	var chats []RemoteChat
	for _, s := range open.Sessions {
		c := RemoteChat{RemoteSession: s}
		for _, h := range hs {
			if h.Owns(s.Tool, s.ID) {
				c.Handoff = h.ID
			}
		}
		chats = append(chats, c)
	}
	var procs []domain.RemoteProc
	for _, p := range open.Processes {
		if handoffOf(hs, p) == nil && !opened(open.Sessions, p) {
			procs = append(procs, p)
		}
	}
	return chats, procs
}

func opened(list []domain.RemoteSession, p domain.RemoteProc) bool {
	for _, s := range list {
		if s.Open != nil && s.Open.PID == p.PID && s.Tool == p.Tool {
			return true
		}
	}
	return false
}

// handoffOf es el traspaso en marcha en cuya carpeta trabaja p (nil = ninguno).
func handoffOf(hs []RemoteHandoff, p domain.RemoteProc) *RemoteHandoff {
	for i, h := range hs {
		if h.Tool == p.Tool && h.Live.State == domain.HandoffRunning && h.Work != "" && h.Holds(p.Cwd) {
			return &hs[i]
		}
	}
	return nil
}

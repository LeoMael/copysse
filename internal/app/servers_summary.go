package app

import (
	"context"
	"errors"

	"copysse/internal/domain"
)

// ServerOverviewDeps son las dependencias de ServerOverview; todas
// obligatorias.
type ServerOverviewDeps struct {
	Servers    *Servers
	Workspaces *Workspaces
	Sessions   *ServerSessions
	Loose      LooseLister
}

// ServerOverview es el resumen de un servidor: lo que hay y cómo está, sin
// cambiar nada. Se construye con NewServerOverview.
type ServerOverview struct{ d ServerOverviewDeps }

// NewServerOverview valida las dependencias.
func NewServerOverview(d ServerOverviewDeps) (*ServerOverview, error) {
	if err := requireDeps("ServerOverview", has("Servers", d.Servers != nil), has("Workspaces", d.Workspaces != nil),
		has("Sessions", d.Sessions != nil), has("Loose", d.Loose != nil)); err != nil {
		return nil, err
	}
	return &ServerOverview{d: d}, nil
}

// Partes del resumen que pueden fallar por su cuenta (ServerSummary.Errors).
const (
	SummaryWorkspaces = "workspaces"
	SummaryLoose      = "loose"
	SummarySessions   = "sessions"
	SummaryStatus     = "status"
)

// ServerSummary es `server summary`. Lo que no se pudo mirar lleva su error en
// Errors y va a nil; lo demás se enseña igual.
type ServerSummary struct {
	Server     domain.Server
	Conn       domain.ConnState
	Workspaces *WorkspaceListResult
	Teams      []domain.Server // los servidores de grupo de este equipo
	Sessions   *SessionCounts
	Status     *ServerStatus
	Accounts   AccountCounts
	Errors     map[string]error
}

// SessionCounts es lo que hay abierto allí.
type SessionCounts struct {
	Handoffs, Open, Processes int
	Missing                   string // como ServerSessionsResult.Missing
}

// AccountCounts son las cuentas subidas, sumando los workspaces y lo suelto.
type AccountCounts struct {
	Pending int  // sin caducar (se sabe sin abrir nada)
	Expired *int // caducadas; nil si algún workspace no se pudo leer
}

// Summary mira el servidor. Solo falla si no se puede ni conectar.
func (o *ServerOverview) Summary(ctx context.Context, server string) (*ServerSummary, error) {
	srv, err := o.d.Servers.personal(ctx, server)
	if err != nil {
		return nil, err
	}
	out := &ServerSummary{Server: srv, Errors: map[string]error{}}
	if out.Teams, err = o.teams(ctx); err != nil {
		return nil, err
	}
	out.Workspaces, err = o.d.Workspaces.List(ctx, WorkspaceListRequest{Server: srv.Name, Items: true})
	if errors.Is(err, ErrConnect) || ctx.Err() != nil {
		return nil, err // sin conexión no hay nada que resumir
	}
	out.note(SummaryWorkspaces, err)
	o.status(ctx, srv, out)
	o.sessions(ctx, srv, out)
	o.accounts(ctx, srv, out)
	out.Conn = o.d.Servers.state(ctx, srv)
	return out, ctx.Err()
}

func (s *ServerSummary) note(part string, err error) {
	if err != nil {
		s.Errors[part] = err
	}
}

func (o *ServerOverview) teams(ctx context.Context) ([]domain.Server, error) {
	list, err := o.d.Servers.d.Repo.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.Server
	for _, s := range list {
		if s.Team != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

func (o *ServerOverview) status(ctx context.Context, srv domain.Server, out *ServerSummary) {
	f, err := o.d.Servers.d.Prober.Probe(ctx, srv)
	if err != nil {
		out.note(SummaryStatus, err)
		return
	}
	out.Status = serverStatus(f, o.d.Servers.d.Version)
}

func (o *ServerOverview) sessions(ctx context.Context, srv domain.Server, out *ServerSummary) {
	res, err := o.d.Sessions.List(ctx, ServerSessionsRequest{Server: srv.Name})
	if err != nil {
		out.note(SummarySessions, err)
		return
	}
	out.Sessions = &SessionCounts{Handoffs: len(res.Handoffs), Open: len(res.Sessions), Processes: len(res.Processes), Missing: res.Missing}
	out.note(SummarySessions, errors.Join(res.HandoffsErr, res.SessionsErr))
}

func (o *ServerOverview) accounts(ctx context.Context, srv domain.Server, out *ServerSummary) {
	if out.Workspaces == nil {
		return
	}
	if out.Workspaces.Loose.Rev > 0 {
		// Los objetos que hay no son las cosas que hay: puede quedar alguno por
		// limpiar. Las cosas, en la lista.
		loose, err := o.d.Loose.List(ctx, srv.Name)
		if out.note(SummaryLoose, err); err == nil {
			out.Workspaces.Loose.Objects = len(loose.Items)
		}
	}
	expired, known := 0, true
	out.Accounts.Pending = out.Workspaces.Loose.Creds
	for _, l := range out.Workspaces.Workspaces {
		out.Accounts.Pending += l.Creds
		known = known && l.Open && l.Err == nil
		for _, d := range l.Deliveries {
			if d.State == domain.DeliveryExpired {
				expired++
			}
		}
	}
	if known {
		out.Accounts.Expired = &expired
	}
}

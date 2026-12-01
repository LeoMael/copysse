package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// RemoteHandoff es un traspaso que hay en el servidor, de cualquier equipo.
type RemoteHandoff struct {
	ID      string `json:"id"`
	Tool    string `json:"tool"`
	Chat    string `json:"chat"`
	Project string `json:"project"`
	Title   string `json:"title,omitempty"` // solo si lo pasó este equipo
	Account string `json:"account"`         // la del servidor
	// From es quién lo pasó (nombre@equipo, declarado; "" si no consta) y
	// Here, si fue este equipo: solo desde él se trae de vuelta.
	From         string   `json:"from"`
	Here         bool     `json:"here"`
	State        string   `json:"state"`
	ExitCode     *int     `json:"exit_code,omitempty"`
	StartedAt    string   `json:"started_at"`
	LastActivity string   `json:"last_activity,omitempty"`
	Changes      int      `json:"changes"`
	ChatSize     int64    `json:"chat_size"`
	Kept         bool     `json:"kept,omitempty"`
	Attach       []string `json:"attach,omitempty"`
	Returned     bool     `json:"returned,omitempty"`
	// Unreadable: su estado no se puede leer en el servidor (error dice por
	// qué). Nada suyo se borra ni se para.
	Unreadable bool   `json:"unreadable,omitempty"`
	Error      string `json:"error,omitempty"`
}

// RemoteProc es un agente abierto en el servidor. Ref lo nombra tal como se
// vio, para server session stop.
type RemoteProc struct {
	Ref     string `json:"ref,omitempty"`
	Tool    string `json:"tool,omitempty"`
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started,omitempty"`
}

// RemoteProject es la carpeta de una conversación en el servidor.
type RemoteProject struct {
	Name string `json:"name"`
	Cwd  string `json:"cwd"`
}

// RemoteSession es una conversación del servidor. Ref la nombra con su cuenta
// (HERRAMIENTA:CUENTA:ID), para server session stop y rm; Handoff: el traspaso
// del que es.
type RemoteSession struct {
	Ref      string        `json:"ref"`
	Tool     string        `json:"tool"`
	Account  string        `json:"account"`
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Project  RemoteProject `json:"project"`
	LastUsed string        `json:"last_used,omitempty"`
	Created  string        `json:"created,omitempty"`
	Size     int64         `json:"size"`
	Messages int           `json:"messages"`
	State    string        `json:"state"`
	Open     *RemoteProc   `json:"open"`
	Handoff  string        `json:"handoff,omitempty"`
}

// ServerSessionsData es `server sessions`. Missing dice qué falta para mirarlo
// todo: no_copysse u old_copysse (server check --install-copysse).
type ServerSessionsData struct {
	Server    string          `json:"server"`
	Target    string          `json:"target"`
	Copysse   CopysseInfo     `json:"copysse"`
	Missing   string          `json:"missing,omitempty"`
	Handoffs  []RemoteHandoff `json:"handoffs"`
	Sessions  []RemoteSession `json:"sessions"`
	Processes []RemoteProc    `json:"processes"`
	Truncated bool            `json:"truncated,omitempty"`
	// Lo que no se pudo mirar.
	HandoffsError *Error `json:"handoffs_error,omitempty"`
	SessionsError *Error `json:"sessions_error,omitempty"`
}

// ServerSessions traduce ServerSessions.List.
func ServerSessions(r *app.ServerSessionsResult) ServerSessionsData {
	d := ServerSessionsData{Server: r.Server.Name, Target: san(r.Server.Target), Copysse: copysseInfo(r.Copysse), Missing: r.Missing,
		Handoffs: []RemoteHandoff{}, Sessions: []RemoteSession{}, Processes: []RemoteProc{}, Truncated: r.Truncated,
		HandoffsError: blockError(r.HandoffsErr), SessionsError: blockError(r.SessionsErr)}
	for _, h := range r.Handoffs {
		d.Handoffs = append(d.Handoffs, remoteHandoff(h))
	}
	for _, s := range r.Sessions {
		d.Sessions = append(d.Sessions, remoteSession(s))
	}
	for _, p := range r.Processes {
		d.Processes = append(d.Processes, remoteProc(p))
	}
	return d
}

func remoteHandoff(h app.RemoteHandoff) RemoteHandoff {
	out := RemoteHandoff{ID: h.ID, Tool: string(h.Tool), Chat: san(h.Chat), Project: san(h.Work), Account: san(h.Account),
		From: san(h.From), Here: h.Here(), State: h.Live.State, ExitCode: h.Live.ExitCode, StartedAt: stamp(h.Started),
		LastActivity: stamp(h.Live.LastActivity), Changes: h.Live.Changes, ChatSize: h.Live.ChatSize, Attach: sanAll(h.Attach),
		Error: san(h.Err), Unreadable: h.Unreadable}
	if r := h.Record; r != nil {
		out.Project, out.Title, out.Kept, out.Returned = san(r.Project), san(r.Title), r.Kept, r.Returned
	}
	return out
}

func remoteProc(p domain.RemoteProc) RemoteProc {
	out := RemoteProc{Tool: string(p.Tool), PID: p.PID, Cwd: san(p.Cwd), Started: stamp(p.Started)}
	if domain.ValidPID(p.PID) && !p.Started.IsZero() {
		out.Ref = p.Ref()
	}
	return out
}

func remoteSession(s app.RemoteChat) RemoteSession {
	out := RemoteSession{Ref: san(s.Ref()), Tool: string(s.Tool), Account: san(s.Account), ID: s.ID, Title: san(s.Title),
		Project: RemoteProject{Name: san(s.Project), Cwd: san(s.Cwd)}, LastUsed: stamp(s.LastUsed), Created: stamp(s.Created), Size: s.Size,
		Messages: s.Messages, State: san(s.State), Handoff: s.Handoff}
	if s.Open != nil {
		p := remoteProc(*s.Open)
		out.Open = &p
	}
	return out
}

// ServerAttachData es `server session attach`.
type ServerAttachData struct {
	ID     string   `json:"id"`
	Attach []string `json:"attach"`
}

// ServerAttach traduce ServerSessions.Attach.
func ServerAttach(h *app.RemoteHandoff) ServerAttachData {
	return ServerAttachData{ID: h.ID, Attach: sanAll(h.Attach)}
}

// ServerStopData es `server session stop`.
type ServerStopData struct {
	Server  string `json:"server"`
	Ref     string `json:"ref"`
	Stopped bool   `json:"stopped"`
}

// ServerStop traduce ServerSessions.Stop.
func ServerStop(r *app.ServerStopResult) ServerStopData {
	return ServerStopData{Server: r.Server, Ref: r.Ref, Stopped: true}
}

// ServerSessionRmData es `server session rm`.
type ServerSessionRmData struct {
	Server  string        `json:"server"`
	Removed RemoteSession `json:"removed"`
	DryRun  bool          `json:"dry_run,omitempty"`
}

// ServerSessionRm traduce ServerSessions.Remove.
func ServerSessionRm(r *app.ServerSessionRmResult) ServerSessionRmData {
	return ServerSessionRmData{Server: r.Server, Removed: remoteSession(r.Preview.Chat), DryRun: r.DryRun}
}

// SessionPreview es el detalle de server_stop y server_session_rm: un traspaso,
// un proceso o una conversación. Ref nombra lo que se enseña.
type SessionPreview struct {
	Ref     string         `json:"ref,omitempty"`
	Handoff *RemoteHandoff `json:"handoff,omitempty"`
	Process *RemoteProc    `json:"process,omitempty"`
	Session *RemoteSession `json:"session,omitempty"`
}

func stopPreview(v *app.ServerStopPreview) *Preview {
	s := &SessionPreview{Ref: v.Ref()}
	if v.Handoff != nil {
		h := remoteHandoff(*v.Handoff)
		s.Handoff = &h
	}
	if v.Proc != nil {
		p := remoteProc(*v.Proc)
		s.Process = &p
	}
	if v.Chat != nil {
		c := remoteSession(*v.Chat)
		s.Session = &c
	}
	return &Preview{Kind: "server_stop", Server: v.Server.Name, Target: san(v.Server.Target), ServerSession: s}
}

func sessionRmPreview(v *app.ServerSessionRmPreview) *Preview {
	c := remoteSession(v.Chat)
	return &Preview{Kind: "server_session_rm", Server: v.Server.Name, Target: san(v.Server.Target),
		ServerSession: &SessionPreview{Session: &c}}
}

package desktop

import (
	"cmp"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Conversión de lo abierto en el servidor y de su estado a los DTOs.

func copysseOf(c app.CopysseThere) CopysseThere {
	out := CopysseThere{Path: san(c.Path), Version: san(c.Version), Here: san(c.Here), State: string(c.State),
		Warning: san(c.UpdateWarning())}
	switch c.State {
	case app.CopysseMissing:
		out.NeedsUpdate, out.Warning = true, "copysse no está en el servidor"
	case app.CopysseOutdated, app.CopysseUnknown:
		out.NeedsUpdate = true
	}
	return out
}

func sessionsOf(r *app.ServerSessionsResult) ServerSessions {
	out := ServerSessions{Server: san(r.Server.Name), Target: san(r.Server.Target), Copysse: copysseOf(r.Copysse), Missing: r.Missing,
		Handoffs: make([]RemoteHandoff, 0, len(r.Handoffs)), Sessions: make([]RemoteChat, 0, len(r.Sessions)),
		Processes: make([]RemoteProc, 0, len(r.Processes)), Truncated: r.Truncated, HandoffsError: userMessage(r.HandoffsErr),
		SessionsError: userMessage(r.SessionsErr)}
	for _, h := range r.Handoffs {
		out.Handoffs = append(out.Handoffs, remoteHandoffOf(h))
	}
	for _, c := range r.Sessions {
		out.Sessions = append(out.Sessions, remoteChatOf(c))
	}
	for _, p := range r.Processes {
		out.Processes = append(out.Processes, *remoteProcOf(&p))
	}
	return out
}

func remoteHandoffOf(h app.RemoteHandoff) RemoteHandoff {
	out := RemoteHandoff{ID: san(h.ID), Tool: string(h.Tool), Chat: san(h.Chat), Account: san(h.Account), Work: san(h.Work),
		State: h.Live.State, Changes: h.Live.Changes, StartedAt: rfc3339(h.Started), LastActivity: rfc3339(h.Live.LastActivity),
		Here: h.Here(), From: san(h.From), Error: san(h.Err), Unreadable: h.Unreadable}
	out.Attach, out.AttachArgv = attachOf(h.Attach)
	if h.Record != nil {
		out.Project, out.Title = san(h.Record.Project), san(h.Record.Title)
		out.Kept, out.Returned = h.Record.Kept, h.Record.Returned
	}
	return out
}

func remoteProcOf(p *domain.RemoteProc) *RemoteProc {
	if p == nil {
		return nil
	}
	out := &RemoteProc{Tool: string(p.Tool), PID: p.PID, Cwd: san(p.Cwd), Started: rfc3339(p.Started)}
	if domain.ValidPID(p.PID) && !p.Started.IsZero() {
		out.Ref = p.Ref()
	}
	return out
}

func remoteChatOf(c app.RemoteChat) RemoteChat {
	return RemoteChat{Tool: string(c.Tool), Account: san(c.Account), ID: san(c.ID), Title: san(c.Title), Project: san(c.Project),
		Cwd: san(c.Cwd), LastUsed: rfc3339(c.LastUsed), Created: rfc3339(c.Created), Size: c.Size, Messages: c.Messages,
		State: cmp.Or(c.State, domain.ChatIdle), Open: remoteProcOf(c.Open), Handoff: san(c.Handoff),
		Ref: san(c.Ref())}
}

// statusOf es el estado de una revisión que terminó o que falló.
func statusOf(srv domain.Server, st *app.ServerStatus, checks []app.DoctorCheck) ServerStatus {
	out := ServerStatus{Server: san(srv.Name), Target: san(srv.Target), Free: -1, OK: true,
		Checks: serverChecks(&app.ServerCheckResult{Checks: checks})}
	for _, c := range checks {
		out.OK = out.OK && c.Level != app.CheckFail
	}
	if st == nil {
		return out
	}
	out.User, out.Dedicated, out.CanRoot, out.Copysse = san(st.User), st.Dedicated, st.CanRoot, copysseOf(st.Copysse)
	out.Claude, out.Codex = san(st.Agents["claude"]), san(st.Agents["codex"])
	out.Tmux, out.Git = san(st.Tmux), san(st.Git)
	if st.FreeKB >= 0 {
		out.Free = st.FreeKB << 10
	}
	return out
}

func stopInfoOf(pv *app.ServerStopPreview) *ServerStopInfo {
	if h := pv.Handoff; h != nil {
		r := remoteHandoffOf(*h)
		return &ServerStopInfo{Handoff: r.ID, From: r.From, Here: r.Here, Tool: r.Tool, Title: r.Title, Started: r.StartedAt}
	}
	out := &ServerStopInfo{Tool: string(pv.Proc.Tool), PID: pv.Proc.PID, Started: rfc3339(pv.Proc.Started), Cwd: san(pv.Proc.Cwd)}
	if pv.Chat != nil {
		out.Title = san(pv.Chat.Title)
	}
	return out
}

func deviceOf(d domain.Device) DeviceInfo {
	return DeviceInfo{Name: san(d.Name), Aliases: sanList(d.Aliases), CreatedAt: rfc3339(d.CreatedAt)}
}

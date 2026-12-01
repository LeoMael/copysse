package desktop

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Conversión de las conversaciones de este equipo a los DTOs del puente.

// plain es un texto de varias líneas no confiable (un mensaje, un archivo)
// como texto plano: cada línea saneada y los tabuladores como espacios.
func plain(s string) string {
	ls := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range ls {
		ls[i] = san(strings.ReplaceAll(strings.TrimRight(l, "\r"), "\t", "    "))
	}
	return strings.Join(ls, "\n")
}

func (a *API) localChatOf(r app.ChatRow) LocalChat {
	c := r.Chat
	out := LocalChat{ChatRef: ChatRef{Tool: string(c.Tool), Account: san(r.Account.Name), ID: san(c.ID)},
		Title: present.SessionLabel(c.Session, titleWidth), Project: san(domain.ProjectName(c.Cwd)), Cwd: san(c.Cwd),
		LastUsed: rfc3339(c.Used()), Created: rfc3339(c.Created), Size: c.Size, Messages: c.Messages, State: r.State,
		Archived: c.Archived, Approx: orEmpty(c.Approx)}
	if r.Open != nil {
		out.Open = &OpenChat{PID: r.Open.PID, Cwd: san(r.Open.Cwd), Started: rfc3339(r.Open.Started)}
	}
	if r.Handoff != nil {
		out.Handoff = &ChatHandoff{ID: san(r.Handoff.ID), Server: san(r.Handoff.Server)}
	}
	if h := r.Hub; h != nil {
		out.Hub = &ChatHub{Server: san(h.Server), Status: string(h.Status), StatusLabel: present.StatusLabel(h.Status)}
		if h.Space != domain.PersonalSpace {
			out.Hub.Team = san(h.Space)
		}
	}
	a.abilities(&out, r)
	return out
}

// abilities son las acciones que admite la herramienta de una fila.
func (a *API) abilities(out *LocalChat, r app.ChatRow) {
	t, ok := a.d.Tools.Get(r.Chat.Tool)
	if !ok {
		return
	}
	_, out.CanRead = app.As[app.TranscriptReader](t)
	_, out.CanRemove = app.As[app.ChatOwner](t)
	if res, ok := app.As[app.Resumer](t); ok && r.Open == nil {
		argv, env := res.ResumeArgs(r.Account, r.Chat.ID)
		out.Resume = present.ResumeLine(r.Chat.Cwd, argv, env, a.d.Shell)
	}
}

func (a *API) chatListOf(l *app.ChatList) ChatList {
	out := ChatList{Chats: make([]LocalChat, 0, len(l.Rows)), Processes: make([]AgentProcess, 0, len(l.Processes)), Size: l.Size,
		Warnings: lines(present.Warnings(l.Warnings))}
	for _, r := range l.Rows {
		out.Chats = append(out.Chats, a.localChatOf(r))
	}
	for _, p := range l.Processes {
		out.Processes = append(out.Processes, AgentProcess{Tool: string(p.Tool), PID: p.PID, Cwd: san(p.Cwd), Started: rfc3339(p.Started)})
	}
	return out
}

func (a *API) chatInfoOf(d *app.ChatDetail) ChatInfo {
	c := d.Row.Chat
	out := ChatInfo{Chat: a.localChatOf(d.Row), Versions: sanList(c.Versions), Models: sanList(c.Models), Branch: san(c.Branch),
		Log: san(c.Log), LogSize: c.LogSize, BadLines: c.BadLines, Files: make([]ChatFile, 0, len(d.Files)), Skipped: sanList(d.Skipped),
		Warnings: lines(present.Warnings(d.Warnings))}
	for _, f := range d.Files {
		out.Files = append(out.Files, ChatFile{Path: san(f.Path), Size: f.Size, Dir: f.Dir})
	}
	return out
}

// pageOf es una página del chat: cada texto, plano y saneado.
func pageOf(p domain.Transcript) ChatPage {
	out := ChatPage{Messages: make([]ChatMessage, 0, len(p.Messages)), Total: p.Total, More: p.More, BadLines: p.BadLines}
	for _, m := range p.Messages {
		out.Messages = append(out.Messages, ChatMessage{N: m.N, Role: m.Role, At: rfc3339(m.At), Kind: m.Kind, Text: plain(m.Text),
			ToolName: san(m.ToolName), Truncated: m.Truncated, Sidechain: m.Sidechain})
	}
	if n := len(p.Messages); p.More && n > 0 {
		out.Next = p.Messages[n-1].N + 1
	}
	return out
}

func chatTrashOf(l *app.TrashList) ChatTrash {
	out := ChatTrash{Entries: make([]TrashedChat, 0, len(l.Entries)), Size: l.Size, Expired: l.Expired, Broken: len(l.Broken),
		Warnings: lines(present.Warnings(l.Warnings))}
	for _, e := range l.Entries {
		out.Entries = append(out.Entries, TrashedChat{ID: san(e.ID), Tool: string(e.Tool), Account: san(e.Account), Chat: san(e.Chat),
			Title: san(e.Title), Project: san(domain.ProjectName(e.Cwd)), Cwd: san(e.Cwd), LastUsed: rfc3339(e.LastUsed),
			TrashedAt: rfc3339(e.At), ExpiresAt: rfc3339(e.Expires()), Size: e.Size, Problem: present.TrashProblem(e)})
	}
	return out
}

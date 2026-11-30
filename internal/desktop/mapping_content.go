package desktop

import (
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Conversión de lo que hay en el servidor a los DTOs del puente.

func contentOf(r *app.ServerShowResult, now time.Time) ServerContent {
	out := ServerContent{Server: san(r.Server.Name), Target: san(r.Server.Target), Spaces: make([]StoredSpace, 0, len(r.Spaces)),
		Working: ServerWork{Handoffs: make([]HandoffEntry, 0, len(r.Working.Handoffs)), Error: userMessage(r.Working.Err)}}
	for _, l := range r.Working.Handoffs {
		out.Working.Handoffs = append(out.Working.Handoffs, entryOf(l, now))
	}
	for _, s := range r.Spaces {
		out.Spaces = append(out.Spaces, spaceOf(s))
	}
	return out
}

func spaceOf(s app.HubSpaceContent) StoredSpace {
	out := StoredSpace{Server: san(s.Server), Size: s.Size, Chats: make([]StoredChat, 0, len(s.Chats))}
	if s.Team {
		out.Team = san(s.Space)
	}
	out.Error = userMessage(teamHubError(s.Err, out.Team))
	for _, c := range s.Chats {
		out.Chats = append(out.Chats, storedOf(c))
	}
	return out
}

func storedOf(c app.HubStoredChat) StoredChat {
	out := StoredChat{Tool: string(c.Tool), ID: san(c.ID), Title: san(c.Title), Project: san(c.Project.Name),
		Author: san(c.Author.Label()), By: san(c.By.Label()), Rev: c.Rev, Versions: c.Versions, Size: c.Size,
		StoredSize: c.StoredSize, PushedAt: rfc3339(c.PushedAt), Status: string(c.Status),
		StatusLabel: present.StatusLabel(c.Status), LocalAccount: san(c.LocalAccount)}
	if c.Parent != nil {
		out.Parent = san(c.Parent.ID)
	}
	// La nota de una que no se pudo comparar es el error del motor, con
	// pistas de la terminal: basta su estado.
	if c.Status != app.SyncUnknown {
		out.Note = present.WithoutCLIFlags(san(c.Note))
	}
	return out
}

func versionsOf(r *app.HubChatVersions) ChatVersions {
	out := ChatVersions{Chat: storedOf(r.Chat), Versions: make([]ChatVersion, 0, len(r.Versions))}
	for _, v := range r.Versions {
		out.Versions = append(out.Versions, ChatVersion{N: v.N, PushedAt: rfc3339(v.PushedAt), By: san(v.By.Label()),
			Size: v.Size, ToolVersion: san(v.ToolVersion), WithMemory: v.WithMemory})
	}
	return out
}

// removeInfoOf son los detalles de la confirmación server_chat_rm.
func removeInfoOf(pv *app.ChatRemovePreview) *ChatRemoveInfo {
	out := &ChatRemoveInfo{Titles: []string{}, OnlyCopy: []string{}, Newer: []string{}, Freed: pv.Freed}
	for _, c := range pv.Chats {
		title := san(c.Title)
		out.Titles = append(out.Titles, title)
		switch {
		case c.Status == app.SyncUnknown: // lo dice el aviso de la vista previa (not_compared)
		case c.LocalAccount == "":
			out.OnlyCopy = append(out.OnlyCopy, title)
		case c.Status == app.SyncServerNewer || c.Status == app.SyncDiverged:
			out.Newer = append(out.Newer, title)
		}
	}
	return out
}

// confirmDetails añade a la pregunta lo que la pantalla necesita para
// explicarla, de la última vista previa enseñada: con memory, lo que traería
// la memoria del proyecto (se rellena justo antes de preguntar); con
// server_chat_rm, lo que se borra y de qué no hay copia aquí.
func confirmDetails(ev *ConfirmEvent, q domain.Confirmation, reviewed app.Preview) {
	switch pv := reviewed.(type) {
	case *app.HandoffBackPreview:
		if q.ID == domain.ConfirmMemory && pv.Memory != nil {
			m := pv.Memory
			ev.Memory = &HandoffMemory{Dir: san(m.Dir), Lines: m.Lines, Files: sanList(m.Files)}
		}
	case *app.ChatRemovePreview:
		if q.ID == domain.ConfirmServerChatRm {
			ev.Remove = removeInfoOf(pv)
		}
	}
}

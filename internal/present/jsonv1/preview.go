package jsonv1

import "copysse/internal/app"

// Preview es la vista previa de una orden que espera confirmación
// (código 3). Kind dice qué campos trae.
type Preview struct {
	Kind     string     `json:"kind"`
	Server   string     `json:"server,omitempty"`
	Target   string     `json:"target,omitempty"`
	Space    string     `json:"space,omitempty"`
	Chats    []ChatLine `json:"chats,omitempty"`
	Other    []ChatLine `json:"other,omitempty"` // más nuevas en el otro lado: no se tocan
	Delivery *Delivery  `json:"delivery,omitempty"`
	Account  string     `json:"account,omitempty"`
	Purge    bool       `json:"purge,omitempty"`
	Command  string     `json:"command,omitempty"`
	User     string     `json:"user,omitempty"`
	Key      string     `json:"key,omitempty"`
	NewKey   bool       `json:"create_key,omitempty"`
	Sudo     string     `json:"sudo,omitempty"`
	Warnings []Warning  `json:"warnings,omitempty"`
	// Grupos: la subida va a un grupo (con el detalle de §4.3 en cada
	// chat), la memoria va con ella, el miembro (team_init, team_join y
	// server_setup con --team) y si se quita.
	Team       string `json:"team,omitempty"`
	WithMemory bool   `json:"with_memory,omitempty"`
	Member     string `json:"member,omitempty"`
	Remove     bool   `json:"remove_member,omitempty"`
	// Export es el archivo de `session export`.
	Export *Export `json:"export,omitempty"`
	// Stored y Freed: lo que borra del servidor `server chat rm` y los bytes
	// que libera.
	Stored []StoredChat `json:"stored,omitempty"`
	Freed  int64        `json:"freed,omitempty"`
	// Workspace es el que se crea o se borra (space_new, space_rm); Also, lo que
	// se borra con él, y Loose, lo suelto que se sube, se baja o se borra.
	Workspace *Workspace  `json:"workspace,omitempty"`
	Also      []string    `json:"also,omitempty"`
	Loose     []LooseItem `json:"loose,omitempty"`
	// Sessions, Kept y Trash: lo que mueve a la papelera `session rm` (o deja
	// `session prune`) y lo que borra `session trash empty`; Freed, su tamaño.
	Sessions []LocalSession `json:"sessions,omitempty"`
	Kept     []KeptSession  `json:"kept,omitempty"`
	Trash    []TrashLine    `json:"trash,omitempty"`
	// TrashBroken: lo que borra trash empty (de conversaciones o de
	// extensiones) sin poder leerlo.
	TrashBroken []TrashBroken `json:"trash_broken,omitempty"`
	// Handoff es el detalle de `handoff` y `handoff back`.
	Handoff *HandoffPlan `json:"handoff,omitempty"`
	// ServerSession es el detalle de `server session stop` y `rm`.
	ServerSession *SessionPreview `json:"server_session,omitempty"`
	// Ext es el detalle de las órdenes de ext.
	Ext *ExtPreview `json:"ext,omitempty"`
}

// PreviewOf traduce las vistas previas del servidor y la de exportar (nil si
// no es una de ellas).
func PreviewOf(p app.Preview) *Preview {
	if v := localPreviewOf(p); v != nil {
		return v
	}
	if v := connectPreviewOf(p); v != nil {
		return v
	}
	switch v := p.(type) {
	case *app.TeamPreview:
		return &Preview{Kind: v.Action, Server: v.Server.Name, Target: v.Server.Target, Space: v.Team, Team: v.Team,
			Member: san(v.Member.Label())}
	case *app.ServerPreview:
		if v.Forget {
			return &Preview{Kind: "server_forget", Server: v.Server.Name, Target: v.Server.Target}
		}
		return &Preview{Kind: "server_rm", Server: v.Server.Name, Target: v.Server.Target, Purge: v.Purge, Team: v.Server.Team}
	case *app.ServerKeyPreview:
		return &Preview{Kind: "server_key", NewKey: true}
	case *app.HandoffPreview:
		return handoffPreview(v)
	case *app.HandoffBackPreview:
		return handoffBackPreview(v)
	case *app.ServerSetupPreview:
		out := &Preview{Kind: "server_setup", Target: v.Target, Server: v.Admin, User: v.User, Command: san(v.Command),
			NewKey: v.CreateKey, Sudo: v.Sudo, Team: v.Team, Member: v.Member, Remove: v.Remove, Warnings: Warnings(v.Warnings)}
		if v.Key != nil {
			out.Key = v.Key.Path
		}
		return out
	}
	return chatsPreviewOf(p)
}

// chatsPreviewOf traduce las de conversaciones y entregas de cuenta.
func chatsPreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.HubPushPreview:
		out := &Preview{Kind: "push", Server: v.Server.Name, Space: v.Space, Chats: lines(v.Chats), Other: lines(v.Behind),
			WithMemory: v.WithMemory, Warnings: Warnings(v.Warnings)}
		if v.Team {
			out.Team = v.Space
		}
		return out
	case *app.HubPullPreview:
		return &Preview{Kind: "pull", Server: v.Server.Name, Space: v.Space, Chats: lines(v.Chats), Other: lines(v.LocalNewer),
			Warnings: append(Warnings(v.Warnings), skipWarnings(v.Skipped)...)}
	case *app.ExportPreview:
		return exportPreview(v)
	case *app.ChatRemovePreview:
		return chatRemovePreview(v)
	case *app.HubAccountPreview:
		return accountPreview(v)
	case *app.ServerStopPreview:
		return stopPreview(v)
	case *app.ServerSessionRmPreview:
		return sessionRmPreview(v)
	}
	if out := workspacePreviewOf(p); out != nil {
		return out
	}
	return extPreviewOf(p)
}

func accountPreview(v *app.HubAccountPreview) *Preview {
	out := &Preview{Kind: string(v.Action), Server: v.Server.Name, Space: v.Space, Account: v.Account.Name,
		Warnings: Warnings(v.Warnings)}
	if v.Delivery != nil {
		d := delivery(*v.Delivery, "")
		out.Delivery = &d
	}
	return out
}

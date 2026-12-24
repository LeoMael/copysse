package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// StoredChat es una conversación guardada en el servidor.
type StoredChat struct {
	Tool    string  `json:"tool"`
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Project Project `json:"project"`
	// Author la creó y By subió la última versión (nombre@equipo, declarados).
	Author string  `json:"author"`
	By     string  `json:"by"`
	Parent *Parent `json:"parent"` // de qué conversación es rama (null = de ninguna)
	// Rev identifica la última versión (crece, pero no empieza en 1: cuántas
	// hay lo dice Versions) y Ref, «herramienta:id@rev», la nombra para
	// server chat rm.
	Rev int    `json:"rev"`
	Ref string `json:"ref"`
	// Versions son las que se guardan; Size, la última; StoredSize, todas
	// (cifradas).
	Versions   int    `json:"versions"`
	Size       int64  `json:"size"`
	StoredSize int64  `json:"stored_size"`
	PushedAt   string `json:"pushed_at"`
	// Status es su estado respecto a este equipo (unknown: no se pudo
	// comparar; note dice por qué) y LocalAccount, la cuenta donde está aquí.
	Status       string `json:"status"`
	Note         string `json:"note,omitempty"`
	LocalAccount string `json:"local_account,omitempty"`
	// CanRead: server chat show la sabe enseñar. CanRemove: server chat rm la
	// puede borrar (si no, keep dice por qué).
	CanRead   bool   `json:"can_read"`
	CanRemove bool   `json:"can_remove"`
	Keep      string `json:"keep,omitempty"`
}

// Parent es de qué conversación y versión sale una rama.
type Parent struct {
	ID  string `json:"id"`
	Rev int    `json:"rev"`
}

// ServerWork es «Trabajando allí».
type ServerWork struct {
	Handoffs []HandoffLine `json:"handoffs"`
	Error    *Error        `json:"error,omitempty"`
}

// ServerSpace es lo guardado en un espacio. Con error, no se pudo leer.
type ServerSpace struct {
	Server string `json:"server"`
	Space  string `json:"space"`
	Team   bool   `json:"team"`
	// Encrypted: con frase; Locked: y sin abrir en este equipo (error lo dice).
	Encrypted bool         `json:"encrypted"`
	Locked    bool         `json:"locked,omitempty"`
	Rev       int          `json:"rev"`
	Size      int64        `json:"size"`
	Chats     []StoredChat `json:"chats"`
	Error     *Error       `json:"error,omitempty"`
}

// ServerShowData es `server show`.
type ServerShowData struct {
	Server  string        `json:"server"` // "" si solo se miran grupos
	Target  string        `json:"target,omitempty"`
	Working ServerWork    `json:"working"`
	Stored  []ServerSpace `json:"stored"`
	// Accounts (las entregas de cuenta) y Skills, de los workspaces; no van si
	// solo se miran grupos.
	Accounts *ServerAccounts `json:"accounts,omitempty"`
	Skills   *ServerSkills   `json:"skills,omitempty"`
	Loose    *ServerLoose    `json:"loose,omitempty"`
}

// ServerLoose es lo suelto. Con error, no se pudo leer.
type ServerLoose struct {
	Items []LooseItem `json:"items"`
	Error *Error      `json:"error,omitempty"`
}

func serverLoose(l app.ServerLoose) *ServerLoose {
	if l.List == nil && l.Err == nil {
		return nil // no se mira
	}
	out := &ServerLoose{Items: []LooseItem{}, Error: blockError(l.Err)}
	if l.List != nil {
		out.Items = looseItems(l.List.Items)
	}
	return out
}

// ServerAccounts son las entregas de cuenta. Con error, no se pudieron leer.
type ServerAccounts struct {
	Deliveries []Delivery `json:"deliveries"`
	Error      *Error     `json:"error,omitempty"`
}

// ServerSkills son las extensiones subidas. Con error, no se pudieron leer.
type ServerSkills struct {
	Rev        int       `json:"rev"`
	Size       int64     `json:"size"`
	Extensions []ExtLine `json:"extensions"`
	Error      *Error    `json:"error,omitempty"`
}

// ServerShow traduce ServerContent.Show.
func ServerShow(r *app.ServerShowResult) ServerShowData {
	d := ServerShowData{Server: r.Server.Name, Target: san(r.Server.Target), Stored: []ServerSpace{},
		Working: ServerWork{Handoffs: HandoffStatus(r.Working.Handoffs).Handoffs, Error: blockError(r.Working.Err)}}
	for _, s := range r.Spaces {
		d.Stored = append(d.Stored, ServerSpace{Server: s.Server, Space: s.Space, Team: s.Team, Encrypted: !s.Plain, Locked: s.Locked,
			Rev: s.Rev, Size: s.Size,
			Chats: storedChats(s.Chats), Error: blockError(s.Err)})
	}
	if r.Server.Name != "" {
		d.Accounts = &ServerAccounts{Deliveries: Accounts("", r.Accounts.Deliveries).Accounts, Error: blockError(r.Accounts.Err)}
		d.Skills, d.Loose = serverSkills(r.Skills), serverLoose(r.Loose)
	}
	return d
}

func serverSkills(s app.ServerSkills) *ServerSkills {
	out := &ServerSkills{Extensions: []ExtLine{}, Error: blockError(s.Err)}
	if s.List != nil {
		out.Rev, out.Size, out.Extensions = s.List.Rev, s.List.Size, ExtLines(s.List.Exts)
	} else if s.Err == nil {
		return nil // no se miran
	}
	return out
}

func blockError(err error) *Error {
	if err == nil {
		return nil
	}
	return &Error{Code: ErrorCode(err), Text: sanLines(err.Error())}
}

func storedChats(cs []app.HubStoredChat) []StoredChat {
	out := []StoredChat{}
	for _, c := range cs {
		out = append(out, storedChat(c))
	}
	return out
}

func storedChat(c app.HubStoredChat) StoredChat {
	return StoredChat{Tool: string(c.Tool), ID: c.ID, Title: san(c.Title), Project: project(c.Project),
		Author: san(c.Author.Label()), By: san(c.By.Label()), Parent: parent(c.Parent), Rev: c.Rev, Ref: san(c.Ref()), Versions: c.Versions,
		Size: c.Size, StoredSize: c.StoredSize, PushedAt: stamp(c.PushedAt), Status: string(c.Status), Note: san(c.Note),
		LocalAccount: san(c.LocalAccount), CanRead: c.CanRead, CanRemove: c.Keep == nil, Keep: errText(c.Keep)}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return san(err.Error())
}

func parent(p *domain.ChatParent) *Parent {
	if p == nil {
		return nil
	}
	return &Parent{ID: san(p.ID), Rev: p.Rev}
}

// ChatVersion es una versión guardada de un chat.
type ChatVersion struct {
	N           int    `json:"n"`
	PushedAt    string `json:"pushed_at"`
	By          string `json:"by"`
	Size        int64  `json:"size"`
	ToolVersion string `json:"tool_version,omitempty"`
	WithMemory  bool   `json:"with_memory"`
}

// ChatVersionsData es `server show --versions ID` (la última, primero).
type ChatVersionsData struct {
	Server   string        `json:"server"`
	Space    string        `json:"space"`
	Team     bool          `json:"team"`
	Chat     StoredChat    `json:"chat"`
	Versions []ChatVersion `json:"versions"`
}

// ChatVersions traduce ServerContent.Versions.
func ChatVersions(r *app.HubChatVersions) ChatVersionsData {
	d := ChatVersionsData{Server: r.Server, Space: r.Space, Team: r.Team, Chat: storedChat(r.Chat), Versions: []ChatVersion{}}
	for _, v := range r.Versions {
		d.Versions = append(d.Versions, chatVersion(v))
	}
	return d
}

func chatVersion(v app.HubChatVersion) ChatVersion {
	return ChatVersion{N: v.N, PushedAt: stamp(v.PushedAt), By: san(v.By.Label()), Size: v.Size, ToolVersion: san(v.ToolVersion),
		WithMemory: v.WithMemory}
}

// ChatRemoveData es `server chat rm`. Lo borrado lleva su estado de ahora:
// local_only (sigue en este equipo), not_anywhere o unknown (no se sabe).
type ChatRemoveData struct {
	Server  string       `json:"server"`
	Space   string       `json:"space"`
	Team    bool         `json:"team"`
	Rev     int          `json:"rev"`
	Removed []StoredChat `json:"removed"`
	Freed   int64        `json:"freed"`
	DryRun  bool         `json:"dry_run,omitempty"`
	// Preview: con --dry-run, la misma vista previa que trae el código 3.
	Preview *Preview `json:"preview,omitempty"`
}

// ChatRemove traduce ServerContent.RemoveChats.
func ChatRemove(r *app.ChatRemoveResult) (ChatRemoveData, []Warning) {
	d := ChatRemoveData{Server: r.Server, Space: r.Space, Team: r.Team, Rev: r.Rev, Removed: storedChats(r.Removed),
		Freed: r.Freed, DryRun: r.DryRun}
	if !r.DryRun || r.Preview == nil {
		return d, Warnings(r.Warnings)
	}
	d.Preview = PreviewOf(r.Preview)
	return d, Warnings(r.Preview.Warnings)
}

func chatRemovePreview(v *app.ChatRemovePreview) *Preview {
	out := &Preview{Kind: "server_chat_rm", Server: v.Server.Name, Target: san(v.Server.Target), Space: v.Space,
		Stored: storedChats(v.Chats), Freed: v.Freed, Warnings: Warnings(v.Warnings)}
	if v.Team {
		out.Team = v.Space
	}
	return out
}

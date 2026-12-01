package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// ChatProject es la carpeta de una conversación.
type ChatProject struct {
	Name string `json:"name"`
	Cwd  string `json:"cwd"`
}

// ChatOpenInfo es el proceso que tiene abierta una conversación (pid falta si
// no se sabe con certeza cuál es).
type ChatOpenInfo struct {
	PID     int    `json:"pid,omitempty"`
	Cwd     string `json:"cwd,omitempty"`
	Started string `json:"started,omitempty"`
}

// ChatHubInfo es la copia del servidor según este equipo, sin conectarse:
// status es up_to_date o local_newer.
type ChatHubInfo struct {
	Server string `json:"server"`
	Space  string `json:"space"`
	Status string `json:"status"`
}

// ChatHandoffInfo es el traspaso de una conversación (server "" = llegó a
// este equipo).
type ChatHandoffInfo struct {
	ID     string `json:"id"`
	Server string `json:"server"`
}

// LocalSession es una conversación de este equipo (session list). approx son
// los campos que no son exactos.
type LocalSession struct {
	Tool     string           `json:"tool"`
	Account  string           `json:"account"`
	ID       string           `json:"id"`
	Title    string           `json:"title"`
	Project  ChatProject      `json:"project"`
	LastUsed string           `json:"last_used"`
	Created  string           `json:"created"`
	Size     int64            `json:"size"`
	Messages int              `json:"messages"`
	State    string           `json:"state"`
	Open     *ChatOpenInfo    `json:"open,omitempty"`
	Handoff  *ChatHandoffInfo `json:"handoff,omitempty"`
	Hub      *ChatHubInfo     `json:"hub,omitempty"`
	Archived bool             `json:"archived,omitempty"`
	Approx   []string         `json:"approx,omitempty"`
	// Subagents son los ids de los subagentes que van con ella (solo al
	// moverla a la papelera).
	Subagents []string `json:"subagents,omitempty"`
}

// AgentInfo es un agente de este usuario cuya conversación no se sabe.
type AgentInfo struct {
	Tool    string `json:"tool"`
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started"`
}

// SessionListData es `session list`.
type SessionListData struct {
	Sessions  []LocalSession `json:"sessions"`
	Processes []AgentInfo    `json:"processes"`
	Size      int64          `json:"size"`
}

// SessionList traduce Chats.List.
func SessionList(l *app.ChatList) (SessionListData, []Warning) {
	d := SessionListData{Sessions: localSessions(l.Rows), Processes: []AgentInfo{}, Size: l.Size}
	for _, p := range l.Processes {
		d.Processes = append(d.Processes, AgentInfo{Tool: string(p.Tool), PID: p.PID, Cwd: san(p.Cwd), Started: stamp(p.Started)})
	}
	return d, Warnings(l.Warnings)
}

func localSessions(rows []app.ChatRow) []LocalSession {
	out := []LocalSession{}
	for _, r := range rows {
		out = append(out, localSession(r))
	}
	return out
}

func localSession(r app.ChatRow) LocalSession {
	c := r.Chat
	out := LocalSession{Tool: string(c.Tool), Account: san(r.Account.Name), ID: san(c.ID), Title: san(c.Label()),
		Project: ChatProject{Name: san(domain.ProjectName(c.Cwd)), Cwd: san(c.Cwd)}, LastUsed: stamp(c.Used()),
		Created: stamp(c.Created), Size: c.Size, Messages: c.Messages, State: r.State, Archived: c.Archived, Approx: c.Approx,
		Subagents: sanAll(r.Subagents)}
	if r.Open != nil {
		out.Open = &ChatOpenInfo{PID: r.Open.PID, Cwd: san(r.Open.Cwd), Started: stamp(r.Open.Started)}
	}
	if r.Handoff != nil {
		out.Handoff = &ChatHandoffInfo{ID: san(r.Handoff.ID), Server: san(r.Handoff.Server)}
	}
	if r.Hub != nil {
		out.Hub = &ChatHubInfo{Server: r.Hub.Server, Space: r.Hub.Space, Status: string(r.Hub.Status)}
	}
	return out
}

// SessionFile es un archivo (o una carpeta) de una conversación.
type SessionFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Dir  bool   `json:"dir"`
}

// SessionInfoData es `session info`. files falta si la herramienta no dice
// qué le pertenece; skipped no se toca (está tras un enlace).
type SessionInfoData struct {
	LocalSession
	Versions []string      `json:"versions"`
	Models   []string      `json:"models"`
	Branch   string        `json:"branch"`
	Log      string        `json:"log"`
	LogSize  int64         `json:"log_size"`
	BadLines int           `json:"bad_lines"`
	Files    []SessionFile `json:"files"`
	Skipped  []string      `json:"skipped,omitempty"`
}

// SessionInfo traduce Chats.Info.
func SessionInfo(r *app.ChatDetail) (SessionInfoData, []Warning) {
	c := r.Row.Chat
	d := SessionInfoData{LocalSession: localSession(r.Row), Versions: sanAll(c.Versions), Models: sanAll(c.Models),
		Branch: san(c.Branch), Log: san(c.Log), LogSize: c.LogSize, BadLines: c.BadLines, Files: []SessionFile{},
		Skipped: sanAll(r.Skipped)}
	for _, f := range r.Files {
		d.Files = append(d.Files, SessionFile{Path: san(f.Path), Size: f.Size, Dir: f.Dir})
	}
	return d, Warnings(r.Warnings)
}

// Message es un mensaje de una conversación. Text y ToolName van TAL CUAL
// están en el registro (no son confiables): quien los muestre los sanea.
type Message struct {
	N         int    `json:"n"`
	Role      string `json:"role"`
	At        string `json:"at"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	ToolName  string `json:"tool_name,omitempty"`
	Truncated bool   `json:"truncated"`
	Sidechain bool   `json:"sidechain"`
}

// SessionShowData es `session show`. total es -1 si no se leyó hasta el
// final; con more, la página siguiente empieza en next.
type SessionShowData struct {
	Session  LocalSession `json:"session"`
	Messages []Message    `json:"messages"`
	Total    int          `json:"total"`
	More     bool         `json:"more"`
	Next     int          `json:"next,omitempty"`
	BadLines int          `json:"bad_lines"`
}

// SessionShow traduce Chats.Show.
func SessionShow(r *app.ChatTranscript) (SessionShowData, []Warning) {
	p := r.Page
	return SessionShowData{Session: localSession(r.Row), Messages: messages(p), Total: p.Total, More: p.More, Next: nextMessage(p),
		BadLines: p.BadLines}, Warnings(r.Warnings)
}

func messages(p domain.Transcript) []Message {
	out := []Message{}
	for _, m := range p.Messages {
		out = append(out, Message{N: m.N, Role: m.Role, At: stamp(m.At), Kind: m.Kind, Text: m.Text,
			ToolName: m.ToolName, Truncated: m.Truncated, Sidechain: m.Sidechain})
	}
	return out
}

// nextMessage es dónde empieza la página siguiente (0 si no hay más).
func nextMessage(p domain.Transcript) int {
	if n := len(p.Messages); p.More && n > 0 {
		return p.Messages[n-1].N + 1
	}
	return 0
}

// ServerChatShowData es `server chat show`: como session show, con la
// conversación guardada y la versión que se leyó.
type ServerChatShowData struct {
	Server   string      `json:"server"`
	Space    string      `json:"space"`
	Team     bool        `json:"team"`
	Chat     StoredChat  `json:"chat"`
	Version  ChatVersion `json:"version"`
	Messages []Message   `json:"messages"`
	Total    int         `json:"total"`
	More     bool        `json:"more"`
	Next     int         `json:"next,omitempty"`
	BadLines int         `json:"bad_lines"`
}

// ServerChatShow traduce ServerContent.ShowChat.
func ServerChatShow(r *app.ServerChatTranscript) ServerChatShowData {
	p := r.Page
	return ServerChatShowData{Server: r.Server, Space: r.Space, Team: r.Team, Chat: storedChat(r.Chat), Version: chatVersion(r.Version),
		Messages: messages(p), Total: p.Total, More: p.More, Next: nextMessage(p), BadLines: p.BadLines}
}

// TrashLine es una conversación en la papelera. expires_at "" = no caduca.
// state es ok, incomplete o conflict; con los dos últimos, in_place, missing
// y conflicts dicen qué (rutas relativas a la cuenta), y no caduca sola.
type TrashLine struct {
	ID       string      `json:"id"`
	Tool     string      `json:"tool"`
	Account  string      `json:"account"`
	Session  string      `json:"session"`
	Title    string      `json:"title"`
	Project  ChatProject `json:"project"`
	LastUsed string      `json:"last_used"`
	Trashed  string      `json:"trashed_at"`
	Expires  string      `json:"expires_at"`
	Size     int64       `json:"size"`
	State    string      `json:"state"`
	InPlace  []string    `json:"in_place,omitempty"`
	Missing  []string    `json:"missing,omitempty"`
	Conflict []string    `json:"conflicts,omitempty"`
}

func trashLine(e domain.TrashEntry) TrashLine {
	return TrashLine{ID: e.ID, Tool: string(e.Tool), Account: san(e.Account), Session: san(e.Chat), Title: san(e.Title),
		Project: ChatProject{Name: san(domain.ProjectName(e.Cwd)), Cwd: san(e.Cwd)}, LastUsed: stamp(e.LastUsed),
		Trashed: stamp(e.At), Expires: stamp(e.Expires()), Size: e.Size,
		State: e.State(), InPlace: sanAll(e.Check.InPlace), Missing: sanAll(e.Check.Missing), Conflict: sanAll(e.Check.Conflicts)}
}

func trashLines(es []domain.TrashEntry) []TrashLine {
	out := []TrashLine{}
	for _, e := range es {
		out = append(out, trashLine(e))
	}
	return out
}

// KeptSession es una conversación que `session prune` deja donde está.
type KeptSession struct {
	LocalSession
	Reason string `json:"reason"` // chat_open, chat_handed_off, chat_changed o unsupported
}

// SessionTrashData es `session rm` y `session prune`: con dry_run, sessions
// son las que se moverían y moved va vacío.
type SessionTrashData struct {
	DryRun   bool           `json:"dry_run"`
	Sessions []LocalSession `json:"sessions"`
	Moved    []TrashLine    `json:"moved"`
	Kept     []KeptSession  `json:"kept"`
	Size     int64          `json:"size"`
	Expired  int            `json:"expired"` // caducadas que se borraron de paso
}

// SessionTrash traduce Chats.Remove y Chats.Prune.
func SessionTrash(r *app.TrashResult) (SessionTrashData, []Warning) {
	pv := r.Preview
	return SessionTrashData{DryRun: pv.DryRun, Sessions: localSessions(pv.Chats), Moved: trashLines(r.Moved), Kept: kept(pv.Kept),
		Size: pv.Size, Expired: r.Expired}, Warnings(pv.Warnings)
}

func kept(ks []app.KeptChat) []KeptSession {
	out := []KeptSession{}
	for _, k := range ks {
		out = append(out, KeptSession{LocalSession: localSession(k.Row), Reason: ErrorCode(k.Err)})
	}
	return out
}

// TrashListData es `session trash list`.
type TrashListData struct {
	Entries []TrashLine `json:"entries"`
	Size    int64       `json:"size"`
	Expired int         `json:"expired"` // ya caducadas: listar no las borra
	// Broken: no se pueden leer; ni se restauran ni caducan.
	Broken []TrashBroken `json:"broken,omitempty"`
}

// TrashBroken es una entrada de la papelera que no se puede leer.
type TrashBroken struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	Why  string `json:"why"`
}

func brokenOf(bs []domain.TrashBroken) []TrashBroken {
	var out []TrashBroken
	for _, b := range bs {
		out = append(out, TrashBroken{ID: b.ID, Path: san(b.Path), Size: b.Size, Why: san(b.Why)})
	}
	return out
}

// TrashList traduce Chats.Trash.
func TrashList(l *app.TrashList) (TrashListData, []Warning) {
	return TrashListData{Entries: trashLines(l.Entries), Size: l.Size, Expired: l.Expired, Broken: brokenOf(l.Broken)}, Warnings(l.Warnings)
}

// TrashRestoreData es `session trash restore`. aside es dónde quedó lo que
// chocaba (solo con --partial).
type TrashRestoreData struct {
	Restored TrashLine `json:"restored"`
	Aside    []string  `json:"aside,omitempty"`
}

// TrashRestore traduce Chats.Restore.
func TrashRestore(r *app.TrashRestored) (TrashRestoreData, []Warning) {
	return TrashRestoreData{Restored: trashLine(r.Entry), Aside: sanAll(r.Aside)}, Warnings(r.Warnings)
}

// TrashEmptyData es `session trash empty`: con dry_run, entries son las que
// se borrarían.
type TrashEmptyData struct {
	DryRun  bool        `json:"dry_run"`
	Entries []TrashLine `json:"entries"`
	Deleted int         `json:"deleted"`
	Freed   int64       `json:"freed"`
	// Broken: las que no se pueden leer, que también se borran.
	Broken []TrashBroken `json:"broken,omitempty"`
}

// TrashEmpty traduce Chats.EmptyTrash.
func TrashEmpty(r *app.EmptyTrashResult) (TrashEmptyData, []Warning) {
	return TrashEmptyData{DryRun: r.Preview.DryRun, Entries: trashLines(r.Preview.Entries), Deleted: len(r.Deleted), Freed: r.Freed,
			Broken: brokenOf(r.Preview.Broken)},
		Warnings(r.Preview.Warnings)
}

// localPreviewOf traduce las vistas previas de la gestión de conversaciones.
func localPreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.TrashPreview:
		return &Preview{Kind: "session_rm", Sessions: localSessions(v.Chats), Kept: kept(v.Kept), Freed: v.Size, Warnings: Warnings(v.Warnings)}
	case *app.EmptyTrashPreview:
		return &Preview{Kind: "trash_empty", Trash: trashLines(v.Entries), TrashBroken: brokenOf(v.Broken), Freed: v.Size, Warnings: Warnings(v.Warnings)}
	}
	return nil
}

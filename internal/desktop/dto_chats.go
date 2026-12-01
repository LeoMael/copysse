package desktop

// Tipos de Gestión → Conversaciones, con los mismos campos JSON que
// desktop/frontend/src/bridge/chatTypes.ts. Los textos del chat son texto
// plano ya saneado (plain): nunca HTML.

// ChatRef nombra una conversación de este equipo sin ambigüedad.
type ChatRef struct {
	Tool    string `json:"tool"`
	Account string `json:"account"`
	ID      string `json:"id"`
}

// ChatListReq es qué conversaciones se listan (ChatsList) o se limpian
// (StartChatsPrune).
type ChatListReq struct {
	Tool    string `json:"tool"`    // "" = todas
	Account string `json:"account"` // "" = todas
	Project string `json:"project"` // "" = todos
	Open    bool   `json:"open"`    // solo las abiertas
	Sort    string `json:"sort"`    // "" | used | size | created
	// OlderThanDays: sin usar desde hace al menos tantos días (0 = todas).
	OlderThanDays int `json:"olderThanDays"`
}

// OpenChat es el proceso que tiene abierta una conversación (PID 0 = no se
// sabe con certeza).
type OpenChat struct {
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started"`
}

// ChatHandoff es el traspaso de una conversación (Server "" = llegó aquí).
type ChatHandoff struct {
	ID     string `json:"id"`
	Server string `json:"server"`
}

// ChatHub es la copia del servidor según este equipo, sin conectarse.
type ChatHub struct {
	Server      string `json:"server"`
	Team        string `json:"team"`   // "" = tu espacio personal
	Status      string `json:"status"` // up_to_date | local_newer
	StatusLabel string `json:"statusLabel"`
}

// LocalChat es una conversación de este equipo con su estado.
type LocalChat struct {
	ChatRef
	Title    string       `json:"title"`
	Project  string       `json:"project"`
	Cwd      string       `json:"cwd"`
	LastUsed string       `json:"lastUsed"`
	Created  string       `json:"created"`
	Size     int64        `json:"size"`
	Messages int          `json:"messages"`
	State    string       `json:"state"` // open | handed_off | idle
	Archived bool         `json:"archived"`
	Approx   []string     `json:"approx"` // los campos que no son exactos
	Open     *OpenChat    `json:"open"`
	Handoff  *ChatHandoff `json:"handoff"`
	Hub      *ChatHub     `json:"hub"`
	// CanRead y CanRemove: su herramienta sabe enseñar el chat y borrarla.
	CanRead   bool `json:"canRead"`
	CanRemove bool `json:"canRemove"`
	// Resume es la orden para continuarla ("" = está abierta o no se puede).
	Resume string `json:"resume"`
}

// AgentProcess es un agente abierto cuya conversación no se sabe.
type AgentProcess struct {
	Tool    string `json:"tool"`
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started"`
}

// ChatList es el resultado de ChatsList.
type ChatList struct {
	Chats     []LocalChat    `json:"chats"`
	Processes []AgentProcess `json:"processes"`
	Size      int64          `json:"size"`
	Warnings  []Line         `json:"warnings"`
}

// ChatFile es un archivo o una carpeta de una conversación.
type ChatFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Dir  bool   `json:"dir"`
}

// ChatInfo son los datos exactos de una conversación.
type ChatInfo struct {
	Chat     LocalChat  `json:"chat"`
	Versions []string   `json:"versions"`
	Models   []string   `json:"models"`
	Branch   string     `json:"branch"`
	Log      string     `json:"log"`
	LogSize  int64      `json:"logSize"`
	BadLines int        `json:"badLines"`
	Files    []ChatFile `json:"files"`
	Skipped  []string   `json:"skipped"`
	Warnings []Line     `json:"warnings"`
}

// ChatMessage es un mensaje.
type ChatMessage struct {
	N         int    `json:"n"`
	Role      string `json:"role"` // user | assistant | system | tool
	At        string `json:"at"`
	Kind      string `json:"kind"` // text | thinking | tool_use | tool_result | system
	Text      string `json:"text"` // texto plano saneado
	ToolName  string `json:"toolName"`
	Truncated bool   `json:"truncated"`
	Sidechain bool   `json:"sidechain"`
}

// ChatPage es una página de mensajes.
type ChatPage struct {
	Messages []ChatMessage `json:"messages"`
	Total    int           `json:"total"` // -1: no se leyó hasta el final
	More     bool          `json:"more"`
	Next     int           `json:"next"` // dónde empieza la siguiente (0 = no hay más)
	BadLines int           `json:"badLines"`
}

// ChatTranscript es el resultado de ChatShow.
type ChatTranscript struct {
	Chat     LocalChat `json:"chat"`
	Page     ChatPage  `json:"page"`
	Warnings []Line    `json:"warnings"`
}

// TrashedChat es una conversación en la papelera.
type TrashedChat struct {
	ID        string `json:"id"`
	Tool      string `json:"tool"`
	Account   string `json:"account"`
	Chat      string `json:"chat"`
	Title     string `json:"title"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	LastUsed  string `json:"lastUsed"`
	TrashedAt string `json:"trashedAt"`
	ExpiresAt string `json:"expiresAt"` // "" = no caduca
	Size      int64  `json:"size"`
	// Problem dice qué le falta o con qué choca ("" = está entera): se
	// recupera con StartTrashRecover y no caduca sola.
	Problem string `json:"problem"`
}

// ChatTrash es la papelera de conversaciones.
type ChatTrash struct {
	Entries  []TrashedChat `json:"entries"`
	Size     int64         `json:"size"`
	Expired  int           `json:"expired"`
	Broken   int           `json:"broken"` // las que no se pueden leer: solo se borran al vaciar
	Warnings []Line        `json:"warnings"`
}

// TrashEmptyInfo acompaña a la confirmación de peligro trash_empty.
type TrashEmptyInfo struct {
	Titles []string `json:"titles"`
	Size   int64    `json:"size"`
}

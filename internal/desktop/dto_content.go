package desktop

// Tipos de lo guardado en el servidor (DESKTOP_BRIDGE.md, "Ampliación: lo que hay en
// tu servidor"), con los mismos campos JSON que desktop/frontend/src/bridge/
// contentTypes.ts. Los textos de error ya llevan las pistas de la app.

// ServerContent es lo que hay en el servidor (server show): «Trabajando
// allí» y «Guardado allí». Cada bloque lleva su propio error.
type ServerContent struct {
	// Server y Target son el servidor personal ("" si solo hay grupos).
	Server  string        `json:"server"`
	Target  string        `json:"target"`
	Working ServerWork    `json:"working"`
	Spaces  []StoredSpace `json:"spaces"`
	// Accounts y Skills, del espacio personal (vacíos si solo hay grupos).
	Accounts ServerAccounts `json:"accounts"`
	Skills   ServerSkills   `json:"skills"`
}

// ServerAccounts son las cuentas subidas (entregas).
type ServerAccounts struct {
	Deliveries []Delivery `json:"deliveries"`
	Error      string     `json:"error"` // "" = se pudo leer
}

// ServerSkills son las skills subidas.
type ServerSkills struct {
	Size  int64       `json:"size"`
	Exts  []RemoteExt `json:"exts"`
	Error string      `json:"error"` // "" = se pudo leer
}

// ServerWork es «Trabajando allí»: los traspasos de este equipo.
type ServerWork struct {
	Handoffs []HandoffEntry `json:"handoffs"`
	Error    string         `json:"error"` // "" = se pudo leer
}

// StoredSpace es lo guardado en el espacio personal o en un grupo.
type StoredSpace struct {
	Server string       `json:"server"`
	Team   string       `json:"team"`   // "" = un workspace tuyo
	Space  string       `json:"space"`  // el workspace ("" en un grupo)
	Plain  bool         `json:"plain"`  // sin cifrar
	Locked bool         `json:"locked"` // va con frase y aquí no está abierto
	Size   int64        `json:"size"`   // lo que ocupan todas las versiones, cifradas
	Chats  []StoredChat `json:"chats"`
	Error  string       `json:"error"` // "" = se pudo leer
}

// StoredChat es una conversación guardada en el servidor, con su estado
// respecto a este equipo.
type StoredChat struct {
	Tool    string `json:"tool"`
	ID      string `json:"id"`
	Title   string `json:"title"`
	Project string `json:"project"`
	Author  string `json:"author"` // nombre@equipo que la creó (declarado)
	By      string `json:"by"`     // nombre@equipo que subió la última versión (declarado)
	Parent  string `json:"parent"` // de qué conversación es rama ("" = de ninguna)
	Rev     int    `json:"rev"`    // última versión
	// Versions son las que se guardan; Size, la última, y StoredSize, todas
	// (cifradas).
	Versions   int    `json:"versions"`
	Size       int64  `json:"size"`
	StoredSize int64  `json:"storedSize"`
	PushedAt   string `json:"pushedAt"`
	// Status: up_to_date | server_only | local_newer | server_newer |
	// diverged | unknown (no se pudo comparar).
	Status      string `json:"status"`
	StatusLabel string `json:"statusLabel"`
	Note        string `json:"note"` // por qué no se puede traer ("" = se puede)
	// LocalAccount es la cuenta de este equipo donde está ("" = no está aquí).
	LocalAccount string `json:"localAccount"`
	// CanRead: se puede leer (ServerChatShow). CanRemove: se puede borrar del
	// servidor; si no, KeepNote dice por qué.
	CanRead   bool   `json:"canRead"`
	CanRemove bool   `json:"canRemove"`
	KeepNote  string `json:"keepNote"`
}

// ChatVersion es una versión guardada de una conversación.
type ChatVersion struct {
	N           int    `json:"n"`
	PushedAt    string `json:"pushedAt"`
	By          string `json:"by"`
	Size        int64  `json:"size"`
	ToolVersion string `json:"toolVersion"`
	WithMemory  bool   `json:"withMemory"`
}

// ChatVersions son las versiones guardadas, la última primero.
type ChatVersions struct {
	Chat     StoredChat    `json:"chat"`
	Versions []ChatVersion `json:"versions"`
}

// StoredChatRef nombra una conversación guardada en un espacio.
type StoredChatRef struct {
	Server string `json:"server"`
	Team   string `json:"team"` // "" = un workspace tuyo
	Space  string `json:"space"`
	Tool   string `json:"tool"`
	ID     string `json:"id"`
}

// ChatRemoveReq es la petición de StartChatRemove (server chat rm).
type ChatRemoveReq struct {
	Server string `json:"server"`
	Team   string `json:"team"` // "" = un workspace tuyo
	Space  string `json:"space"`
	// IDs: cada una, «id» o «herramienta:id».
	IDs []string `json:"ids"`
}

// ChatRemoveInfo es lo que acompaña a las confirmaciones de peligro
// server_chat_rm y server_ext_rm (ConfirmEvent.Remove).
type ChatRemoveInfo struct {
	Titles []string `json:"titles"`
	// OnlyCopy son los títulos de las que no están en este equipo: la del
	// servidor puede ser la única copia. Las que no se pudieron comparar las
	// cuenta la vista previa.
	OnlyCopy []string `json:"onlyCopy"`
	// Newer son los de las que tienen allí partes que aquí no están.
	Newer []string `json:"newer"`
	Freed int64    `json:"freed"` // bytes que se liberan en el servidor
}

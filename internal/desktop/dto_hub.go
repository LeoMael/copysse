package desktop

// Tipos del servidor propio (DESKTOP_BRIDGE.md, "Ampliación: servidor
// propio"), con los mismos campos JSON que desktop/frontend/src/bridge/
// serverTypes.ts. Ninguno lleva secretos: las frases de paso entran como
// argumentos sueltos de Start* y la de sudo solo por op:input.

// Server es un servidor registrado en este equipo (sin conectarse).
type Server struct {
	Name    string   `json:"name"`
	Target  string   `json:"target"` // usuario@equipo con el que entra copysse
	HubDir  string   `json:"hubDir"`
	Default bool     `json:"default"`
	Spaces  []string `json:"spaces"` // espacios con llave en este equipo
	// Team, si no es "", dice que es el usuario de ese grupo en el servidor
	// (copysse-<grupo>): sale en Servidor → Grupos, no como servidor propio.
	Team string `json:"team"`
	Port int    `json:"port"` // 0 = el de ssh
	// Identity es la llave privada con la que entra ("" = la que elija ssh).
	Identity   string `json:"identity"`
	LastUsed   bool   `json:"lastUsed"`
	Connection string `json:"connection"` // connected | closed | unknown
	// Resolved es a dónde lleva según ssh (null si no se sabe).
	Resolved *SSHDest `json:"resolved,omitempty"`
}

// HubChat es una conversación del servidor o de este equipo con su estado.
type HubChat struct {
	Tool        string `json:"tool"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Project     string `json:"project"` // "" si solo está aquí
	Status      string `json:"status"`  // up_to_date | local_only | server_only | local_newer | server_newer | diverged
	StatusLabel string `json:"statusLabel"`
	Size        int64  `json:"size"`
	By          string `json:"by"` // quién subió la última versión ("" si solo está aquí)
}

// HubList es lo que hay en el espacio personal frente a este equipo.
type HubList struct {
	Server string    `json:"server"`
	Space  string    `json:"space"`
	Chats  []HubChat `json:"chats"`
}

// Delivery es una entrega de cuenta del registro (nunca el secreto).
type Delivery struct {
	Space     string `json:"space"` // el workspace donde está
	ID        string `json:"id"`
	Tool      string `json:"tool"`
	Account   string `json:"account"`
	Mode      string `json:"mode"` // token | creds
	From      string `json:"from"` // nombre@equipo que la subió
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt"`
	Keep      bool   `json:"keep"`
	State     string `json:"state"`  // pending | consumed | expired
	UsedBy    string `json:"usedBy"` // equipos que la instalaron, separados por comas
	// NoPassphrase: se subió sin frase de entrega (no hace falta al instalarla).
	NoPassphrase bool `json:"noPassphrase"`
}

// ServerSetupReq es la petición de StartServerSetup.
type ServerSetupReq struct {
	Admin   string `json:"admin"` // administrador@equipo (con sudo)
	Name    string `json:"name"`  // "" = el del equipo (con Team, <equipo>-<grupo>)
	User    string `json:"user"`  // "" = copysse (con Team, siempre copysse-<grupo>)
	Default bool   `json:"default"`
	// Team prepara el usuario de ese grupo en lugar del personal (server
	// setup --team): sin frase. Member es la etiqueta de la llave ("" = el
	// usuario de este equipo); MemberKey, la llave pública de OTRO miembro
	// (entonces este equipo no se registra); RemoveMember, el que se quita.
	Team         string `json:"team"`
	Member       string `json:"member"`
	MemberKey    string `json:"memberKey"`
	RemoveMember string `json:"removeMember"`
}

// PushReq es la petición de StartPush.
type PushReq struct {
	Server     string   `json:"server"` // "" = el único o el de por defecto
	Tool       string   `json:"tool"`
	Account    string   `json:"account"`
	IDs        []string `json:"ids"` // vacío = todas las que cambiaron (de todos los proyectos)
	WithMemory bool     `json:"withMemory"`
	Team       string   `json:"team"`  // "" = un workspace tuyo; si no, el grupo (push --team)
	Space      string   `json:"space"` // el workspace ("" = el último usado; con team, no vale)
}

// PullReq es la petición de HubList y StartPull.
type PullReq struct {
	Server  string   `json:"server"`
	Tool    string   `json:"tool"` // "" = todas
	Account string   `json:"account"`
	IDs     []string `json:"ids"`   // vacío = todas las nuevas en el servidor (de todos los proyectos)
	Cwd     string   `json:"cwd"`   // "" = la del paquete (se confirma)
	Team    string   `json:"team"`  // "" = un workspace tuyo; si no, el grupo (pull --team)
	Space   string   `json:"space"` // el workspace ("" = el último usado; con team, no vale)
}

// AccountPushReq es la petición de StartAccountPush.
type AccountPushReq struct {
	Space    string `json:"space"` // el workspace ("" = el último usado)
	Server   string `json:"server"`
	Tool     string `json:"tool"`
	Account  string `json:"account"`
	Mode     string `json:"mode"`     // token | creds
	TTLHours int    `json:"ttlHours"` // 1–168; 0 = 24
	Keep     bool   `json:"keep"`
	// NoPassphrase: sin frase de entrega (por defecto, con ella).
	NoPassphrase bool `json:"noPassphrase"`
}

// AccountPullReq es la petición de StartAccountPull.
type AccountPullReq struct {
	Space    string `json:"space"` // el workspace ("" = el último usado)
	Server   string `json:"server"`
	Delivery string `json:"delivery"` // "" = la más reciente pendiente
	Tool     string `json:"tool"`     // "" = la de la entrega
	Account  string `json:"account"`  // "" = la de la entrega si existe aquí; si no, la principal
	// NoPassphrase: la entrega es sin frase (Delivery.NoPassphrase); tiene que
	// coincidir con la de verdad y Delivery no puede ir vacío.
	NoPassphrase bool `json:"noPassphrase"`
}

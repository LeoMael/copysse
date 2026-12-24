package desktop

// Tipos de Servidor → Sesiones y Estado, de leer una conversación guardada y
// del nombre de este equipo, con los mismos campos JSON que
// desktop/frontend/src/bridge/sessionTypes.ts. Lo que dice el servidor es
// declarado.

// CopysseThere es el copysse del servidor respecto al de aquí.
type CopysseThere struct {
	Path    string `json:"path"` // "" = no está
	Version string `json:"version"`
	Here    string `json:"here"`
	State   string `json:"state"` // missing | current | newer | outdated | unknown
	// NeedsUpdate: conviene instalarlo o actualizarlo (StartCopysseUpdate).
	NeedsUpdate bool   `json:"needsUpdate"`
	Warning     string `json:"warning"`
}

// RemoteHandoff es un traspaso que hay en el servidor.
type RemoteHandoff struct {
	ID           string   `json:"id"`
	Tool         string   `json:"tool"`
	Chat         string   `json:"chat"`
	Account      string   `json:"account"`
	Work         string   `json:"work"`
	Project      string   `json:"project"` // "" si lo pasó otro equipo
	Title        string   `json:"title"`   // ídem
	State        string   `json:"state"`   // running | stopped | missing
	Changes      int      `json:"changes"`
	StartedAt    string   `json:"startedAt"`
	LastActivity string   `json:"lastActivity"`
	Here         bool     `json:"here"` // lo pasó este equipo
	From         string   `json:"from"`
	Attach       string   `json:"attach"`
	AttachArgv   []string `json:"attachArgv"`
	Error        string   `json:"error"`
	// Kept y Returned (solo los de este equipo): el trabajo ya volvió y allí se
	// quedó, o falta limpiar el servidor. Unreadable: su estado no se puede
	// leer allí; nada suyo se borra ni se para.
	Kept       bool `json:"kept"`
	Returned   bool `json:"returned"`
	Unreadable bool `json:"unreadable"`
}

// RemoteProc es un proceso del agente en el servidor. Ref lo nombra tal como
// se vio ("" = no se puede parar desde aquí).
type RemoteProc struct {
	Tool    string `json:"tool"`
	PID     int    `json:"pid"`
	Cwd     string `json:"cwd"`
	Started string `json:"started"`
	Ref     string `json:"ref"`
}

// RemoteChat es una conversación que está en el servidor.
type RemoteChat struct {
	Tool     string      `json:"tool"`
	Account  string      `json:"account"`
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Project  string      `json:"project"`
	Cwd      string      `json:"cwd"`
	LastUsed string      `json:"lastUsed"`
	Created  string      `json:"created"`
	Size     int64       `json:"size"`
	Messages int         `json:"messages"`
	State    string      `json:"state"`
	Open     *RemoteProc `json:"open"`
	Handoff  string      `json:"handoff"`
	Ref      string      `json:"ref"` // «herramienta:cuenta:id»
}

// ServerSessions es lo que hay abierto en el servidor.
type ServerSessions struct {
	Server        string          `json:"server"`
	Target        string          `json:"target"`
	Copysse       CopysseThere    `json:"copysse"`
	Missing       string          `json:"missing"` // "" | no_copysse | old_copysse
	Handoffs      []RemoteHandoff `json:"handoffs"`
	Sessions      []RemoteChat    `json:"sessions"`
	Processes     []RemoteProc    `json:"processes"`
	Truncated     bool            `json:"truncated"`
	HandoffsError string          `json:"handoffsError"`
	SessionsError string          `json:"sessionsError"`
}

// AttachCommand es una orden para copiar en una terminal.
type AttachCommand struct {
	Command string   `json:"command"`
	Argv    []string `json:"argv"`
}

// ServerStatus es el estado del servidor.
type ServerStatus struct {
	Server    string       `json:"server"`
	Target    string       `json:"target"`
	User      string       `json:"user"`
	Dedicated bool         `json:"dedicated"`
	CanRoot   bool         `json:"canRoot"`
	Copysse   CopysseThere `json:"copysse"`
	Claude    string       `json:"claude"`
	Codex     string       `json:"codex"`
	Tmux      string       `json:"tmux"`
	Git       string       `json:"git"`
	Free      int64        `json:"free"` // bytes; -1 si no se sabe
	OK        bool         `json:"ok"`   // ninguna comprobación falla
	Checks    []Check      `json:"checks"`
}

// ServerChatReq es qué se lee de una conversación guardada en el servidor.
type ServerChatReq struct {
	Server string `json:"server"`
	Team   string `json:"team"` // "" = un workspace tuyo
	Space  string `json:"space"`
	Tool   string `json:"tool"`
	ID     string `json:"id"`
	Rev    int    `json:"rev"` // 0 = la última
	From   int    `json:"from"`
	Limit  int    `json:"limit"`
}

// ServerChatTranscript es una página de una conversación guardada.
type ServerChatTranscript struct {
	Chat    StoredChat  `json:"chat"`
	Version ChatVersion `json:"version"`
	Page    ChatPage    `json:"page"`
}

// ServerStopInfo acompaña a server_stop y handoff_stop: lo que se para.
type ServerStopInfo struct {
	Handoff string `json:"handoff"` // "" = un proceso suelto
	From    string `json:"from"`
	Here    bool   `json:"here"`
	Tool    string `json:"tool"`
	Title   string `json:"title"`
	PID     int    `json:"pid"`
	Started string `json:"started"`
	Cwd     string `json:"cwd"`
}

// DeliveryInfo acompaña a no_delivery_passphrase, keep_no_passphrase y
// unverified_delivery. From y CreatedAt son lo que dice el registro: sin frase
// no se pueden comprobar.
type DeliveryInfo struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	CreatedAt string `json:"createdAt"`
	Server    string `json:"server"`
	Tool      string `json:"tool"`
	Account   string `json:"account"`
	Mode      string `json:"mode"`
	ExpiresAt string `json:"expiresAt"`
	Keep      bool   `json:"keep"`
}

// DeviceInfo es el nombre fijo de este equipo y los que tuvo antes.
type DeviceInfo struct {
	Name      string   `json:"name"`
	Aliases   []string `json:"aliases"`
	CreatedAt string   `json:"createdAt"`
}

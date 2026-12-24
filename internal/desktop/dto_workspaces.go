package desktop

// Tipos de los workspaces, lo suelto y el resumen del servidor
// (DESKTOP_BRIDGE.md), con los mismos campos JSON que bridge/workspaceTypes.ts.

// Workspace es uno de los del servidor.
type Workspace struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"` // personal | workspace
	Encrypted bool   `json:"encrypted"`
	Open      bool   `json:"open"` // se puede leer en este equipo
	// Downgraded: aquí se vio con frase y ahora sale sin cifrar; no se usa.
	Downgraded bool   `json:"downgraded"`
	PlainOK    bool   `json:"plainOk"` // ya se aceptó subir a él sin cifrar
	LastUsed   bool   `json:"lastUsed"`
	CreatedAt  string `json:"createdAt"`
	Objects    int    `json:"objects"`
	Size       int64  `json:"size"`
	Accounts   int    `json:"accounts"`
	Chats      *int   `json:"chats,omitempty"`
	Skills     *int   `json:"skills,omitempty"`
	Error      string `json:"error"` // por qué no se pudo contar lo de dentro
}

// LooseTotal es cuánto hay suelto.
type LooseTotal struct {
	Items int   `json:"items"`
	Size  int64 `json:"size"`
}

// WorkspaceList son los workspaces de un servidor.
type WorkspaceList struct {
	Server     string      `json:"server"`
	Last       string      `json:"last"`
	Workspaces []Workspace `json:"workspaces"`
	Loose      *LooseTotal `json:"loose"`
}

// LooseItem es algo suelto. Con frase, solo se sabe lo que el servidor ve.
type LooseItem struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // chat | skill | account
	Mode      string `json:"mode"` // passphrase | plain
	Label     string `json:"label"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt,omitempty"`
	Tool      string `json:"tool,omitempty"`
	Title     string `json:"title,omitempty"`
	Project   string `json:"project,omitempty"`
	By        string `json:"by,omitempty"`
}

// LoosePushReq es la petición de StartLoosePush.
type LoosePushReq struct {
	Server  string `json:"server"`
	Kind    string `json:"kind"`
	Plain   bool   `json:"plain"`
	Label   string `json:"label"` // solo con una cosa
	Tool    string `json:"tool"`
	Account string `json:"account"`
	// IDs son las conversaciones; Refs, las skills.
	IDs         []string `json:"ids"`
	WithMemory  bool     `json:"withMemory"`
	Refs        []ExtRef `json:"refs"`
	WithSecrets bool     `json:"withSecrets"`
	// Mode, TTLHours y Keep son de una cuenta.
	Mode     string `json:"mode"`
	TTLHours int    `json:"ttlHours"`
	Keep     bool   `json:"keep"`
}

// LoosePullReq es la petición de StartLoosePull.
type LoosePullReq struct {
	Server      string `json:"server"`
	ID          string `json:"id"`
	Tool        string `json:"tool"` // "" = la suya
	Account     string `json:"account"`
	Cwd         string `json:"cwd"`
	Replace     bool   `json:"replace"`
	AllowPlugin bool   `json:"allowPlugin"`
}

// SummarySessions es lo que hay abierto en el servidor.
type SummarySessions struct {
	Handoffs  int    `json:"handoffs"`
	Open      int    `json:"open"`
	Processes int    `json:"processes"`
	Missing   string `json:"missing"`
}

// SummaryStatus es cómo está el servidor.
type SummaryStatus struct {
	CopysseState string `json:"copysseState"`
	User         string `json:"user"`
	Dedicated    bool   `json:"dedicated"`
	CanRoot      bool   `json:"canRoot"`
}

// SummaryAccounts son las cuentas subidas (Expired null: no se sabe).
type SummaryAccounts struct {
	Pending int  `json:"pending"`
	Expired *int `json:"expired"`
}

// SummaryTeam es un grupo de este equipo y su servidor.
type SummaryTeam struct {
	Team   string `json:"team"`
	Server string `json:"server"`
}

// ServerSummary es el resumen. Lo que no se pudo mirar va a null y su motivo,
// en Errors (workspaces, loose, sessions, status).
type ServerSummary struct {
	Server     string            `json:"server"`
	Connection string            `json:"connection"`
	Workspaces []Workspace       `json:"workspaces"`
	Loose      *LooseTotal       `json:"loose"`
	Teams      []SummaryTeam     `json:"teams"`
	Sessions   *SummarySessions  `json:"sessions"`
	Status     *SummaryStatus    `json:"status"`
	Accounts   SummaryAccounts   `json:"accounts"`
	Errors     map[string]string `json:"errors"`
}

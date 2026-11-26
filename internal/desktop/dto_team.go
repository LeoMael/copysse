package desktop

// Tipos de los grupos (DESKTOP_BRIDGE.md, "Ampliación: servidor propio,
// fase 2"), con los mismos campos JSON que desktop/frontend/src/bridge/
// teamTypes.ts. Ninguno lleva secretos: la frase del grupo entra como
// argumento suelto de StartTeamInit y StartTeamJoin.

// TeamEntry es un grupo de los servidores de grupo registrados aquí (team ls).
type TeamEntry struct {
	Team    string   `json:"team"`
	Server  string   `json:"server"` // el servidor del grupo en este equipo
	Target  string   `json:"target"` // copysse-<grupo>@equipo
	Joined  bool     `json:"joined"` // este equipo tiene la llave del grupo
	Members []string `json:"members"`
	Chats   int      `json:"chats"`
	// Consent: el consentimiento de este equipo para compartir con el grupo
	// (sin él, subir al grupo falla con ErrNoConsent).
	Consent bool `json:"consent"`
	// Error: no se pudo leer este grupo; los demás se listan igual.
	Error string `json:"error"`
}

// TeamInitReq es la petición de StartTeamInit (crear un grupo).
type TeamInitReq struct {
	Team string `json:"team"`
	Name string `json:"name"` // tu nombre en el grupo ("" = tu usuario de este equipo)
	// Admin, si no es "", prepara antes el usuario del grupo en el servidor
	// con ese administrador (server setup --team). "" = el servidor del
	// grupo ya está registrado aquí.
	Admin string `json:"admin"`
	// Server: con Admin, cómo se llamará aquí ("" = <equipo>-<grupo>); sin
	// él, el servidor del grupo ("" = el único de ese grupo).
	Server string `json:"server"`
}

// TeamJoinReq es la petición de StartTeamJoin (unirse a un grupo).
type TeamJoinReq struct {
	Team string `json:"team"`
	Name string `json:"name"` // tu nombre en el grupo ("" = tu usuario de este equipo)
	// Host, si no es "", registra antes el usuario del grupo en ese equipo
	// (server add --team: copysse-<grupo>@host) con el nombre Server, que
	// entonces es obligatorio. "" = el servidor del grupo ya está aquí.
	Host   string `json:"host"`
	Server string `json:"server"`
}

// PushPreview es lo que subiría StartPush, sin subir nada (push --dry-run).
type PushPreview struct {
	Server     string        `json:"server"`
	Team       string        `json:"team"` // "" = tu espacio personal
	Chats      []PreviewChat `json:"chats"`
	Behind     int           `json:"behind"` // más nuevas en el servidor: no se suben
	Unchanged  int           `json:"unchanged"`
	WithMemory bool          `json:"withMemory"`
	// Notes (solo en un grupo): quiénes lo leerán (los miembros declarados
	// hoy) y qué pasa con tus instrucciones y la memoria.
	Notes []Line `json:"notes"`
	// Warnings son los avisos ya dibujados: lo que verá el grupo y los
	// posibles secretos (danger) y las herramientas experimentales (warn).
	Warnings []Line `json:"warnings"`
}

// PreviewChat es una conversación de la vista previa. En un grupo lleva el
// detalle de docs/SERVIDOR.md §4.3, con el título y el primer mensaje ya
// tapados si llevaban un posible secreto: nunca el valor.
type PreviewChat struct {
	HubChat
	Modified    string `json:"modified"`    // RFC3339 ("" fuera de un grupo)
	FirstPrompt string `json:"firstPrompt"` // recortado
	// Secrets es «3 llave de AWS (AKIA), 1 lectura de un .env»
	// (present.SecretCounts): solo el tipo y el recuento. "" = ninguno.
	Secrets     string `json:"secrets"`
	SecretLines int    `json:"secretLines"` // líneas con posibles secretos
	// Scrubbed es lo que se tapó en sus registros antes de subirla al grupo
	// («3 registros con tus instrucciones o la memoria, 2 datos de tu
	// cuenta»); "" = nada. Unchecked: copysse no sabe revisarla y viaja tal
	// cual. KeptMemory: van sus instrucciones y memoria (con la memoria).
	Scrubbed   string `json:"scrubbed"`
	Unchecked  bool   `json:"unchecked"`
	KeptMemory int    `json:"keptMemory"`
}

// SSHKeyInfo es la llave pública ssh que usaría copysse en este equipo
// (server key): la que un miembro pasa a quien administra el servidor del
// grupo. La privada nunca cruza el puente.
type SSHKeyInfo struct {
	Found  bool   `json:"found"`  // false: este equipo no tiene ninguna
	Path   string `json:"path"`   // el archivo .pub
	Public string `json:"public"` // "ssh-ed25519 AAAA… copysse", como viaja al servidor
	Type   string `json:"type"`   // "ssh-ed25519", "ssh-rsa"…
}

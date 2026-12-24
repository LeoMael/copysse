package desktop

// Tipos de «Pasar el trabajo al servidor» (DESKTOP_BRIDGE.md, "Ampliación:
// servidor propio, fase 3"), con los mismos campos JSON que
// desktop/frontend/src/bridge/handoffTypes.ts. Ninguno lleva secretos: la
// llave de acceso la lee el caso de uso y viaja por la entrada de ssh.

// HandoffReq es la petición de HandoffPreview y StartHandoff
// (`copysse handoff SERVIDOR [ID]`).
type HandoffReq struct {
	Server  string `json:"server"` // "" = el único o el de por defecto
	Tool    string `json:"tool"`
	Account string `json:"account"`
	// Project es la carpeta del proyecto (obligatoria: la app no tiene
	// carpeta actual); copysse usa la raíz de su repositorio git.
	Project string `json:"project"`
	Chat    string `json:"chat"` // la conversación ("" = la más reciente del proyecto)
	// RemoteAccount es la cuenta del servidor ("" = la principal).
	RemoteAccount string `json:"remoteAccount"`
	Auth          string `json:"auth"`     // auto | none | token
	Snapshot      string `json:"snapshot"` // "" = git si hay repositorio; si no, rsync
	// History: con git, llevar también la historia de la rama (--history);
	// sin ella viaja solo el estado de ahora.
	History bool `json:"history"`
	// Files son los archivos ignorados que se llevan también (--with-file):
	// rutas de este equipo dentro del proyecto. Confirmación de peligro.
	Files []string `json:"files"`
	// Replace reemplaza un traspaso del mismo proyecto que siga allí
	// (--replace). Confirmación de peligro.
	Replace bool `json:"replace"`
}

// ServerRunReq es la petición de StartServerRun (`copysse server run`).
type ServerRunReq struct {
	Server string `json:"server"`
	Space  string `json:"space"` // el workspace ("" con algo suelto)
	// Chat es HERRAMIENTA:ID, con @N otra versión, o el l-ID de algo suelto.
	Chat string `json:"chat"`
	// Account es la cuenta de aquí a la que volverá ("" = la principal).
	Account string `json:"account"`
	// Project es la carpeta del proyecto que se lleva; con NoProject, ninguna.
	Project       string `json:"project"`
	NoProject     bool   `json:"noProject"`
	RemoteAccount string `json:"remoteAccount"`
	Auth          string `json:"auth"` // auto | none | login | token
	// Replace reemplaza el trabajo que siga allí (de peligro).
	Replace bool `json:"replace"`
}

// HandoffPlan es lo que haría StartHandoff (handoff --dry-run): la
// comprobación del servidor y, si nada falla, la vista previa.
type HandoffPlan struct {
	// Ready: ninguna comprobación falla, se puede pasar el trabajo.
	Ready bool `json:"ready"`
	// Busy: ya hay un traspaso de este proyecto en el servidor (se puede
	// reemplazar con replace). NeedsCopysse: falta copysse allí o es más
	// antiguo (StartInstallCopysse).
	Busy         bool    `json:"busy"`
	NeedsCopysse bool    `json:"needsCopysse"`
	Checks       []Check `json:"checks"`
	// Ignored son los archivos que suelen llevar secretos (.env…) y no se
	// llevan si no se eligen en Files (rutas relativas al proyecto).
	Ignored []string `json:"ignored"`
	// Lo demás solo llega con Ready (con algún fallo no hay vista previa).
	Project  string   `json:"project"`
	Root     string   `json:"root"` // la raíz del proyecto en este equipo
	Tool     string   `json:"tool"`
	Chat     string   `json:"chat"`
	Title    string   `json:"title"`
	Snapshot string   `json:"snapshot"` // git | rsync
	History  bool     `json:"history"`  // la foto git lleva la historia de la rama
	Changes  int      `json:"changes"`  // archivos sin commit que viajan (git)
	Files    []string `json:"files"`    // los que se llevan también (rutas relativas)
	Auth     string   `json:"auth"`     // none | token: lo que viajará
	// SharedUser: el usuario del servidor no es dedicado o no se sabe: el
	// agente podrá leer todo lo suyo (op:confirm handoff_shared_user, normal).
	SharedUser    bool   `json:"sharedUser"`
	RemoteAccount string `json:"remoteAccount"`
	WorkDir       string `json:"workDir"` // ~/copysse-work/<proyecto>-<h6>
	// Lines es la vista previa dibujada por present (sin pistas de la CLI);
	// Warnings, sus avisos (p. ej. inicia sesión allí).
	Lines    []Line `json:"lines"`
	Warnings []Line `json:"warnings"`
}

// HandoffEntry es un traspaso en marcha (handoff status).
type HandoffEntry struct {
	ID      string `json:"id"`
	Server  string `json:"server"`
	Project string `json:"project"`
	Root    string `json:"root"` // la carpeta del proyecto en este equipo
	Tool    string `json:"tool"`
	Chat    string `json:"chat"`
	Title   string `json:"title"`
	State   string `json:"state"` // running | stopped | missing
	// StateLabel es el estado en palabras del usuario (present): «en marcha
	// desde hace 2 h · 5 archivos cambiados».
	StateLabel   string `json:"stateLabel"`
	ExitCode     int    `json:"exitCode"` // con stopped; -1 = no se sabe
	StartedAt    string `json:"startedAt"`
	LastActivity string `json:"lastActivity"` // "" = no se sabe
	Changes      int    `json:"changes"`
	ChatSize     int64  `json:"chatSize"`
	Auth         string `json:"auth"`     // none | token: si va la llave
	Snapshot     string `json:"snapshot"` // git | rsync
	// Attach es la orden para ver el agente (ssh -t … tmux attach), lista
	// para copiar; AttachArgv, la misma como argv (para SSHorus).
	Attach     string   `json:"attach"`
	AttachArgv []string `json:"attachArgv"`
	// Returned: ya volvió, pero falta limpiar el servidor (volver otra vez
	// solo limpia).
	Returned bool `json:"returned"`
	// Kept: ya se trajo, pero el servidor se quedó como estaba (la carpeta
	// y la conversación siguen allí en claro): volver otra vez trae lo nuevo
	// y lo limpia.
	Kept bool `json:"kept"`
	// Error: no se pudo preguntar al servidor (el resto llega igual).
	Error string `json:"error"`
}

// HandoffBackReq es la petición de StartHandoffBack (`handoff back`).
type HandoffBackReq struct {
	ID     string `json:"id"`     // el traspaso (HandoffEntry.ID)
	Server string `json:"server"` // "" = el suyo
	// Stop cierra el agente si sigue en marcha, cuando lleve un rato sin
	// actividad (--stop).
	Stop bool `json:"stop"`
	// KeepRemote no limpia el servidor: el trabajo sigue en «En el
	// servidor» (Kept) y otra vuelta lo trae y lo limpia.
	KeepRemote bool `json:"keepRemote"`
	// KeepAuth deja la llave instalada en la cuenta del servidor.
	// Confirmación de peligro keep_auth.
	KeepAuth bool `json:"keepAuth"`
}

// HandoffStarted es lo que trae op:done de StartHandoff.
type HandoffStarted struct {
	ID         string   `json:"id"`
	Server     string   `json:"server"`
	Project    string   `json:"project"`
	Title      string   `json:"title"`
	WorkDir    string   `json:"workDir"`
	Auth       string   `json:"auth"`
	Attach     string   `json:"attach"`
	AttachArgv []string `json:"attachArgv"`
}

// HandoffReturn es lo que trae op:done de StartHandoffBack, también con
// conflictos (en la CLI, el código 4): lo del servidor ya está aquí.
type HandoffReturn struct {
	ID       string `json:"id"`
	Server   string `json:"server"`
	Project  string `json:"project"`
	Root     string `json:"root"` // la carpeta del proyecto en este equipo
	Snapshot string `json:"snapshot"`
	Applied  int    `json:"applied"`
	// Conflicts son los archivos que cambiaron en los dos lados: con marcas
	// de conflicto (git) o con la versión del servidor al lado, en
	// <archivo>.servidor (rsync). Rutas relativas al proyecto.
	Conflicts []string `json:"conflicts"`
	Branch    string   `json:"branch"` // copysse/vuelta-ID: la historia del servidor (git)
	Backup    string   `json:"backup"` // refs/copysse/antes-de-volver/ID/N o la carpeta de respaldo
	// Written (git) es refs/copysse/escrito/ID/N: lo que escribió esta
	// vuelta; se revisa con `git diff --stat Backup Written`.
	Written string `json:"written"`
	Chat    string `json:"chat"`   // replaced | forked | installed | returned
	ForkID  string `json:"forkId"` // con forked: lo de aquí sigue entero con este id
	Cleaned bool   `json:"cleaned"`
	// Held son los archivos del servidor que no se escribieron aquí
	// (ignorados aquí, .gitignore, con secretos, enlaces o submódulos): con
	// git solo están en Branch, salvo lo sensible que el servidor dejó sin
	// commit, que solo está en SensitiveRef; con rsync, en HeldDir. Nunca nil.
	Held    []string `json:"held"`
	HeldDir string   `json:"heldDir"`
	// SensitiveRef (git) es refs/copysse/sensibles/ID: la foto de vuelta con
	// lo sensible que la rama no lleva ("" si no había nada).
	SensitiveRef string `json:"sensitiveRef"`
	// Kept: el servidor se quedó como estaba; el trabajo sigue en «En el
	// servidor». KeepAuth: la llave quedó instalada en la cuenta de allí.
	Kept     bool `json:"kept"`
	KeepAuth bool `json:"keepAuth"`
	// Memory: unchanged | installed | skipped ("" si no trajo memoria).
	Memory string `json:"memory"`
	// SavedSpace y SavedRev: el workspace del que salió y la versión que se
	// guardó en él ("" y 0 si no salió de ninguno o no se pudo).
	SavedSpace string `json:"savedSpace"`
	SavedRev   int    `json:"savedRev"`
	// Warnings son los avisos de la vuelta (p. ej. otras conversaciones de
	// la carpeta de trabajo que se borraron con ella).
	Warnings []Line `json:"warnings"`
}

// HandoffMemory es lo que la memoria del proyecto que vuelve añadiría aquí
// (con la confirmación de peligro memory; «No» trae lo demás sin ella).
type HandoffMemory struct {
	Dir   string   `json:"dir"`   // la carpeta de la memoria del proyecto aquí
	Lines int      `json:"lines"` // líneas nuevas (se cuentan, no se enseñan)
	Files []string `json:"files"` // archivos nuevos (relativos a Dir)
}

package domain

import "time"

// HandoffRecord es un traspaso en marcha, guardado en este equipo (sin
// secretos): lo que hace falta para verlo y para traerlo de vuelta.
type HandoffRecord struct {
	ID      string `json:"id"`
	Server  string `json:"server"`
	Project string `json:"project"`
	Root    string `json:"root"` // raíz local del proyecto
	Cwd     string `json:"cwd"`  // carpeta local de la conversación
	Tool    ToolID `json:"tool"`
	Chat    string `json:"chat"`
	Title   string `json:"title,omitempty"`
	Account string `json:"account"` // cuenta local
	// RemoteAccount es la cuenta del servidor donde sigue el agente.
	RemoteAccount string   `json:"remote_account"`
	Snapshot      Snapshot `json:"snapshot"`
	// ChatSize y ChatSHA son el registro de la conversación al irse (la
	// base: si al volver sigue igual, se reemplaza; si no, rama).
	ChatSize  int64     `json:"chat_size"`
	ChatSHA   string    `json:"chat_sha"`
	Work      string    `json:"work"`
	WorkDir   string    `json:"workdir"` // carpeta de trabajo en el servidor (absoluta)
	Tmux      string    `json:"tmux"`
	Bin       string    `json:"bin"`  // copysse en el servidor
	Auth      string    `json:"auth"` // none | token
	Files     []string  `json:"files,omitempty"`
	StartedAt time.Time `json:"started_at"`
	// MemorySHA es la memoria del proyecto que se fue con la conversación
	// (como ChatSHA: si al volver es otra, se pregunta antes de traerla).
	MemorySHA string `json:"memory_sha,omitempty"`
	// Returned: el trabajo ya volvió aquí, pero falta limpiar el servidor.
	Returned bool `json:"returned,omitempty"`
	// Kept: el trabajo ya volvió aquí, pero el servidor se quedó como estaba
	// (--keep-remote, o el agente siguió trabajando tras empaquetar): otro
	// `handoff back` trae lo que haya de nuevo y lo limpia.
	Kept bool `json:"kept,omitempty"`
	// KeepAuth: una vuelta con --keep-auth no terminó de limpiar el
	// servidor (Returned), y la llave pudo quedar ya instalada allí: la
	// repetición la vuelve a dejar y lo dice, sin preguntar otra vez.
	KeepAuth bool `json:"keep_auth,omitempty"`
	// Origin: salió de una conversación guardada en un workspace (server run);
	// al volver, la versión nueva se guarda también allí.
	Origin *HandoffOrigin `json:"origin,omitempty"`
}

// HandoffOrigin es la conversación guardada de la que sale un traspaso.
type HandoffOrigin struct {
	Server string `json:"server"`
	Space  string `json:"space"`
	Chat   string `json:"chat"` // herramienta:id
	Rev    int    `json:"rev"`
	Object string `json:"object,omitempty"` // el de Rev: si el índice trae otro, es otra línea
}

// HandoffHere es un traspaso visto desde el servidor (handoffs/<id>.json
// del almacén; sin secretos: la llave va en un archivo aparte, 0600).
type HandoffHere struct {
	Spec      HandoffSpec `json:"spec"`
	WorkDir   string      `json:"workdir"`
	Cwd       string      `json:"cwd"`
	Token     bool        `json:"token"` // hay una llave instalada para este traspaso
	StartedAt time.Time   `json:"started_at"`
	// Base (rsync) es el manifiesto con el que llegó el proyecto.
	Base map[string]string `json:"base,omitempty"`
	// Packed es lo que vio la última foto de vuelta (`handoff pack`): si al
	// limpiar el agente cambió algo desde entonces, no se borra nada.
	Packed *HandoffPacked `json:"packed,omitempty"`
	// Sent (rsync) son las rutas que alguna vuelta anterior ya mandó
	// distintas de Base: viajan siempre, porque la base de este equipo puede
	// ser la de cualquiera de esas vueltas (§5.7).
	Sent []string `json:"sent,omitempty"`
	// Unreadable (nunca se guarda): su estado no se pudo leer (dañado, o de
	// otra versión de copysse) y Spec solo lleva su id y lo que se entendiera
	// de lo demás, ya validado. Nada suyo se borra ni se para.
	Unreadable string `json:"-"`
}

// HandoffPacked es el estado del agente al hacer la foto de vuelta.
type HandoffPacked struct {
	Changes  int   `json:"changes"`
	ChatSize int64 `json:"chat_size"`
	// Print es la huella del contenido de la carpeta de trabajo (WorkChanges).
	// "" en un estado de una versión anterior: entonces se compara Changes.
	Print string `json:"print,omitempty"`
}

// WorkChanges es lo que cambió en la carpeta de trabajo desde la foto de ida.
type WorkChanges struct {
	Count int // archivos añadidos, cambiados o borrados
	// Print es la huella del contenido: el árbol de git o el sha256 del
	// manifiesto. Cambia con cualquier cambio, aunque no cambie Count.
	Print string
	// Sent (rsync, solo en Pack) es el nuevo HandoffHere.Sent.
	Sent []string
}

// HandoffLive es el estado del agente de un traspaso (§5.6).
type HandoffLive struct {
	ID           string    `json:"id"`
	State        string    `json:"state"` // running | stopped | missing
	ExitCode     *int      `json:"exit_code,omitempty"`
	LastActivity time.Time `json:"last_activity,omitempty"`
	Changes      int       `json:"changes"`
	ChatSize     int64     `json:"chat_size"`
}

// HandoffBackInfo es la cabecera de `handoff pack`: qué trae la vuelta.
type HandoffBackInfo struct {
	Format   int    `json:"format"`
	ID       string `json:"id"`
	Snapshot string `json:"snapshot"`
	Commit   string `json:"commit,omitempty"` // B (git)
	// Manifest (rsync): el árbol del servidor al volver (ruta → sha256);
	// solo viajan los archivos que no están igual en la base o que ya
	// mandó otra vuelta (HandoffHere.Sent).
	Manifest map[string]string `json:"manifest,omitempty"`
	// Work es lo que vio la foto de vuelta (no viaja: es para Packed).
	Work WorkChanges `json:"-"`
}

// MergeResult es lo que hizo la vuelta en el árbol de trabajo (§5.7).
type MergeResult struct {
	Applied   int      // archivos añadidos, cambiados o borrados
	Conflicts []string // con marcas (git) o guardados como <archivo>.servidor (rsync)
	Branch    string   // rama local con la historia del servidor (git)
	// Backup es lo que había aquí antes: la referencia L de esta vuelta
	// (refs/copysse/antes-de-volver/<id>/<n>, git) o la carpeta de respaldo.
	Backup string
	// Written (git) es el commit W con lo que esta vuelta escribió aquí
	// (refs/copysse/escrito/<id>/<n>): `git diff --stat L W` lo enseña todo,
	// también los archivos nuevos.
	Written string
	// Held son los archivos del servidor que no se escribieron aquí:
	// ignorados aquí, sensibles, .gitignore, --with-file, enlaces,
	// submódulos, detrás de un enlace de aquí o con un nombre reservado.
	// Con git están en la rama de vuelta (Branch), salvo los sensibles que
	// el servidor dejó sin commit, que están solo en SensitiveRef; con
	// rsync, en HeldDir.
	Held    []string
	HeldDir string // carpeta con lo retenido (rsync; "" si no hay)
	// SensitiveRef (git) es refs/copysse/sensibles/<id>: B entero, con lo
	// sensible que la rama de vuelta no lleva ("" si no había nada).
	SensitiveRef string
	// Next es la foto que sirve de base a la próxima vuelta si el traspaso
	// sigue (Kept): con git, B; con rsync, el manifiesto de vuelta.
	Next Snapshot
}

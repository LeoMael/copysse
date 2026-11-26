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
	// Returned: el trabajo ya volvió aquí, pero falta limpiar el servidor.
	Returned bool `json:"returned,omitempty"`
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
	// solo viajan los archivos que no están igual en la base.
	Manifest map[string]string `json:"manifest,omitempty"`
}

// MergeResult es lo que hizo la vuelta en el árbol de trabajo (§5.7).
type MergeResult struct {
	Applied   int      // archivos añadidos, cambiados o borrados
	Conflicts []string // con marcas (git) o guardados como <archivo>.servidor (rsync)
	Branch    string   // rama local con la historia del servidor (git)
	Backup    string   // referencia o carpeta con lo que había aquí antes
}

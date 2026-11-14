package domain

import "time"

// Session es una conversación de una herramienta, ya leída del disco.
// Los textos (Title, FirstPrompt, Cwd) no son confiables: se sanean al mostrarlos.
type Session struct {
	Tool        ToolID
	ID          string
	Title       string
	FirstPrompt string
	Cwd         string
	Versions    []string // versiones de la herramienta que escribieron la sesión
	Size        int64
	ModTime     time.Time
	Running     bool // la herramienta la tiene abierta
	Archived    bool
	Extra       map[string]string // datos propios del adaptador (p. ej. carpeta del proyecto)
}

// Label es el texto con el que se presenta la sesión: el título o, si no
// tiene, el primer mensaje.
func (s Session) Label() string {
	if s.Title != "" {
		return s.Title
	}
	return s.FirstPrompt
}

// Project es la carpeta de trabajo de una o varias sesiones.
type Project struct {
	Cwd  string   // carpeta donde se lanzó la herramienta
	Root string   // raíz del proyecto (git) si la hay
	Git  *GitInfo // nil si no es un repositorio
}

// GitInfo resume el estado del repositorio en el origen.
type GitInfo struct {
	Root     string
	TopLevel string
	Remote   string
	Branch   string
	Head     string
	Dirty    bool
	Unpushed int // -1 si no hay rama remota
}

package domain

import (
	"fmt"
	"strings"
	"time"
)

const (
	// SpaceWorkspace es el tipo (space.json) de un workspace que creó el usuario.
	SpaceWorkspace = "workspace"
	// LooseSpace es el «espacio» de lo suelto: lo que va fuera de un workspace.
	LooseSpace = "@loose"
)

// reservedSpace: los nombres que empiezan así son de copysse.
const reservedSpace = "copysse-"

// ValidWorkspaceName es la forma de un workspace: la de un espacio, sin los
// nombres que usa copysse.
func ValidWorkspaceName(s string) error {
	if !spaceNameRe.MatchString(s) || s[0] == '-' {
		return fmt.Errorf("nombre de workspace no válido %q: usa minúsculas, dígitos y '-' (máx. 32), sin empezar por '-'", s)
	}
	if s == ExtSpace || strings.HasPrefix(s, reservedSpace) {
		return fmt.Errorf("el nombre %q lo usa copysse: elige otro", s)
	}
	return nil
}

// ValidStoreSpace es un espacio del servidor o lo suelto.
func ValidStoreSpace(s string) error {
	if s == LooseSpace {
		return nil
	}
	return ValidSpaceName(s)
}

// WorkspaceInfo es lo que el servidor sabe de un workspace (sin abrirlo).
type WorkspaceInfo struct {
	Name, Kind string
	Encrypted  bool
	CreatedAt  time.Time
	Rev        int
	Objects    int
	Size       int64 // bytes que ocupa
	Creds      int   // entregas de cuenta sin caducar
}

// LooseInfo es lo mismo de lo suelto.
type LooseInfo struct {
	Rev, Objects, Creds int
	Size                int64
}

// WorkspaceMemoFormat es la versión de workspaces.json.
const WorkspaceMemoFormat = 1

// WorkspaceMemo es lo que este equipo recuerda de los workspaces de un
// servidor (<config>/hub/<servidor>/workspaces.json, 0600).
type WorkspaceMemo struct {
	Format int                      `json:"format"`
	Last   string                   `json:"last,omitempty"` // el último usado
	Known  map[string]WorkspaceSeen `json:"known"`
}

// WorkspaceSeen es cómo vio este equipo un workspace.
type WorkspaceSeen struct {
	Encrypted bool `json:"encrypted"`
	// PlainOK: aquí ya se aceptó (plain_space) que lo que se sube va sin cifrar.
	PlainOK   bool      `json:"plain_ok,omitempty"`
	FirstSeen time.Time `json:"first_seen"`
}

// Confirmaciones y avisos de los workspaces y de lo suelto. Todas las
// confirmaciones son de peligro.
const (
	// ConfirmPlainSpace: crear un workspace sin cifrar, o subir por primera vez
	// desde este equipo a uno.
	ConfirmPlainSpace = "plain_space"
	// ConfirmSpaceRm: borrar un workspace entero, para todos los equipos.
	ConfirmSpaceRm = "space_rm"
	// ConfirmLoosePlain: subir algo suelto sin cifrar.
	ConfirmLoosePlain = "loose_plain"
	// ConfirmLooseRm: borrar algo suelto del servidor.
	ConfirmLooseRm = "loose_rm"
	// WarnPlainUnverified: lo que se baja de un sitio sin cifrar no prueba quién
	// lo dejó.
	WarnPlainUnverified = "plain_unverified"
)

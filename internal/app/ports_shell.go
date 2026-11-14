package app

import (
	"context"

	"copysse/internal/domain"
)

// ShellFunction es una función de shell generada para una cuenta.
type ShellFunction struct {
	Account domain.Account
	Command string // nombre de la función
	Home    string // carpeta que fija ("" = la que haya en el entorno)
}

// ShellLister lista las funciones que se generan y avisa si alguna tapa un
// ejecutable (lo implementa infra/shell; dependencia explícita de Accounts,
// ShellSetup y Doctor).
type ShellLister interface {
	ShellFunctions(accs []domain.Account) ([]ShellFunction, error)
	// ShadowWarning es "" o el aviso de que la función cmd tapará un
	// ejecutable del PATH.
	ShadowWarning(cmd string) string
}

// ShellRC instala en el archivo de arranque del shell la línea que carga
// las funciones de copysse.
type ShellRC interface {
	// DefaultRC es el archivo de arranque según el shell del usuario.
	DefaultRC() (string, error)
	// PlanRC lee rc y describe el cambio; no escribe nada.
	PlanRC(ctx context.Context, rc string) (*RCPlan, error)
	// ApplyRC escribe el cambio (con respaldo del archivo anterior).
	ApplyRC(ctx context.Context, p *RCPlan) (*RCResult, error)
}

// RCPlan es el cambio de un archivo de arranque. State es opaco: solo lo
// lee la implementación de ShellRC.
type RCPlan struct {
	RC      string // archivo indicado
	Line    string // línea de copysse
	Shell   string // zsh, bash o pwsh
	Present bool   // ya hay una línea de copysse (se reemplaza)
	Current bool   // ya está la línea actual: no hay nada que hacer
	// Files son todos los archivos que se escriben (RC el primero): en
	// Windows, el perfil de cada edición de PowerShell. Vacío = solo RC.
	Files []string
	State any
}

// RCResult resume la escritura de un archivo de arranque.
type RCResult struct {
	Backup  string   // copia del archivo anterior; "" si no existía
	Backups []string // todas las copias, si se escribió más de un archivo
	Changed bool
}

// AuthModeRecorder guarda en el registro cómo inició sesión una cuenta y
// regenera las funciones de shell (lo implementa Accounts).
type AuthModeRecorder interface {
	RecordAuthMode(ctx context.Context, acc domain.Account, mode domain.AuthMode) ([]string, error)
}

// TokenGenerator es opcional en el Tool: genera un token de larga duración
// de forma interactiva (p. ej. `claude setup-token`). La herramienta lo
// muestra; copysse lo pide después.
type TokenGenerator interface {
	GenerateToken(ctx context.Context, acc domain.Account) error
	// TokenSetupIntro explica, antes de generar, qué hace el generador y
	// qué permite el token (texto en español, varias líneas; sin la cuenta:
	// present la pone delante).
	TokenSetupIntro(acc domain.Account) string
}

// TokenCommander es opcional en el Tool: la orden que genera el token en una
// terminal (p. ej. ["claude", "setup-token"]), para quien no puede ejecutar
// GenerateToken de forma interactiva (la app de escritorio la muestra).
type TokenCommander interface {
	TokenCommand(acc domain.Account) []string
}

// AuthModesDescriber es opcional en el Tool: explica, para la ayuda de
// `copysse auth`, qué significa cada modo (token, creds) en la herramienta
// (texto en español, varias líneas, ya sangrado).
type AuthModesDescriber interface {
	AuthModes() string
}

// TokenPather da la ruta del archivo de token de una cuenta, para mostrarla
// y revisar sus permisos (lo implementa el TokenStore de infra/secret). Es
// la única declaración: infra/shell y Doctor usan esta.
type TokenPather interface {
	Path(tool domain.ToolID, account string) (string, error)
}

// FileRemover borra un archivo (p. ej. el secreto ya importado).
type FileRemover interface {
	Remove(ctx context.Context, path string) error
}

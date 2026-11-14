package app

import (
	"context"
	"slices"

	"copysse/internal/domain"
)

// LauncherInstaller mantiene los lanzadores de las cuentas en la carpeta de
// comandos del usuario (~/.local/bin; en Windows %USERPROFILE%\.local\bin):
// un `claude2` (claude2.exe en Windows) por cada cuenta extra, que abre la
// herramienta con esa cuenta desde cualquier terminal o IDE, no solo desde
// un shell que cargue las funciones de copysse (lo implementa
// infra/launcher). Nunca crea uno con el nombre de la herramienta a secas.
type LauncherInstaller interface {
	// SyncLaunchers crea, actualiza y quita los lanzadores para que
	// coincidan con accs (todas las cuentas registradas). Solo quita los
	// que creó copysse.
	SyncLaunchers(ctx context.Context, accs []domain.Account) (*LauncherReport, error)
	// LauncherStatus dice qué lanzadores de accs faltan, sin escribir nada.
	LauncherStatus(ctx context.Context, accs []domain.Account) (*LauncherReport, error)
}

// LauncherReport es el estado (o el resultado) de los lanzadores.
type LauncherReport struct {
	BinDir   string   // carpeta de los lanzadores
	Commands []string // comandos que deberían tener lanzador
	Missing  []string // de ellos, los que faltan o están desactualizados
	Written  []string // archivos escritos (SyncLaunchers)
	Removed  []string // lanzadores quitados (SyncLaunchers)
	Warnings []domain.Warning
}

// Ready indica que todos los comandos tienen su lanzador al día.
func (r *LauncherReport) Ready() bool { return r != nil && len(r.Missing) == 0 }

// Has indica si cmd es uno de los comandos con lanzador al día.
func (r *LauncherReport) Has(cmd string) bool {
	return r != nil && slices.Contains(r.Commands, cmd) && !slices.Contains(r.Missing, cmd)
}

// UserPath es el PATH del usuario (lo implementa infra/sys). En Windows se
// puede añadir una carpeta al PATH persistente (HKCU\Environment) tras
// confirmarlo; en el resto de sistemas solo se comprueba y se da la pista.
type UserPath interface {
	// Contains dice si dir ya está en el PATH (persistente en Windows).
	Contains(dir string) (bool, error)
	// CanAdd indica si PlanAdd/ApplyAdd funcionan en este sistema.
	CanAdd() bool
	// PlanAdd describe el cambio (dir al final del PATH); no escribe nada.
	PlanAdd(ctx context.Context, dir string) (*PathPlan, error)
	// ApplyAdd escribe el plan (con respaldo del valor anterior).
	ApplyAdd(ctx context.Context, p *PathPlan) (*PathResult, error)
	// Hint explica cómo añadir dir a mano.
	Hint(dir string) string
}

// PathPlan es el cambio del PATH del usuario. State es opaco: solo lo lee
// la implementación de UserPath.
type PathPlan struct {
	Dir     string
	Old     string
	New     string
	Changed bool // false = dir ya estaba
	State   any
}

// PathResult resume la escritura del PATH.
type PathResult struct {
	Backup  string // copia del valor anterior
	Changed bool
}

// ExecPolicy es la directiva de ejecución de scripts de Windows PowerShell,
// que decide si el perfil (y con él las funciones de copysse) se carga (lo
// implementa infra/shell con el Runner; solo en Windows).
type ExecPolicy interface {
	// ExecutionPolicy es lo que dice `Get-ExecutionPolicy` (p. ej.
	// Restricted, RemoteSigned).
	ExecutionPolicy(ctx context.Context) (string, error)
	// AllowLocalScripts ejecuta `Set-ExecutionPolicy -Scope CurrentUser
	// RemoteSigned` (solo afecta al usuario).
	AllowLocalScripts(ctx context.Context) error
}

// PolicyLocker es opcional en ExecPolicy: si una directiva de grupo
// (MachinePolicy o UserPolicy) fija una directiva que impide cargar el
// perfil, su ámbito y valor (scope "" = ninguna). Esas no se pueden cambiar
// sin administrador.
type PolicyLocker interface {
	PolicyLock(ctx context.Context) (scope, value string, err error)
}

// PolicyBlocksProfile indica si la directiva impide cargar un perfil local
// sin firmar (profile.ps1).
func PolicyBlocksProfile(policy string) bool {
	switch policy {
	case "Restricted", "AllSigned":
		return true
	}
	return false
}

// BareStatuser es opcional en el Tool: el estado de la cuenta tal y como lo
// ve la herramienta abierta sin el token de copysse (el `claude` a secas
// desde CMD, un IDE o un shell sin las funciones de copysse).
type BareStatuser interface {
	BareStatus(ctx context.Context, acc domain.Account) (domain.AuthStatus, error)
}

// SessionsRunning es opcional en el Tool: cuántas sesiones de la
// herramienta están abiertas ahora en la carpeta de la cuenta.
type SessionsRunning interface {
	RunningSessions(acc domain.Account) int
}

// TokenForgetter es opcional en el TokenStore: borra el token de la cuenta
// tras respaldarlo y devuelve la ruta del respaldo.
type TokenForgetter interface {
	ForgetToken(ctx context.Context, tool domain.ToolID, account string) (backup string, err error)
}

// AuthModesOrderer es opcional en el Tool: el orden recomendado de los
// modos al llevar el inicio de sesión de acc (el primero es el recomendado;
// p. ej. creds para la principal de Claude en Windows, donde el `claude`
// normal no recibe la llave).
type AuthModesOrderer interface {
	PreferredAuthModes(acc domain.Account) []domain.AuthMode
}

// UserEnv son las variables de entorno persistentes del usuario (en
// Windows, HKCU\Environment; lo implementa infra/sys). Solo se usa para la
// llave de la cuenta principal en Windows ("Usar la llave en todo
// Windows"), siempre tras confirmarlo. Fuera de Windows Supported es false.
type UserEnv interface {
	Supported() bool
	Lookup(name string) (value string, ok bool, err error)
	// Set escribe la variable (REG_SZ) tras respaldar el valor anterior
	// (backup "" si no había) y avisa al sistema.
	Set(name, value string) (backup string, err error)
	// Unset la borra tras respaldarla (backup "" si no existía).
	Unset(name string) (backup string, err error)
}

package app

import (
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Puertos de «pasar el trabajo» (docs/SERVIDOR.md §5 y §6).

// ProjectSnapshots es la foto del proyecto en este equipo (infra/gitsnap).
// Nunca toca el índice ni la rama del usuario.
type ProjectSnapshots interface {
	// Inspect describe la carpeta sin cambiar nada (§5.4: ignored, runtime.*).
	Inspect(ctx context.Context, root string) (*domain.ProjectFacts, error)
	// GitVersion es la versión del git de aquí ("" si no está).
	GitVersion(ctx context.Context) string
	// TakeWith hace la foto que pide want (Kind, History y WithFiles): con
	// git, el commit S (en refs/copysse/handoff/<id>; sin History, sin
	// padre); con rsync, el manifiesto. Los WithFiles no entran en la foto
	// y la que devuelve los conserva (Merge nunca los escribe).
	TakeWith(ctx context.Context, root, id string, want domain.Snapshot) (*domain.Snapshot, error)
	// Write deja en dst lo que viaja: el git bundle de S o el tar del árbol.
	Write(ctx context.Context, root, id string, snap domain.Snapshot, dst string) error
	// Merge trae la vuelta src sin perder nada. Con git ya la ha escrito
	// (plan nil); con rsync devuelve el plan, que ejecuta el Installer.
	// MergeResult.Next es la base de la próxima vuelta si el traspaso sigue.
	Merge(ctx context.Context, root, id string, snap domain.Snapshot, back domain.HandoffBackInfo, src string) (*domain.MergeResult, *fsplan.Plan, error)
	// Drop quita la referencia de la foto de ida.
	Drop(ctx context.Context, root, id string) error
}

// WorkSnapshots es la carpeta de trabajo en el servidor (infra/gitsnap).
type WorkSnapshots interface {
	// Unpack llena la carpeta de trabajo (vacía) con lo que llegó y
	// devuelve el manifiesto base (rsync; nil con git).
	Unpack(ctx context.Context, src, workdir string, spec domain.HandoffSpec) (map[string]string, error)
	// Pack hace la foto de vuelta y deja en dst lo que viaja; en Work, lo
	// que vio (para Packed y, con rsync, el nuevo HandoffHere.Sent).
	Pack(ctx context.Context, h domain.HandoffHere, dst string) (*domain.HandoffBackInfo, error)
	// Changes cuenta los archivos distintos de la foto de ida, con la
	// huella del contenido (la misma que daría Pack).
	Changes(ctx context.Context, h domain.HandoffHere) (domain.WorkChanges, error)
}

// HandoffFacts es lo que dice `handoff inspect` en el servidor.
type HandoffFacts struct {
	Version  string            `json:"version"`
	Bin      string            `json:"bin"`     // copysse allí (ruta absoluta)
	Account  bool              `json:"account"` // la cuenta existe
	LoggedIn bool              `json:"logged_in"`
	Tmux     bool              `json:"tmux_busy"` // ya hay una sesión con ese nombre
	WorkDir  bool              `json:"workdir_busy"`
	Runtimes map[string]string `json:"runtimes,omitempty"`
	// Features es lo que sabe hacer (domain.HandoffFeatures; vacío hasta la
	// v0.3.1, que no lo decía).
	Features []string `json:"features,omitempty"`
}

// HandoffInspect es lo que se pregunta al servidor antes de pasar.
type HandoffInspect struct {
	Bin      string // copysse allí ("" = el de la sonda)
	Tool     domain.ToolID
	Account  string
	Work     string
	Tmux     string
	Runtimes []string
}

// HandoffParts es lo que viaja por la entrada estándar de `handoff accept`.
type HandoffParts struct {
	Snapshot string   // bundle o tar
	Chat     string   // paquete .copysse de la conversación
	Files    []string // --with-file, en el orden de spec.Files
	Token    []byte   // la llave de acceso (nil = ninguna); se pone a cero al enviarla
}

// HandoffAccepted es la respuesta de `handoff accept`.
type HandoffAccepted struct {
	WorkDir string `json:"workdir"`
	Cwd     string `json:"cwd"`
}

// HandoffLink habla con el copysse del servidor (infra/handoff), siempre
// por ssh, con los datos solo por stdin y stdout y los argumentos
// validados.
type HandoffLink interface {
	Inspect(ctx context.Context, s domain.Server, req HandoffInspect) (*HandoffFacts, error)
	Accept(ctx context.Context, s domain.Server, bin string, spec domain.HandoffSpec, p HandoffParts) (*HandoffAccepted, error)
	States(ctx context.Context, s domain.Server, bin string, ids []string) ([]domain.HandoffLive, error)
	// Quit cierra el agente con sus teclas (AgentQuitter) cuando lleva un
	// rato sin actividad.
	Quit(ctx context.Context, s domain.Server, bin, id string) error
	// Pack deja en dir la vuelta (back y chat.copysse) y devuelve su cabecera.
	Pack(ctx context.Context, s domain.Server, bin, id, dir string) (*domain.HandoffBackInfo, error)
	// Clean deja el servidor sin el traspaso. token (--keep-auth) es la
	// llave que se instala allí en la cuenta del traspaso; nil = ninguna. Se
	// manda por stdin y se pone a cero.
	Clean(ctx context.Context, s domain.Server, bin, id string, token []byte) (*HandoffCleaned, error)
	// RefusesEmptyToken dice si el copysse de allí rechaza una llave vacía al
	// limpiar (auditedCopysse). No cambia nada: el id no existe.
	RefusesEmptyToken(ctx context.Context, s domain.Server, bin string) (bool, error)
	// Install sube el binario local a ~/.local/bin/copysse (--install-copysse).
	// Si ya había uno, deja su copia en copysse.prev y, si el nuevo no
	// arranca, la devuelve a su sitio. Con inUse (el que se usa allí), solo
	// si es ese.
	Install(ctx context.Context, s domain.Server, binary, inUse string) (string, error)
	// Attach es la orden (argv entero) para engancharse a la sesión tmux
	// del agente (§5.5), con el mismo endurecimiento que el resto de ssh.
	Attach(s domain.Server, tmux string) []string
}

// HandoffCleaned es la respuesta de `handoff clean`.
type HandoffCleaned struct {
	// Others son las otras conversaciones que había en la carpeta de
	// trabajo (p. ej. tras /clear): se borraron con ella y no vuelven.
	Others int `json:"others"`
	// Skipped son los archivos de la cuenta que la limpieza no tocó porque
	// no son normales o están tras un enlace (p. ej. un history.jsonl de
	// dotfiles): pueden quedar allí líneas del traspaso en claro.
	Skipped []string `json:"skipped,omitempty"`
}

// HandoffRecords guarda los traspasos en marcha de este equipo (o, en el
// servidor, los que llegaron): un JSON 0600 por id, sin secretos.
type HandoffRecords interface {
	List(ctx context.Context) ([]domain.HandoffRecord, error)
	Save(ctx context.Context, r domain.HandoffRecord) error
	Remove(ctx context.Context, id string) error
}

// WirePart es una pieza de lo que viaja: un archivo (Path) o, para lo
// pequeño y secreto, unos bytes en memoria (Data).
type WirePart struct {
	Name string
	Path string
	Data []byte
}

// HandoffWire codifica lo que viaja (infra/handoff): tras una marca, una
// cabecera JSON y piezas con nombre fijo, con topes.
type HandoffWire interface {
	// Read lee de r la cabecera en header y deja cada pieza permitida en
	// dir, con 0600 (devuelve nombre → ruta de las que llegaron).
	Read(r io.Reader, dir string, header any, allowed func(name string) int64) (map[string]string, error)
	Write(w io.Writer, header any, parts []WirePart) error
}

// HandoffSpace es el lado del servidor (infra/handoff): la carpeta de
// trabajo, el estado de cada traspaso y su llave, sin seguir enlaces.
type HandoffSpace interface {
	// HubPath es la ruta absoluta del almacén.
	HubPath(hubDir string) (string, error)
	// Scratch es una carpeta privada para lo que llega (dentro del almacén).
	Scratch(hubDir, id string) (string, func(), error)
	// MakeWork crea ~/copysse-work/<work> vacía (0700); replace quita antes la anterior.
	MakeWork(work string, replace bool) (string, error)
	WorkExists(work string) bool
	RemoveWork(work string) error
	// EnsureDir crea workdir/rel (carpetas de verdad, 0700) y devuelve su ruta.
	EnsureDir(workdir, rel string) (string, error)
	// PutFile copia src a workdir/rel con 0600, sin seguir enlaces.
	PutFile(workdir, rel, src string) error
	// Purge borra lo de p, que tiene que estar dentro de base (la carpeta
	// de la cuenta), sin seguir enlaces. Devuelve lo que no tocó porque no
	// es un archivo normal o está tras un enlace (un aviso, no un error).
	Purge(base string, p SessionPurge) (skipped []string, err error)
	// List los da todos, también los ilegibles (HandoffHere.Unreadable). Con
	// ErrHandoffUnreadable la lista vale igual, pero de alguno no se sabe ni
	// qué conversación es.
	List(hubDir string) ([]domain.HandoffHere, error)
	Load(hubDir, id string) (*domain.HandoffHere, error)
	Save(hubDir string, h domain.HandoffHere) error
	Remove(hubDir, id string) error
	// PutToken guarda la llave del traspaso que llegó en src (0600, aparte
	// del estado) y borra src; TakeToken la lee y borra el archivo en el
	// acto (nil si no hay), y DropToken la borra.
	PutToken(hubDir, id, src string) error
	TakeToken(hubDir, id string) ([]byte, error)
	DropToken(hubDir, id string) error
	// Sweep borra las carpetas temporales (in-*) de un accept o un pack que
	// murió a medias (SIGKILL, OOM); las que no dicen si alguien las usa, si
	// nada cambió en age.
	Sweep(hubDir string, age time.Duration) error
	// Self es la ruta de este copysse (para la orden de tmux).
	Self() (string, error)
}

// TmuxPane es el estado del panel de una sesión tmux.
type TmuxPane struct {
	Exists       bool
	Dead         bool
	ExitCode     int
	LastActivity time.Time
}

// Tmux maneja las sesiones del socket propio (tmux -L copysse -f /dev/null).
type Tmux interface {
	Start(ctx context.Context, name, dir string, argv []string) error
	Pane(ctx context.Context, name string) (TmuxPane, error)
	SendKeys(ctx context.Context, name string, keys []string) error
	Kill(ctx context.Context, name string) error
}

// RuntimeProber dice la versión de cada entorno (node, go…) con la shell de
// login, aquí o en el servidor ("" si no está).
type RuntimeProber interface {
	Versions(ctx context.Context, names []string) map[string]string
}

// AgentExec ejecuta el agente en lugar de este proceso (dentro de tmux),
// con el entorno heredado más env (KEY=VALUE, que gana).
type AgentExec interface {
	Exec(dir string, argv, env []string) error
}

// Piezas de lo que viaja (HandoffWire).
const (
	PartSnapshot = "snapshot"     // bundle de git o tar del árbol (ida)
	PartChat     = "chat.copysse" // la conversación (ida y vuelta)
	PartToken    = "token"        // la llave de acceso (ida, opcional)
	PartBack     = "back"         // bundle o tar de la vuelta
	partFiles    = "files/"       // --with-file: files/0, files/1…
	// MaxWithFiles es cuántos --with-file caben en un traspaso, y
	// MaxWithFile, lo que puede ocupar cada uno.
	MaxWithFiles = 64
	MaxWithFile  = int64(16) << 20
	maxTokenPart = 8 << 10
)

// FilePart es la pieza del --with-file i.
func FilePart(i int) string { return partFiles + strconv.Itoa(i) }

// AcceptParts es el tope de cada pieza de `handoff accept` (0 = no vale).
func AcceptParts(name string) int64 {
	switch name {
	case PartSnapshot:
		return 16 << 30
	case PartChat:
		return 4 << 30
	case PartToken:
		return maxTokenPart
	}
	if rest, ok := strings.CutPrefix(name, partFiles); ok {
		if n, err := strconv.Atoi(rest); err == nil && n >= 0 && n < MaxWithFiles && FilePart(n) == name {
			return MaxWithFile
		}
	}
	return 0
}

// BackParts es el tope de cada pieza de `handoff pack`.
func BackParts(name string) int64 {
	switch name {
	case PartBack:
		return 16 << 30
	case PartChat:
		return 4 << 30
	}
	return 0
}

// AgentQuitter es opcional en el Tool: las teclas que cierran el agente sin
// perder lo escrito, cuando ya terminó su respuesta (§5.7, paso 1).
type AgentQuitter interface {
	QuitKeys() []string
}

// SessionPurger es opcional en el Tool: lo que hay que borrar de la cuenta
// del servidor al volver un traspaso. Solo lo de la carpeta de trabajo cwd
// (que es de copysse): nunca una copia de la conversación id en otro
// proyecto. Sin nada que borrar, una SessionPurge vacía.
type SessionPurger interface {
	SessionPurge(ctx context.Context, acc domain.Account, cwd, id string) (*SessionPurge, error)
}

// SessionPurge es lo que se borra de la cuenta del servidor al volver.
type SessionPurge struct {
	Paths []string     // archivos y carpetas
	Match []PurgeMatch // archivos de una carpeta por el principio y el final de su nombre
	Lines []PurgeLines // líneas de registros compartidos (JSONL) que nombran el traspaso
	// Others son las otras conversaciones de la carpeta de trabajo, que se
	// borran con ella.
	Others []string
}

// PurgeMatch: en la carpeta Dir (no en sus subcarpetas), los archivos
// normales cuyo nombre empieza por Prefix y acaba en Suffix (p. ej. los
// todos/<id>-*.json de Claude). Prefix no puede estar vacío.
type PurgeMatch struct {
	Dir, Prefix, Suffix string
}

// PurgeLines: en el JSONL Path, las líneas cuyo valor en Key es uno de
// Values. Lo demás no se toca, y si nada coincide el archivo no se reescribe.
type PurgeLines struct {
	Path   string
	Key    []string
	Values []string
}

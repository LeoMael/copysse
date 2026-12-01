package app

import (
	"context"
	"slices"
	"time"

	"copysse/internal/domain"
)

// Puertos de la gestión de las conversaciones de este equipo (Chats). Los
// del adaptador son opcionales y se descubren con As.

// ChatCatalog es opcional en el Tool: lista rápida de las conversaciones con
// sus datos de gestión, sin leer enteros los registros grandes (Chat.Approx
// dice qué queda aproximado). Sin él se usa SessionCatalog.
type ChatCatalog interface {
	ListChats(ctx context.Context, acc domain.Account, q SessionQuery) ([]domain.Chat, []domain.Warning, error)
	// FindChats son las conversaciones cuyo id es ref o, con 8 caracteres o
	// más, empieza por ref (también archivadas).
	FindChats(ctx context.Context, acc domain.Account, ref string) ([]domain.Chat, error)
}

// ChatInspector es opcional: los datos exactos de una conversación, leyendo
// su registro entero.
type ChatInspector interface {
	InspectChat(ctx context.Context, acc domain.Account, c domain.Chat) (domain.Chat, error)
}

// ChatOwner es opcional: qué archivos de la cuenta son solo de una
// conversación. Sin él no se puede borrar (ErrUnsupported). Nunca incluye la
// memoria del proyecto ni lo que usa otra conversación. Da lo de cada una de
// cs, en su orden (juntas: ver quién más usa un archivo es una sola pasada).
type ChatOwner interface {
	ChatFiles(ctx context.Context, acc domain.Account, cs []domain.Chat) ([]ChatFiles, error)
	// OwnsPath dice si rel (relativa a la cuenta y con '/') tiene la forma de
	// algo que ChatFiles da como archivo o carpeta (o, con shared, como
	// registro compartido): un manifiesto de la papelera que nombre otra cosa
	// no se restaura. No mira el disco.
	OwnsPath(rel string, shared bool) bool
}

// ChatFiles es lo que pertenece a una conversación. Owned usa las mismas
// listas que la limpieza de un traspaso (SessionPurge).
type ChatFiles struct {
	Log   string // el registro: si no se puede mover, no se mueve nada
	IDs   []string
	Owned SessionPurge
	// Subagents son los ids de IDs que son de sus subagentes, y Apart, los
	// subagentes que dicen ser suyos pero no van con ella (son de otra
	// carpeta).
	Subagents, Apart []string
}

// AgentTracker es opcional: qué procesos son la herramienta y qué
// conversaciones tienen abiertas. Sin E/S en AgentProcess.
type AgentTracker interface {
	AgentProcess(p domain.Process) bool
	// OpenChats recibe los procesos de este usuario que AgentProcess aceptó.
	OpenChats(ctx context.Context, acc domain.Account, procs []domain.Process) ([]domain.OpenChat, error)
}

// TranscriptReader es opcional: lee los mensajes de una conversación. El
// texto va tal cual (no es confiable).
type TranscriptReader interface {
	ReadTranscript(ctx context.Context, acc domain.Account, c domain.Chat, p TranscriptPage) (*domain.Transcript, error)
}

// TranscriptPage es qué mensajes se piden: Limit desde From (1 = el
// primero) o, con From negativo, los últimos -From.
type TranscriptPage struct {
	From, Limit int
}

// ProcessLister da los procesos de este mismo usuario que match acepta (sin
// Cwd ni Files), ya con todo lo que se pueda saber. Nunca los de otros.
type ProcessLister interface {
	Processes(ctx context.Context, match func(domain.Process) bool) ([]domain.Process, error)
}

// HandoffsHere son los traspasos que llegaron a este equipo (lo implementa
// HandoffSpace).
type HandoffsHere interface {
	List(hubDir string) ([]domain.HandoffHere, error)
}

// OwnedFile es un archivo o una carpeta que existe en la cuenta.
type OwnedFile struct {
	Path string // absoluta
	Size int64
	Dir  bool
	Mod  time.Time // de una carpeta, la de su archivo más reciente
}

// OwnedFiles es lo que existe de una SessionPurge. Skipped no se toca: está
// tras un enlace o no es un archivo normal.
type OwnedFiles struct {
	Files   []OwnedFile
	Skipped []string
}

// Same dice si b es lo mismo (rutas, tamaños y fechas).
func (o OwnedFiles) Same(b OwnedFiles) bool {
	return slices.EqualFunc(o.Files, b.Files, func(x, y OwnedFile) bool {
		return x.Path == y.Path && x.Size == y.Size && x.Dir == y.Dir && x.Mod.Equal(y.Mod)
	})
}

// Size es lo que ocupan.
func (o OwnedFiles) Size() int64 {
	var n int64
	for _, f := range o.Files {
		n += f.Size
	}
	return n
}

// TrashPut es una conversación que se mueve a la papelera.
type TrashPut struct {
	Entry domain.TrashEntry // sin Files ni Lines, que los rellena Put
	Files ChatFiles
	// Seen es lo que se enseñó: si ya no es lo mismo, es ErrChatTouched y no
	// se mueve (nil = no se compara).
	Seen *OwnedFiles
	// Check se llama justo antes de mover y otra vez con todo ya movido: un
	// error deshace.
	Check func(context.Context) error
}

// TrashBack es lo que volvió de la papelera.
type TrashBack struct {
	Entry domain.TrashEntry // como estaba en la papelera
	// Aside es lo que no se pudo dejar en su sitio porque hay otra cosa, con
	// la ruta absoluta donde quedó (solo con partial).
	Aside []string
	// Left: en la papelera queda algo que el manifiesto no nombra, en Dir.
	Left bool
	Dir  string
}

// TrashSweep es el resultado de borrar lo caducado.
type TrashSweep struct {
	Deleted int
	// Held pasaron su fecha y no se borran: están incompletas o en conflicto.
	Held int
}

// TrashStore es la papelera de copysse (infra/trash). Ningún método sigue
// enlaces ni sale de la carpeta de la cuenta. Los que escriben cogen un
// candado exclusivo entre procesos: si otro lo tiene, ErrTrashBusy.
type TrashStore interface {
	// Measure dice qué existe de p dentro de base.
	Measure(ctx context.Context, base string, p SessionPurge) (*OwnedFiles, error)
	// Put mueve las conversaciones, todas o ninguna: si algo falla lo
	// deshace. Ninguna se ve en la papelera hasta que están todas.
	Put(ctx context.Context, ps ...TrashPut) ([]domain.TrashEntry, error)
	// List da las entradas, la más reciente primero, y avisos de lo dañado.
	// Nunca borra ninguna.
	List(ctx context.Context) ([]domain.TrashEntry, []domain.Warning, error)
	// Broken son las entradas que no se pueden leer (sin manifiesto o dañado):
	// no salen en List ni caducan.
	Broken(ctx context.Context) ([]domain.TrashBroken, error)
	// Restore la devuelve a base. Nunca pisa: con algo distinto en el destino
	// es ErrTrashConflict y no mueve nada. Con partial devuelve lo que falta
	// y deja lo que choca al lado, con otro nombre.
	Restore(ctx context.Context, id, base string, partial bool) (*TrashBack, error)
	// Delete la borra del todo.
	Delete(ctx context.Context, id string) error
	// Sweep borra las que caducaron (TrashEntry.Expired), vistas caducadas
	// desde hace TrashGrace o más, si están enteras y no chocan.
	Sweep(ctx context.Context, now time.Time) (TrashSweep, error)
}

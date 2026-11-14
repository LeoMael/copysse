package fsplan

import (
	"errors"
	"io"
	"io/fs"
	"time"
)

// Policy dice qué hacer si el destino ya existe.
type Policy int

const (
	// FailIfExists aborta el plan entero (antes de escribir nada) si el
	// destino existe.
	FailIfExists Policy = iota
	// Replace respalda el destino y lo sustituye. En PutTree sustituye la
	// carpeta entera como una unidad.
	Replace
	// SkipIfSame no hace nada si el contenido es idéntico byte a byte; si es
	// distinto, aborta el plan entero con ErrConflict.
	SkipIfSame
	// KeepExisting nunca toca el destino: si es distinto lo informa en
	// Result.Conflicts y sigue con el resto.
	KeepExisting
)

// String devuelve el nombre de la política (para mensajes y pruebas).
func (p Policy) String() string {
	switch p {
	case FailIfExists:
		return "FailIfExists"
	case Replace:
		return "Replace"
	case SkipIfSame:
		return "SkipIfSame"
	case KeepExisting:
		return "KeepExisting"
	}
	return "Policy(?)"
}

// Transform convierte el contenido de un origen en el que se instala. nil
// equivale a copiar los bytes tal cual.
type Transform func(dst io.Writer, src io.Reader) (Stats, error)

// Stats cuenta lo que hicieron las transformaciones (p. ej. líneas con rutas
// reescritas y líneas que no eran JSON válido).
type Stats struct{ Changed, Invalid int }

// Op es una operación de un Plan. Está sellada: solo Put, PutTree,
// AppendMissingLines y MoveToBackup (como valor o como puntero).
type Op interface{ isOp() }

// Put instala en Dst (ruta absoluta) el archivo Src o el contenido en línea
// Data (exactamente uno de los dos; Data vacío pero no nil es un archivo
// vacío), pasando por Transform. Perm 0 = 0600.
type Put struct {
	Dst, Src  string
	Data      []byte
	Perm      fs.FileMode
	Policy    Policy
	Transform Transform
}

// PutTree instala la carpeta Src en Dst. Con Replace la carpeta se sustituye
// entera; con las demás políticas se evalúa archivo a archivo. Transform
// recibe la ruta relativa con '/' y puede devolver nil (copia tal cual).
// Perm 0 = 0600, DirPerm 0 = 0700. Los enlaces simbólicos del origen se
// copian si apuntan a un archivo dentro de Src; si no, se omiten con aviso.
type PutTree struct {
	Dst, Src      string
	Perm, DirPerm fs.FileMode
	Policy        Policy
	Transform     func(rel string) Transform
}

// AppendMissingLines añade a Dst las líneas de Src (o del contenido en línea
// Data; exactamente uno de los dos) que no estén ya (se comparan sin espacios
// a los lados; las vacías se ignoran). Nunca trunca: el contenido nuevo
// empieza por el anterior intacto. Si Dst existe se copia al respaldo antes.
// Si no existe, se crea con ese contenido. Perm 0 = la del archivo
// existente, o 0644.
type AppendMissingLines struct {
	Dst, Src string
	Data     []byte
	Perm     fs.FileMode
}

// MoveToBackup mueve Path (archivo o carpeta, ruta absoluta) al respaldo en
// la fase de respaldo: nunca se borra. Si no existe no hace nada (queda en
// Result.Skipped). Si la instalación falla, se devuelve a su sitio. Ninguna
// otra operación del plan puede escribir en Path, dentro de él ni en una
// carpeta que lo contenga.
type MoveToBackup struct {
	Path string
}

func (Put) isOp()                {}
func (PutTree) isOp()            {}
func (AppendMissingLines) isOp() {}
func (MoveToBackup) isOp()       {}

// Plan es una lista de operaciones que el ejecutor (fsx.Apply) aplica como
// una unidad.
type Plan struct{ Ops []Op }

// ApplyOptions configura la ejecución de un Plan (fsx.Apply).
type ApplyOptions struct {
	// BackupRoot es la carpeta de respaldo (p. ej. de sys.NewBackupDir, que
	// rellena infra/installer si quien llama no la indica).
	// Solo se crea si hace falta respaldar algo; si hace falta y está vacía,
	// Apply falla antes de tocar nada.
	BackupRoot string
	// Now es la fecha que se pone a lo escrito (cero = time.Now()).
	Now time.Time
	// DryRun calcula el resultado sin escribir nada.
	DryRun bool
}

// Result resume lo que hizo (o haría, con DryRun) la ejecución de un Plan.
type Result struct {
	// Written son los destinos instalados (archivos, o carpetas con PutTree
	// y Replace).
	Written []string
	// MovedToBackup son los destinos originales movidos al respaldo
	// (incluidos los de MoveToBackup, que no aparecen en Written). Tras un
	// rollback solo quedan los que no se pudieron devolver a su sitio.
	MovedToBackup []string
	// Conflicts son destinos existentes que impidieron o descartaron la
	// escritura según la política.
	Conflicts []string
	// Skipped son destinos que no cambian (idénticos, sin líneas nuevas) y
	// orígenes omitidos (enlaces simbólicos, archivos especiales).
	Skipped   []string
	BackupDir string
	Stats     Stats

	// CopiedToBackup son destinos copiados al respaldo sin moverlos
	// (AppendMissingLines).
	CopiedToBackup []string
	// Added son las líneas añadidas por cada AppendMissingLines que escribe.
	Added map[string]int
	// Warnings son avisos no fatales, en español.
	Warnings []string
	// RolledBack indica que la instalación falló y se deshizo.
	RolledBack bool
}

var (
	// ErrExists: el destino existe y la política es FailIfExists.
	ErrExists = errors.New("el destino ya existe")
	// ErrConflict: el destino existe con otro contenido y la política es
	// SkipIfSame.
	ErrConflict = errors.New("el destino ya existe con otro contenido")
)

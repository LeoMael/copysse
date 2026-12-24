package app

import (
	"context"
	"io"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ServerRepo guarda los servidores registrados (infra/serverrepo:
// servers.json en la carpeta de configuración, 0600).
type ServerRepo interface {
	ListServers(ctx context.Context) ([]domain.Server, error)
	SaveServer(ctx context.Context, s domain.Server) error
	RemoveServer(ctx context.Context, name string) error
}

// HubObject es un objeto del espacio con el tamaño que fija el índice.
type HubObject struct {
	Name string // sha256 de lo que hay en el servidor
	Size int64
	// Plain: no va cifrado (es un .copysse); se baja a dir/<objeto>.copysse.
	Plain bool
}

// HubReader lee un espacio del servidor sin bloquearlo (infra/hub).
type HubReader interface {
	// Head devuelve HEAD y el índice cifrado al que apunta, ya comprobado
	// contra el sha256 de HEAD (ErrIntegrity si no coincide). Rev 0 y nil
	// si el espacio aún no tiene índice; ErrHubMissing si no existe.
	Head(ctx context.Context, s domain.Server, space string) (domain.HubHead, []byte, error)
	// FetchObjects descarga los objetos a dir/<objeto>.age (0600). Cada uno
	// tiene que llegar con su tamaño y su sha256 antes de dejarlo en dir
	// (ErrIntegrity), y entre todos no pueden pasar de un tope.
	FetchObjects(ctx context.Context, s domain.Server, space string, objs []HubObject, dir string) error
	// SpaceKey devuelve key.age: la identidad envuelta con la frase del espacio.
	SpaceKey(ctx context.Context, s domain.Server, space string) ([]byte, error)
	// ListObjects son los objetos que hay en el espacio, nombre los nombre
	// el índice o no (para borrar al confirmar los que ninguno nombra).
	ListObjects(ctx context.Context, s domain.Server, space string) ([]HubObjectInfo, error)
}

// HubObjectInfo es un objeto que hay en el servidor, con la fecha de su
// subida (cero si el servidor no la sabe).
type HubObjectInfo struct {
	Name     string // sha256 de lo que hay en el servidor
	Plain    bool   // es un .copysse sin cifrar
	Size     int64
	Uploaded time.Time
}

// HubUpload es un archivo local que se sube con su nombre en el servidor.
type HubUpload struct {
	Name string // <sha256>.age, <sha256>.copysse o <caducidad>-<sha256>.age
	Path string // archivo local
}

// HubCommit es una escritura en un espacio: va entera en una sola llamada
// ssh y se aplica con el candado y compare-and-swap sobre BaseRev.
type HubCommit struct {
	BaseRev int
	Index   []byte // índice nuevo, ya cifrado (o no, con PlainIndex)
	// PlainIndex: el índice va sin cifrar (un workspace sin cifrar o lo suelto).
	PlainIndex bool
	IndexSHA   string // sha256 de Index
	Objects    []HubUpload
	Creds      []HubUpload
	Drop       []string // "objects/<sha>.age", "objects/<sha>.copysse" o "credenciales/<nombre>"
}

// HubWriter escribe en un espacio.
type HubWriter interface {
	// Commit devuelve la revisión nueva; ErrHubStale si HEAD ya no es
	// BaseRev y ErrHubLocked si el candado sigue ocupado.
	Commit(ctx context.Context, s domain.Server, space string, c HubCommit) (int, error)
}

// HubAdmin crea, abre y borra el almacén y sus espacios.
type HubAdmin interface {
	Spaces(ctx context.Context, s domain.Server) ([]string, error)
	// InitSpace crea el espacio con su llave envuelta; ErrHubExists si ya existe.
	InitSpace(ctx context.Context, s domain.Server, info domain.SpaceInfo, wrappedKey []byte) error
	SpaceKey(ctx context.Context, s domain.Server, space string) ([]byte, error)
	Purge(ctx context.Context, s domain.Server) error
	FixPerms(ctx context.Context, s domain.Server) error
}

// HubCreds toma y devuelve entregas de cuenta (credenciales/ del espacio).
type HubCreds interface {
	// TakeCred escribe la entrega en w. Sin keep, antes la aparta con un mv
	// atómico para que ningún otro equipo pueda tomarla (un solo uso).
	TakeCred(ctx context.Context, s domain.Server, space, name string, keep bool, w io.Writer) error
	// ReturnCred deshace TakeCred (la instalación falló).
	ReturnCred(ctx context.Context, s domain.Server, space, name string) error
}

// ServerFacts es lo que se observó en el servidor con una sola llamada ssh.
type ServerFacts struct {
	OS, Arch  string
	Tools     map[string]bool   // sh, mkdir, mv, rm, cat, tar, df, date…
	Versions  map[string]string // tmux, git, copysse, claude, codex ("" = no está)
	FreeKB    int64
	HubExists bool
	HubMode   string // permisos de la carpeta del almacén (ls -ld)
	OpenPerms int    // archivos del almacén con permisos para el grupo u otros
	User      string // usuario con el que entra copysse
	UID       string
	Groups    []string
	Sudo      bool // `sudo -n -l` lista privilegios sin pedir contraseña
	// Dedicated: la cuenta lleva en el servidor la marca de copysse (la pone
	// root en `server setup`); false también si no se puede saber.
	Dedicated bool
	// Gate: la orden llegó por la puerta de un grupo (hub.sh con
	// COPYSSE_GATE): el usuario de un grupo solo se registra así (I2).
	Gate bool
	// CopyssePath es dónde está copysse en el servidor ("" = no está).
	CopyssePath string
}

// HubProber observa el servidor (infra/hub).
type HubProber interface {
	Probe(ctx context.Context, s domain.Server) (*ServerFacts, error)
}

// SpaceCipher cifra con la identidad age X25519 de un espacio (infra/secret).
type SpaceCipher interface {
	NewSpaceKey() (identity, recipient string, err error)
	Recipient(identity string) (string, error)
	Seal(recipient string, src io.Reader, dst io.Writer) error
	Open(identity string, src io.Reader, dst io.Writer) error
	// IndexMAC autentica el índice con una llave derivada de la identidad.
	IndexMAC(identity string, body []byte) ([]byte, error)
}

// PassCipher cifra con una frase de paso (scrypt de age, la ruta de
// SecretVault). Los textos en claro se ponen a cero tras usarlos.
type PassCipher interface {
	LockKey(identity, pass string) ([]byte, error)
	UnlockKey(data []byte, pass string) (string, error) // ErrWrongPassphrase
	// LockDelivery cifra la carga de una entrega junto con su sello (id y
	// caducidad), que UnlockDelivery devuelve para compararlo con el índice.
	LockDelivery(p domain.SecretPayload, seal domain.DeliverySeal, pass string) ([]byte, error)
	UnlockDelivery(data []byte, pass string) (domain.SecretPayload, domain.DeliverySeal, error) // ErrWrongPassphrase
	// WrapDelivery es la capa interna de una entrega sin frase: la carga y su
	// sello, autenticados con la identidad del espacio y marcados como «sin
	// frase». No cifra: lo hace la capa de fuera. UnwrapDelivery la abre
	// (ErrIntegrity si no es una de esas o no la hizo quien tiene la llave).
	WrapDelivery(identity string, p domain.SecretPayload, seal domain.DeliverySeal) ([]byte, error)
	UnwrapDelivery(identity string, data []byte) (domain.SecretPayload, domain.DeliverySeal, error)
}

// ObjectFiles prepara y abre en disco local los objetos de un espacio.
type ObjectFiles interface {
	// SealFile cifra src para recipient en dir/<sha256>.age y devuelve el
	// sha256 del cifrado y su tamaño.
	SealFile(recipient, src, dir string) (sha string, size int64, err error)
	// SealBytes es SealFile con un contenido en memoria.
	SealBytes(recipient string, plain []byte, dir, prefix string) (name, path string, err error)
	// StoreFile copia src tal cual en dir/<sha256>.copysse.
	StoreFile(src, dir string) (sha string, size int64, err error)
	// StoreBytes deja data, ya cifrada, en dir/<prefix><sha256>.age.
	StoreBytes(data []byte, dir, prefix string) (name, path string, err error)
	// SealFilePass cifra src solo con la frase en dir/<sha256>.age, y
	// OpenFilePass lo descifra en dst (0600, sin pisar; ErrWrongPassphrase).
	SealFilePass(pass, src, dir string) (sha string, size int64, err error)
	OpenFilePass(pass, src, dst string) error
	// OpenFile descifra src con identity en dst (0600, sin pisar).
	OpenFile(identity, src, dst string) error
}

// LogStat mide el registro principal de un chat (docs/SERVIDOR.md §2.4).
// Con la base medida en este mismo equipo, la prueba "extiende la base"
// de la tabla se reduce a comparar tamaño y sha256: crecer sobre la base y
// reescribirse llevan a lo mismo (subir si el servidor no avanzó; rama si
// avanzó).
type LogStat struct {
	Size int64
	SHA  string // sha256 del archivo entero
}

// LogStatter mide un registro local (infra/hubstate).
type LogStatter interface {
	LogStat(path string) (LogStat, error)
}

// HubState guarda lo que este equipo vio de cada espacio (infra/hubstate).
type HubState interface {
	Load(ctx context.Context, server, space string) (domain.SyncState, error)
	// Update lo vuelve a leer, lo cambia y lo guarda con un candado: dos copysse
	// a la vez no se pisan.
	Update(ctx context.Context, server, space string, change func(*domain.SyncState)) error
}

// SpaceKeys guarda las identidades de los espacios en este equipo (0600,
// con secretwrite).
type SpaceKeys interface {
	// LoadKey devuelve ErrNotConnected si este equipo no tiene la llave.
	LoadKey(ctx context.Context, server, space string) (string, error)
	SaveKey(ctx context.Context, server, space, identity string) error
	KnownSpaces(ctx context.Context, server string) ([]string, error)
	// RemoveServer borra llaves y estado de un servidor y dice cuántas llaves había.
	RemoveServer(ctx context.Context, server string) (int, error)
}

// Tipos de frase de paso.
const (
	PassSpace    = "space"    // la del espacio (envuelve su identidad)
	PassDelivery = "delivery" // la de una entrega de cuenta; nunca se guarda
	PassLoose    = "loose"    // la de lo que se sube suelto; nunca se guarda
	PassPair     = "pair"     // el código de emparejar, de un solo uso
)

// Passphrases pide frases de paso (terminal o --passphrase-stdin).
type Passphrases interface {
	// Passphrase pide una frase; isNew exige el mínimo y, en una terminal,
	// repetirla.
	Passphrase(ctx context.Context, kind string, isNew bool) (string, error)
}

// ProjectProber describe la carpeta de un proyecto de este equipo.
type ProjectProber interface {
	Project(ctx context.Context, dir string) (domain.Project, error)
}

// SessionLogger es opcional: el registro principal de una conversación (el
// .jsonl de Claude, el rollout de Codex), que solo crece.
type SessionLogger interface {
	SessionLog(ctx context.Context, acc domain.Account, id string) (string, error)
}

// ForkPlan es cómo crear una rama sin conexión: el original no se toca.
type ForkPlan struct {
	Install fsplan.Plan
	NewID   string
}

// SessionForker es opcional: copia una conversación con un id nuevo.
type SessionForker interface {
	PlanFork(ctx context.Context, acc domain.Account, id, newID string) (*ForkPlan, error)
}

package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Tool es lo mínimo que implementa cada adaptador.
type Tool interface {
	ID() domain.ToolID
	// Detect busca la herramienta instalada; version es "" si no se sabe.
	Detect(ctx context.Context) (version string, ok bool)
	// Layout describe las carpetas por cuenta; nil si la herramienta no tiene cuentas.
	Layout() AccountLayout
}

// SessionCatalog lee sesiones sin modificar nada.
type SessionCatalog interface {
	// ListSessions devuelve las sesiones de la consulta, de la más reciente a
	// la más antigua, y los avisos no fatales (p. ej. archivos ilegibles que
	// se omitieron).
	ListSessions(ctx context.Context, acc domain.Account, q SessionQuery) ([]domain.Session, []domain.Warning, error)
	// FindSession devuelve todas las sesiones con ese ID (puede haber varias en proyectos distintos).
	FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error)
}

// SessionExporter describe qué empaquetar; no escribe nada.
type SessionExporter interface {
	PlanExport(ctx context.Context, acc domain.Account, req ExportRequest) (*ExportPlan, error)
}

// SessionImporter recibe el paquete ya extraído y verificado y devuelve un
// fsplan.Plan declarativo; no escribe nada.
type SessionImporter interface {
	PlanImport(ctx context.Context, acc domain.Account, src BundleView, req ImportRequest) (*ImportPlan, error)
}

// ProjectImporter es opcional: el importador asocia las sesiones a una
// carpeta de proyecto de este equipo. Si el Tool lo implementa, app valida
// las rutas del manifiesto, resuelve
// ImportRequest.DestCwd una sola vez (--cwd o la del paquete con el $HOME de
// este equipo, siempre como ruta física) y, si sale del paquete, pide
// domain.ConfirmDestCwd ANTES de llamar a PlanImport o PlanNativeImport. El
// adaptador recibe siempre una DestCwd no vacía y ya confirmada, y no vuelve
// a comprobar m.Tool ni las rutas del manifiesto.
type ProjectImporter interface {
	ImportsIntoProject()
}

// LocalHost describe este equipo para traducir la carpeta de proyecto de un
// paquete (importar con un ProjectImporter). Es una dependencia obligatoria
// de Sessions.
type LocalHost interface {
	// HostHome es la carpeta personal de este equipo.
	HostHome() (string, error)
	// RealPath devuelve p absoluta y sin enlaces simbólicos (si no existe,
	// resuelve el tramo más largo que sí existe).
	RealPath(p string) (string, error)
}

// AuthProvider gestiona el inicio de sesión de una cuenta.
type AuthProvider interface {
	Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error)
	// Export arma la carga del secreto (token o credenciales); no la cifra ni
	// la escribe. Los avisos (p. ej. credenciales que se omiten) se muestran
	// antes de confirmar.
	Export(ctx context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, []domain.Warning, error)
	// Import instala una carga ya validada (con respaldo de lo que reemplace).
	Import(ctx context.Context, acc domain.Account, p domain.SecretPayload) (*AuthImportResult, error)
}

// LoginGuider es opcional: explica cómo iniciar sesión a mano en una cuenta
// (texto en español).
type LoginGuider interface {
	LoginGuide(acc domain.Account) string
}

// RevokeGuider es opcional: explica cómo cerrar la sesión de una cuenta y
// qué se puede (o no) revocar en el servidor (texto en español).
type RevokeGuider interface {
	RevokeGuide(acc domain.Account) string
}

// Resumer es opcional: cómo reanudar una sesión. Devuelve la orden (argv[0]
// es el lanzador, normalmente acc.Launcher()) y las variables KEY=VALUE que
// hay que fijar delante (p. ej. la carpeta de la cuenta cuando hace falta);
// nunca cita nada: present.ResumeLine arma la línea para cada shell. Sin
// Resumer (o con argv vacío) no hay pista.
type Resumer interface {
	ResumeArgs(acc domain.Account, id string) (argv []string, env []string)
}

// NativeImporter es opcional: para herramientas que importan con su propia
// CLI en lugar de un fsplan.Plan. Se usa solo si el Tool no es SessionImporter.
type NativeImporter interface {
	// PlanNativeImport describe la importación sin escribir nada.
	PlanNativeImport(ctx context.Context, acc domain.Account, src BundleView, req ImportRequest) (*NativeImportPlan, error)
	// RunNativeImport la ejecuta (el paquete sigue extraído mientras dura).
	RunNativeImport(ctx context.Context, plan *NativeImportPlan) (*NativeImportResult, error)
}

// CredentialSwitcher es opcional: credenciales nativas de una cuenta (p. ej.
// varios proveedores o perfiles) que se pueden listar, activar y cerrar.
type CredentialSwitcher interface {
	Credentials(ctx context.Context, acc domain.Account) ([]domain.Credential, error)
	SwitchCredential(ctx context.Context, acc domain.Account, provider, credID string) error
	LogoutCredential(ctx context.Context, acc domain.Account, provider, credID string) error
}

// AuthLogout es opcional: cierra la sesión de la herramienta en una cuenta.
type AuthLogout interface {
	Logout(ctx context.Context, acc domain.Account) error
}

// AccountLayout describe dónde vive cada cuenta de una herramienta.
type AccountLayout interface {
	// Home es la carpeta de la cuenta; DefaultAccount → la carpeta principal en runtime.
	Home(name string) (string, error)
	// MainHome es la carpeta principal por defecto de la herramienta, sin
	// mirar la variable de entorno (p. ej. ~/.claude aunque
	// CLAUDE_CONFIG_DIR apunte a otra cuenta).
	MainHome() (string, error)
	// EnvVar es la variable que elige la carpeta (CLAUDE_CONFIG_DIR, CODEX_HOME) o "".
	EnvVar() string
}

// AccountProvisioner es opcional: describe qué copiar al crear una cuenta
// nueva (ajustes, hooks…) a partir de otra. No escribe nada.
type AccountProvisioner interface {
	// PlanProvision valida items (claves de ProvisionItems) y describe la copia.
	PlanProvision(ctx context.Context, from, to domain.Account, items []string) (*ProvisionPlan, error)
	// ProvisionItems son las claves que se pueden copiar y las que se copian
	// si no se indica nada.
	ProvisionItems() (all, defaults []string)
}

// ExportEntry es un archivo (o carpeta, que se añade entera) del disco, o
// un contenido en línea, y su ruta dentro del paquete (siempre con '/').
// Exactamente uno de Src y Data (Data vacío pero no nil = archivo vacío).
type ExportEntry struct {
	Src  string
	Data []byte
	Dst  string
	// CutPartialLine descarta una última línea JSONL a medio escribir
	// (sesión abierta mientras se exporta).
	CutPartialLine bool
	// Filter, si no es nil, transforma cada línea (sin el salto) del
	// archivo, o de cada *.jsonl si la entrada es una carpeta, antes de
	// empaquetarla. Si devuelve nil, la línea se quita. Lo aplican igual el
	// escritor del paquete y el detector de
	// secretos, para que lo que se mira sea lo que se sube (ShareScrubber).
	Filter func(line []byte) []byte
}

// Validate exige exactamente uno de Src y Data, y Dst.
func (e ExportEntry) Validate() error {
	switch {
	case e.Dst == "":
		return errors.New("entrada del paquete sin ruta interna")
	case e.Src != "" && e.Data != nil:
		return fmt.Errorf("la entrada %s tiene origen y contenido en línea; solo uno", e.Dst)
	case e.Src == "" && e.Data == nil:
		return fmt.Errorf("la entrada %s no tiene origen ni contenido", e.Dst)
	}
	return nil
}

// ExportPlan es lo que un adaptador quiere empaquetar.
type ExportPlan struct {
	Sessions        []domain.Session
	Entries         []ExportEntry
	Project         domain.Project
	WithMemory      bool // el paquete lleva memoria del proyecto
	WithCheckpoints bool // el paquete lleva checkpoints
	Warnings        []domain.Warning
	// Cleanup, si no es nil, libera lo que el adaptador preparó (p. ej. un
	// volcado temporal). ExportSessions lo llama siempre al terminar.
	Cleanup func() error
}

// TotalSize suma el tamaño de las sesiones del plan.
func (p *ExportPlan) TotalSize() int64 {
	var n int64
	for _, s := range p.Sessions {
		n += s.Size
	}
	return n
}

// ImportPlan es lo que un adaptador quiere instalar.
type ImportPlan struct {
	Install       fsplan.Plan
	Summary       domain.ImportSummary
	Warnings      []domain.Warning
	Confirmations []domain.Confirmation
}

// NativeImportPlan es lo que un NativeImporter quiere importar. State es
// opaco: solo lo lee el adaptador en RunNativeImport.
type NativeImportPlan struct {
	Summary       domain.ImportSummary
	Warnings      []domain.Warning
	Confirmations []domain.Confirmation
	State         any
}

// NativeImportResult resume una importación nativa.
type NativeImportResult struct {
	Written   []string // lo que la herramienta informa como importado
	BackupDir string   // respaldo de lo reemplazado; "" si no hubo
	Warnings  []domain.Warning
}

// ProvisionPlan es lo que se copia al crear una cuenta.
type ProvisionPlan struct {
	Install  fsplan.Plan
	Items    []string // lo que se copia, en el orden mostrado
	Missing  []string // pedido pero ausente en el origen
	Warnings []domain.Warning
	// Seeded explica los archivos iniciales de la cuenta nueva
	// (AccountSeeder), que también van en Install.
	Seeded []string
}

// AuthImportResult resume la instalación de un secreto.
type AuthImportResult struct {
	Mode     domain.AuthMode
	Written  []string // archivos o entradas de llavero escritos
	Backup   string   // copia de lo reemplazado; "" si no había nada
	Warnings []domain.Warning
}

// BundleView es la vista de solo lectura de un paquete ya extraído y verificado.
type BundleView interface {
	Manifest() Manifest
	// Root es la carpeta donde está extraído (para las fuentes de fsplan.Put).
	Root() string
	// Open abre un archivo por su ruta interna ('/' como separador).
	Open(path string) (io.ReadCloser, error)
}

// Manifest es la parte del manifiesto de un paquete que usan los casos de
// uso y los adaptadores. infra/bundle lo traduce a su formato en disco.
type Manifest struct {
	Format int
	// Kind dice qué lleva el paquete: BundleKindConversations (o "", los
	// paquetes anteriores a este campo) o BundleKindExtensions.
	Kind           string
	CopysseVersion string
	CreatedAt      time.Time
	// Anonymous pide a BundleIO.Write un Source sin el nombre del equipo ni
	// la carpeta personal (para otra persona o un grupo). No se guarda.
	Anonymous       bool
	Source          SourceHost
	Tool            domain.ToolID
	ToolVersion     string
	Project         domain.Project
	Sessions        []domain.Session
	WithMemory      bool
	WithCheckpoints bool
	Files           []BundleFile
}

// Tipos de paquete (Manifest.Kind).
const (
	BundleKindConversations = "conversations"
	BundleKindExtensions    = "extensions"
)

// IsExtensions indica que el paquete lleva extensiones, no conversaciones.
func (m Manifest) IsExtensions() bool { return m.Kind == BundleKindExtensions }

// SourceHost es el equipo donde se creó el paquete.
type SourceHost struct {
	OS       string
	Hostname string
	Home     string
}

// BundleFile es un archivo del paquete, ya verificado contra su sha256.
type BundleFile struct {
	Path   string
	Size   int64
	SHA256 string
	Mode   uint32
}

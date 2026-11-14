package app

import (
	"context"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ToolSource da acceso a los adaptadores registrados (tools.Registry).
type ToolSource interface {
	Get(id domain.ToolID) (Tool, bool)
	All() []Tool
}

// BundleIO escribe y extrae paquetes .copysse (infra/bundle).
type BundleIO interface {
	// Write crea dst (sin pisar, 0600) con las entradas y el manifiesto m.
	// Completa m.Format, m.CopysseVersion, m.Source y m.Files. Una entrada
	// cuyo Src es una carpeta se añade con todo su contenido bajo Dst.
	Write(ctx context.Context, dst string, m Manifest, entries []ExportEntry) (*BundleInfo, error)
	// Extract descomprime src en una carpeta temporal nueva, con límites y
	// verificación de sha256. Close borra esa carpeta.
	Extract(ctx context.Context, src string) (ExtractedBundle, error)
}

// OutputChecker dice si ya hay algo en la ruta de salida, para avisar antes
// de confirmar (BundleIO.Write nunca pisa). Es una dependencia obligatoria
// de Sessions.
type OutputChecker interface {
	Exists(ctx context.Context, path string) (bool, error)
}

// ExtractedBundle es un paquete extraído en una carpeta temporal.
type ExtractedBundle interface {
	BundleView
	Close() error
}

// BundleInfo describe un paquete recién escrito.
type BundleInfo struct {
	Path     string
	Size     int64
	Manifest Manifest
	// Warnings son los archivos que el escritor omitió (p. ej. desaparecieron
	// o no se podían leer mientras se empaquetaba).
	Warnings []domain.Warning
}

// Installer ejecuta un fsplan.Plan de forma transaccional (envuelve fsx.Apply).
// Si opts.BackupRoot está vacío, la implementación usa la carpeta de
// respaldos de copysse.
type Installer interface {
	Apply(ctx context.Context, plan fsplan.Plan, opts fsplan.ApplyOptions) (*fsplan.Result, error)
}

// Confirmer contesta las preguntas de confirmación (terminal, TUI o -y).
//
// Si además implementa Reviewer, la app le pasa cada plan completo antes de
// la primera pregunta para que lo muestre con present.Preview.
type Confirmer interface {
	Confirm(ctx context.Context, c domain.Confirmation) (bool, error)
}

// Reviewer es opcional (se descubre en el Confirmer que recibe cada caso de
// uso): muestra un plan.
// Un error cancela la operación.
type Reviewer interface {
	Review(ctx context.Context, p Preview) error
}

// Chooser es opcional (se descubre en el Confirmer, como Reviewer): hace
// una elección entre varias opciones y devuelve el ID de la elegida. Sin
// él, la app pregunta con Confirm si se acepta la opción recomendada.
type Chooser interface {
	Choose(ctx context.Context, c domain.Choice) (optionID string, err error)
}

// AccountCreator crea cuentas para otros casos de uso (lo implementa
// Accounts; Auth lo usa para "agregar como cuenta nueva").
type AccountCreator interface {
	// PlanAdd valida la petición y describe la cuenta sin crear nada (con
	// Name vacío, propone la siguiente de la numeración).
	PlanAdd(ctx context.Context, req AddAccountRequest) (*AccountPreview, error)
	Add(ctx context.Context, req AddAccountRequest, c Confirmer) (*AddAccountResult, error)
}

// AccountLookup traduce un nombre de cuenta a su carpeta (lo implementa
// AccountResolver; Sessions, Auth, Credentials, AccountOverview y Doctor
// dependen de esta interfaz).
type AccountLookup interface {
	// Resolve: "" o DefaultAccount = la principal; otro nombre debe estar registrado.
	Resolve(ctx context.Context, tool domain.ToolID, name string) (domain.Account, error)
	// ListAccounts devuelve la principal y las registradas de la herramienta.
	ListAccounts(ctx context.Context, tool domain.ToolID) ([]domain.Account, error)
}

// AccountRepo guarda el registro de cuentas (accounts.json).
type AccountRepo interface {
	// List devuelve las cuentas registradas de tool ("" = de todas las herramientas).
	List(ctx context.Context, tool domain.ToolID) ([]domain.Account, error)
	Get(ctx context.Context, tool domain.ToolID, name string) (domain.Account, bool, error)
	// DefaultHome es la carpeta de la principal para listarla; no falla
	// aunque la variable de la herramienta apunte a otra cuenta registrada.
	DefaultHome(ctx context.Context, tool domain.ToolID) (string, error)
	Save(ctx context.Context, a domain.Account) error
	Delete(ctx context.Context, tool domain.ToolID, name string) error
	// SetActive fija la cuenta activa de la herramienta (la que abre su
	// comando a secas); "" o DefaultAccount la quita. List y Get marcan la
	// activa con Account.Active.
	SetActive(ctx context.Context, tool domain.ToolID, name string) error
	// SetEmail guarda el último email conocido de la cuenta ("" lo borra; la
	// principal se registra si hacía falta). List y Get lo devuelven en
	// Account.Email.
	SetEmail(ctx context.Context, tool domain.ToolID, name, email string) error
}

// ShellIntegration genera las funciones de shell de las cuentas.
type ShellIntegration interface {
	// Regenerate reescribe los archivos de funciones y devuelve sus rutas.
	Regenerate(ctx context.Context, accs []domain.Account) ([]string, error)
	// Installed indica si el rc/profile del usuario ya carga esas funciones.
	Installed(ctx context.Context) (bool, error)
}

// HomeStore crea, comprueba y archiva carpetas de cuenta.
type HomeStore interface {
	Exists(ctx context.Context, dir string) (bool, error)
	// Create crea la carpeta con permisos 0700; falla si ya existe.
	Create(ctx context.Context, dir string) error
	// Archive mueve la carpeta a una de respaldo nueva y devuelve su ruta.
	Archive(ctx context.Context, dir string) (string, error)
	// Discard deshace un Create: borra la carpeta si no quedó ningún archivo
	// dentro y, si quedó alguno, la archiva. Devuelve el respaldo ("" si se borró).
	Discard(ctx context.Context, dir string) (string, error)
}

// TokenStore guarda los tokens de larga duración por herramienta y cuenta.
// Lo usan los adaptadores de autenticación y Accounts.Remove.
type TokenStore interface {
	HasToken(ctx context.Context, tool domain.ToolID, account string) (bool, error)
	Token(ctx context.Context, tool domain.ToolID, account string) (string, error)
	SetToken(ctx context.Context, tool domain.ToolID, account, token string) error
	DeleteToken(ctx context.Context, tool domain.ToolID, account string) error
}

// SecretVault guarda cargas secretas en archivos cifrados con frase de paso.
type SecretVault interface {
	// Seal cifra p y crea dst (0600, sin pisar). Pide la frase de paso.
	Seal(ctx context.Context, dst string, p domain.SecretPayload) error
	// Unseal lee src ("-" = stdin), pide la frase de paso y descifra.
	Unseal(ctx context.Context, src string) (domain.SecretPayload, error)
}

// Remote es el destino de un envío por ssh.
type Remote struct {
	Host    string
	Account string // cuenta en el equipo remoto
	Bin     string // ruta de copysse allí
}

// Transport lleva una carga a otro equipo (ssh) o la recibe (stdin).
type Transport interface {
	// Describe es la línea de comandos que se ejecutará, para mostrarla.
	Describe(r Remote) string
	Send(ctx context.Context, r Remote, p domain.SecretPayload) error
	Receive(ctx context.Context) (domain.SecretPayload, error)
}

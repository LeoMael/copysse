package app

import (
	"context"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ExtQuery filtra el inventario de extensiones. Los campos vacíos no filtran.
type ExtQuery struct {
	Kinds   []domain.ExtKind
	Origins []domain.ExtOrigin
	// Project es la carpeta de un proyecto cuyas extensiones (.claude/skills,
	// .mcp.json…) también se listan. "" = solo las de la cuenta y el equipo.
	Project string
	// IncludeInfoOnly incluye las que solo se muestran (TransferInfo: skills
	// synced, conectores de claude.ai, extensiones de plugins…).
	IncludeInfoOnly bool
}

// ExtList es el inventario de una cuenta y los avisos no fatales de leerlo
// (archivos ilegibles que se omitieron, frontmatter roto…).
type ExtList struct {
	// Tool y Account son la herramienta y la cuenta listadas (los pone
	// Extensions.List; el adaptador no tiene que rellenarlos).
	Tool     domain.ToolID
	Account  string
	Items    []domain.Extension
	Warnings []domain.Warning
}

// OptCodexAgentsDir es la opción de ExtInstallRequest.Options con la que las
// skills de Codex se instalan en ~/.agents/skills (compartidas por todas sus
// cuentas) en vez de en $CODEX_HOME/skills. La declara la CLI y la lee el
// adaptador de Codex.
const OptCodexAgentsDir = "codex-agents-dir"

// ExtInstallRequest es lo que el usuario pide al instalar extensiones.
type ExtInstallRequest struct {
	// Replace reemplaza (con respaldo) lo que ya existe con el mismo nombre
	// y distinto contenido. Por defecto se conserva lo existente y se avisa.
	Replace bool
	// WithSecrets instala los valores de domain.ExtPayload.Secrets. Sin él,
	// los MCP quedan con ${NOMBRE} y se avisa de qué variables definir.
	WithSecrets bool
	// AllowPlugin instala también las que son plugins (ejecutan código al
	// abrir una sesión), con la confirmación de peligro ext_plugin. Lo decide
	// app: a un ExtensionWriter no le llega ninguna que no se pidiera.
	AllowPlugin bool
	// Scope fuerza el alcance del destino ("" = el natural de cada tipo).
	Scope domain.ExtScope
	// Project es la carpeta del proyecto de destino si Scope es ScopeProject.
	Project string
	// Options son opciones propias de una herramienta (p. ej. OptCodexAgentsDir
	// para escribir en ~/.agents/skills). Un adaptador ignora las que no conoce.
	Options map[string]bool
}

// ExtInstallItem es lo que se hará con una extensión concreta.
type ExtInstallItem struct {
	Key    string
	Kind   domain.ExtKind
	Name   string
	Dest   string // dónde se instala; "" si no se instala
	Action ExtInstallAction
	// Reason explica por qué no se instala o qué cambia (en español).
	Reason string
	// Scope es el alcance donde queda instalada ("" = el de la cuenta). Con
	// ScopeMachine la comparten todas las cuentas de la herramienta y la app
	// avisa de ello.
	Scope domain.ExtScope
	// Cause es el motivo estructurado de una acción ExtKeep (o ExtCausePlugin,
	// de ExtUnsupported): present lo usa para decidir el texto (y si tiene
	// sentido sugerir --replace). Vacío equivale a ExtCauseDiffers. Reason solo
	// añade detalle.
	Cause ExtKeepCause
}

// ExtKeepCause es por qué no se toca el destino de una extensión (ExtKeep).
type ExtKeepCause string

// Motivos de ExtKeep.
const (
	ExtCauseDiffers ExtKeepCause = "differs" // ya existe y es distinta (--replace la reemplaza)
	ExtCauseLink    ExtKeepCause = "link"    // el destino es un enlace simbólico
	ExtCauseBlocked ExtKeepCause = "blocked" // no se puede leer o escribir
	ExtCauseBatch   ExtKeepCause = "batch"   // otra extensión del mismo lote usa ese nombre
)

// ExtInstallAction es el resultado previsto para una extensión.
type ExtInstallAction string

// Acciones previstas.
const (
	ExtInstall     ExtInstallAction = "install"     // se crea
	ExtReplace     ExtInstallAction = "replace"     // se reemplaza con respaldo
	ExtSame        ExtInstallAction = "same"        // idéntica: se omite
	ExtKeep        ExtInstallAction = "keep"        // existe y es distinta: se conserva
	ExtUnsupported ExtInstallAction = "unsupported" // el destino no la admite
)

// ExtInstallSummary resume un plan de instalación para mostrarlo antes de
// confirmar.
type ExtInstallSummary struct {
	Items []ExtInstallItem
}

// ExtInstallPlan es lo que un ExtensionWriter quiere instalar. Install solo
// contiene rutas bajo la carpeta de la cuenta (o del equipo/proyecto, según
// el alcance); nada se escribe hasta que app.Installer lo ejecute.
type ExtInstallPlan struct {
	Install       fsplan.Plan
	Summary       ExtInstallSummary
	Warnings      []domain.Warning
	Confirmations []domain.Confirmation
}

// ExtensionCatalog lista las extensiones de una cuenta sin modificar nada.
// No presenta como "de usuario" las skills de plugins ni las synced.
type ExtensionCatalog interface {
	ListExtensions(ctx context.Context, acc domain.Account, q ExtQuery) (ExtList, error)
}

// ExtensionReader lee extensiones en forma canónica. No escribe nada.
type ExtensionReader interface {
	// ReadExtensions devuelve el contenido de las extensiones pedidas y los
	// avisos no fatales (p. ej. enlaces simbólicos omitidos). Una extensión
	// que no existe, o no en el alcance que pide la referencia, es un error.
	ReadExtensions(ctx context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error)
}

// ExtensionWriter describe cómo instalar extensiones en una cuenta.
type ExtensionWriter interface {
	// PlanExtensionInstall traduce el modelo canónico al formato de la
	// herramienta y devuelve un plan fsplan. No escribe nada. Avisa de lo
	// que pierde (domain.WarnLossy) y pide domain.ConfirmRunsCode si algo
	// ejecuta código. Rechaza nombres y rutas que salgan de su carpeta.
	PlanExtensionInstall(ctx context.Context, acc domain.Account, p []domain.ExtPayload, req ExtInstallRequest) (*ExtInstallPlan, error)
}

// ExtRoot es una carpeta donde una herramienta guarda extensiones del usuario
// de un tipo y alcance: lo que está directamente dentro (una carpeta por
// skill, un .md por command o agent) se puede mover a la papelera.
type ExtRoot struct {
	Dir   string
	Kind  domain.ExtKind
	Scope domain.ExtScope
	// Deep admite también subcarpetas (los commands y agents de Claude).
	Deep bool
}

// ExtensionRemover es opcional: dónde están las extensiones del usuario que
// se pueden borrar (y a dónde puede volver una de la papelera). No incluye
// reglas, plugins, lo sincronizado, lo del producto ni lo de un proyecto. Una
// carpeta que es un enlace (o está dentro de uno) sale también con su ruta
// real. Solo lee.
type ExtensionRemover interface {
	RemovableRoots(ctx context.Context, acc domain.Account) ([]ExtRoot, error)
}

// NativeExtensionInstaller es opcional: para extensiones que se instalan con
// la CLI nativa de la herramienta (plugins) en lugar de un fsplan.Plan. Mismo
// patrón que NativeImporter.
type NativeExtensionInstaller interface {
	// PlanNativeInstall describe la instalación sin escribir nada.
	PlanNativeInstall(ctx context.Context, acc domain.Account, p []domain.ExtPayload, req ExtInstallRequest) (*NativeExtInstallPlan, error)
	// RunNativeInstall la ejecuta.
	RunNativeInstall(ctx context.Context, plan *NativeExtInstallPlan) (*NativeExtInstallResult, error)
}

// NativeExtInstallPlan es lo que un NativeExtensionInstaller quiere instalar.
// State es opaco: solo lo lee el adaptador en RunNativeInstall.
type NativeExtInstallPlan struct {
	Summary       ExtInstallSummary
	Warnings      []domain.Warning
	Confirmations []domain.Confirmation
	State         any
}

// NativeExtInstallResult resume una instalación nativa.
type NativeExtInstallResult struct {
	Installed []string // claves (domain.ExtKey) de lo que la herramienta informa como instalado
	Warnings  []domain.Warning
}

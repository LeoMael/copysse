package domain

// Warning es un aviso para el usuario. Code es estable (para pruebas y para
// la TUI); Text está en español y puede traer datos no confiables, así que se
// sanea al mostrarlo.
type Warning struct {
	Code string
	Text string
}

// Códigos de aviso comunes.
const (
	WarnGeneric         = "generic"
	WarnSessionRunning  = "session_running"   // la sesión está abierta en la herramienta
	WarnVersionMismatch = "version_mismatch"  // versión distinta entre origen y destino
	WarnToolMissing     = "tool_missing"      // la herramienta no está instalada aquí
	WarnExperimental    = "experimental"      // soporte experimental
	WarnSensitive       = "sensitive"         // el contenido puede tener secretos
	WarnCredsShared     = "creds_shared"      // copiar credenciales comparte el refresh token
	WarnInvalidLines    = "invalid_lines"     // líneas no JSON copiadas sin reescribir
	WarnPartial         = "partial"           // operación incompleta
	WarnGitState        = "git_state"         // estado del repo en el origen
	WarnPathUnmapped    = "path_unmapped"     // ruta que no se pudo traducir
	WarnTokenOverride   = "token_override"    // variable de entorno que pisa la sesión
	WarnShellOutOfDate  = "shell_out_of_date" // funciones de shell sin regenerar
	// WarnCrossOS: el paquete viene de otro sistema operativo; la
	// conversación menciona rutas y comandos de ese sistema.
	WarnCrossOS = "cross_os"
	// WarnNotIncluded: se pidió algo (p. ej. --with-memory) que el plan no
	// incluye (la herramienta no lo admite o no hay nada que copiar).
	WarnNotIncluded = "not_included"
	// WarnLaunchPath: el comando con el que el usuario abre la cuenta no
	// usará (o todavía no puede usar) lo que se acaba de instalar.
	WarnLaunchPath = "launch_path"
	// WarnLossy: al traducir una extensión a otra herramienta se pierde algo
	// que el destino no tiene.
	WarnLossy = "lossy"
	// WarnSecrets: la extensión lleva o puede llevar secretos.
	WarnSecrets = "secrets"
	// WarnRunsCode: la extensión ejecuta código al usarse (hooks, MCP stdio,
	// scripts).
	WarnRunsCode = "runs_code"
	// WarnInfoOnly: la extensión solo se muestra; no se puede copiar.
	WarnInfoOnly = "info_only"
	// WarnMachineScope: lo que se instala queda en el equipo, compartido por
	// todas las cuentas de la herramienta, y no en la cuenta elegida.
	WarnMachineScope = "machine_scope"
	// WarnShared: la extensión es del equipo y la comparten todas las cuentas
	// de la herramienta; no pertenece a la cuenta elegida.
	WarnShared = "shared"
	// WarnDiscarded: la herramienta descartaría esta extensión en silencio
	// (o la dejaría sin efecto) tal como está.
	WarnDiscarded = "discarded"
)

// Confirmation es una pregunta que hay que contestar antes de seguir.
// Danger marca las que cambian algo que el usuario no pidió explícitamente
// (p. ej. un destino tomado del paquete): no se aceptan con un "sí" por defecto.
type Confirmation struct {
	ID     string
	Text   string
	Danger bool
}

// Identificadores de confirmación comunes.
const (
	ConfirmApply   = "apply"    // importar / instalar
	ConfirmCreate  = "create"   // crear un paquete o una cuenta
	ConfirmDestCwd = "dest_cwd" // carpeta de destino tomada del paquete
	ConfirmMemory  = "memory"   // aplicar memoria del proyecto
	ConfirmReplace = "replace"  // reemplazar sesiones existentes
	// ConfirmReplaceRunning: reemplazar sesiones que la herramienta tiene
	// abiertas ahora mismo.
	ConfirmReplaceRunning = "replace_running"
	ConfirmSendSecret     = "send_secret" // enviar un secreto por ssh
	ConfirmRemoveAcct     = "remove_account"
	ConfirmInstallAuth    = "install_auth"
	// ConfirmExperimental: la herramienta o la operación es experimental.
	ConfirmExperimental = "experimental"
	// ConfirmLogoutCred: cerrar una credencial nativa de una cuenta.
	ConfirmLogoutCred = "logout_credential"
	// ConfirmRunsCode: instalar una extensión que ejecuta código.
	ConfirmRunsCode = "runs_code"
	// ConfirmWithSecrets: exportar o instalar los valores secretos de unas
	// extensiones (tokens de un MCP…).
	ConfirmWithSecrets = "with_secrets"
)

// ImportItem es algo que acompaña a las sesiones al importarlas (memoria,
// checkpoints, índice…). Kind es un código; present lo traduce.
type ImportItem struct {
	Kind    string
	Dest    string // destino; "" si no se aplica
	Skipped bool   // el paquete lo trae pero no se aplica (falta el flag)
	Merge   bool   // se fusiona con lo que haya en vez de reemplazar
}

// Tipos de ImportItem.
const (
	ItemMemory      = "memory"
	ItemCheckpoints = "checkpoints"
	ItemIndex       = "index"
)

// ImportSummary resume lo que hará una importación, para mostrarlo antes
// de confirmar.
type ImportSummary struct {
	Sessions         []Session
	Source           Project // proyecto en el equipo de origen
	DestCwd          string
	DestRoot         string
	DestFromManifest bool   // DestCwd lo decidió el paquete (no se pasó --cwd)
	RewriteFrom      string // "" = no se reescriben rutas
	RewriteTo        string
	Replace          []string // IDs que ya existen y se reemplazan con respaldo
	Items            []ImportItem
}

// Shell es el intérprete para el que se genera una línea de comandos.
type Shell string

// Shells soportadas. El valor cero equivale a ShellSh.
const (
	ShellSh         Shell = "sh"
	ShellPowerShell Shell = "powershell"
)

// IsPowerShell indica si hay que citar para PowerShell.
func (s Shell) IsPowerShell() bool { return s == ShellPowerShell }

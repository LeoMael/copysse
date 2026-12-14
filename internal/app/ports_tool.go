package app

import (
	"context"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// AccountLaunchConfigurer supplies additional, non-secret process settings
// needed to isolate an account. Arguments precede the user's arguments.
type AccountLaunchConfigurer interface {
	AccountLaunch(acc domain.Account) LaunchConfig
}

type LaunchConfig struct {
	Args  []string
	Env   []string // KEY=VALUE; never credentials
	Unset []string
}

// AuthStatusProvider reports sign-in state without promising credential export.
type AuthStatusProvider interface {
	Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error)
}

// UsageReader es opcional: los límites de uso de una cuenta que la
// herramienta ya dejó en disco. No usa la red ni la sesión de la cuenta.
// ok=false si no hay dato (la cuenta aún no lo apuntó).
type UsageReader interface {
	Usage(ctx context.Context, acc domain.Account) (u domain.Usage, ok bool, err error)
}

// UsageProber es opcional, para herramientas que no dejan sus límites en
// disco: los pregunta en vivo, con la sesión de la cuenta y sin gastar
// turnos. No deja nada en la carpeta de la cuenta (ni logs ni historial):
// el adaptador aísla la consulta y borra lo que crea. Solo se llama cuando el
// usuario lo pide (o lo elige en Ajustes).
type UsageProber interface {
	ProbeUsage(ctx context.Context, acc domain.Account) (domain.Usage, error)
}

// Puertos opcionales del Tool con el conocimiento propio de cada
// herramienta que necesitan la integración de shell, el registro de cuentas
// y Doctor. Se descubren con As; una herramienta implementa solo los que
// tienen sentido para ella.

// TokenEnvVarer es opcional: la variable de entorno con la que la
// herramienta recibe el token de larga duración que guarda copysse (p. ej.
// CLAUDE_CODE_OAUTH_TOKEN). Sin él, las funciones de shell no pasan token.
type TokenEnvVarer interface {
	TokenEnvVar() string
}

// SecretFiler es opcional: los archivos de credenciales de una cuenta (rutas
// absolutas dentro de acc.Home) que deben tener permisos 600.
type SecretFiler interface {
	SecretFiles(acc domain.Account) []string
}

// EnvOverrider es opcional: avisos por las variables del entorno actual que
// se imponen al inicio de sesión de todas las cuentas de la herramienta
// (solo nombres de variables, nunca valores).
type EnvOverrider interface {
	EnvOverrides() []domain.Warning
}

// Describer es opcional: el nombre para mostrar de la herramienta y si su
// soporte es experimental (lo muestra la app de escritorio). Sin él, el
// nombre es el ID y no es experimental (ver Describe).
type Describer interface {
	DisplayName() string
	Experimental() bool
}

// Describe devuelve el nombre para mostrar y si es experimental.
func Describe(t Tool) (name string, experimental bool) {
	if d, ok := As[Describer](t); ok {
		if name = d.DisplayName(); name == "" {
			name = string(t.ID())
		}
		return name, d.Experimental()
	}
	return string(t.ID()), false
}

// PayloadEmailer es opcional: el email de la cuenta de una carga de
// secreto, si se puede saber sin red ni efectos (p. ej. leyendo un id_token
// de la propia carga). "" = no se sabe.
type PayloadEmailer interface {
	PayloadEmail(p domain.SecretPayload) string
}

// AccountSeeder es opcional en el Tool: archivos que se crean en la carpeta
// de una cuenta nueva para que la herramienta arranque bien (p. ej. la
// marca de bienvenida ya vista de Claude). Cada operación usa
// fsplan.KeepExisting (nunca pisa nada); Notes explica cada archivo en la
// vista previa.
type AccountSeeder interface {
	SeedAccount(acc domain.Account) (ops []fsplan.Op, notes []string)
}

// StatusInvalidator es opcional en el Tool: la herramienta guarda un rato
// lo que dicen sus consultas de estado (para no lanzar el mismo subproceso
// varias veces seguidas) y esto lo olvida. La app de escritorio lo llama
// tras cada operación que puede cambiar cuentas o credenciales.
type StatusInvalidator interface {
	InvalidateStatus()
}

// InvalidateStatus olvida el estado guardado de todas las herramientas.
func InvalidateStatus(src ToolSource) {
	for _, t := range src.All() {
		if si, ok := As[StatusInvalidator](t); ok {
			si.InvalidateStatus()
		}
	}
}

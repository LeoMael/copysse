package app

import "copysse/internal/domain"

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

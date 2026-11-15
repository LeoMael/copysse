package domain

import (
	"fmt"
	"regexp"
)

// DefaultAccount es el nombre de la cuenta principal de cada herramienta.
const DefaultAccount = "default"

// AuthMode es la forma en que una cuenta inició sesión o en que viaja un secreto.
type AuthMode string

// Modos de inicio de sesión.
const (
	AuthNone  AuthMode = ""
	AuthLogin AuthMode = "login" // inicio de sesión interactivo de la herramienta
	AuthToken AuthMode = "token" // token de larga duración guardado por copysse
	AuthCreds AuthMode = "creds" // archivo de credenciales copiado de otro equipo
)

// Valid indica si el modo es uno de los conocidos (vacío incluido).
func (m AuthMode) Valid() bool {
	switch m {
	case AuthNone, AuthLogin, AuthToken, AuthCreds:
		return true
	}
	return false
}

// Account es una cuenta de una herramienta con su carpeta de datos.
type Account struct {
	Tool      ToolID
	Name      string // DefaultAccount = la carpeta principal
	Home      string // carpeta de datos (CLAUDE_CONFIG_DIR, CODEX_HOME…)
	Command   string // función de shell que la abre; "" = el ejecutable de la herramienta
	AuthMode  AuthMode
	IsDefault bool
	// Active indica que es la cuenta activa de su herramienta: el comando de
	// la herramienta a secas (p. ej. "claude") la abre (copysse account use).
	Active bool
	// Email es el último email que dio el estado de la cuenta (registro de
	// cuentas; "" = no se sabe). Nunca es un secreto.
	Email string
}

// Launcher es el comando con el que se abre la herramienta en esta cuenta.
func (a Account) Launcher() string {
	if a.Command != "" {
		return a.Command
	}
	return string(a.Tool)
}

// IsMain indica si es la cuenta principal de su herramienta (marcada, sin
// nombre o con el nombre DefaultAccount).
func (a Account) IsMain() bool {
	return a.IsDefault || a.Name == "" || a.Name == DefaultAccount
}

// AuthStatus es el estado de inicio de sesión de una cuenta.
type AuthStatus struct {
	Verified bool   // false = no se pudo comprobar (herramienta ausente, error)
	LoggedIn bool   // solo tiene sentido si Verified
	Method   string // método que informa la herramienta (claude.ai, token, api key…)
	Email    string // cuenta con la que inició sesión, si la herramienta lo dice (nunca un secreto)
	// EmailSource dice de dónde sale Email ("" si no hay email).
	EmailSource EmailSource
	// ViaToken indica que la sesión comprobada es la del token que guarda
	// copysse (la que usa la función de shell de la cuenta).
	ViaToken bool
	// FormatOnly: la herramienta solo comprobó que el secreto tiene una
	// forma aceptable, sin preguntar al servidor (p. ej. Claude con
	// CLAUDE_CODE_OAUTH_TOKEN dice que hay sesión con cualquier valor). La
	// comprobación real es aparte (app.Auth.ProbeLive).
	FormatOnly bool
	HasToken   bool   // copysse guarda un token para la cuenta
	Detail     string // texto adicional de la herramienta (no confiable)
	// Warnings son avisos del entorno (p. ej. variables que pisan la sesión).
	Warnings []Warning
}

// SessionClosed indica que la sesión de la cuenta se cerró en este
// equipo: la cuenta usa una sesión copiada o iniciada aquí (modo creds,
// «Copiar mi sesión») y la herramienta confirma que ya no hay sesión (p. ej.
// el otro equipo la renovó o caducó). Se arregla volviendo a copiarla.
func SessionClosed(acc Account, st AuthStatus) bool {
	return acc.AuthMode == AuthCreds && st.Verified && !st.LoggedIn
}

var (
	accountName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)
	commandName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
)

// ValidAccountName comprueba un nombre de cuenta: minúsculas, dígitos y
// guiones, hasta 31 caracteres, empezando por letra o dígito. Acepta
// DefaultAccount (la cuenta principal existe siempre).
func ValidAccountName(name string) error {
	if !accountName.MatchString(name) {
		return fmt.Errorf("nombre de cuenta no válido: %q (usa minúsculas, dígitos y guiones; máximo 31; ej. trabajo, cuenta2)", name)
	}
	return nil
}

// ValidCommandName comprueba que el nombre de la función de shell sea un
// identificador seguro: letras, dígitos, '-' y '_', sin empezar por dígito ni guion.
func ValidCommandName(cmd string) error {
	if !commandName.MatchString(cmd) {
		return fmt.Errorf("nombre de comando no válido: %q (letras, dígitos, - y _; debe empezar por letra)", cmd)
	}
	return nil
}

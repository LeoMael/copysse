package domain

import (
	"fmt"
	"regexp"
)

// ToolID identifica una herramienta. Qué herramientas existen lo decide el
// registro de adaptadores (internal/tools), no este paquete: aquí solo se
// valida la forma del identificador.
type ToolID string

// Identificadores de los adaptadores incluidos (los usan sus paquetes).
const (
	ToolClaude   ToolID = "claude"
	ToolCodex    ToolID = "codex"
	ToolOpenCode ToolID = "opencode"
	ToolAgy      ToolID = "agy"
)

// DefaultTool es la herramienta que se usa cuando no se indica -t/--tool.
const DefaultTool = ToolClaude

// toolIDPattern es la forma de un identificador: seguro como nombre de
// archivo, de comando y de variable de registro.
var toolIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// Valid indica si el identificador tiene una forma válida (minúsculas,
// dígitos, '-' y '_', empezando por letra). No dice si está registrado.
func (t ToolID) Valid() bool { return toolIDPattern.MatchString(string(t)) }

// ParseToolID convierte el texto de un flag o de un manifiesto en ToolID.
// Solo valida la forma; si la herramienta existe lo dice el registro.
func ParseToolID(s string) (ToolID, error) {
	t := ToolID(s)
	if !t.Valid() {
		return "", fmt.Errorf("identificador de herramienta no válido: %q", s)
	}
	return t, nil
}

// String devuelve el identificador tal cual.
func (t ToolID) String() string { return string(t) }

// Capabilities describe qué puertos implementa el adaptador de una herramienta.
type Capabilities struct {
	Sessions bool // catálogo de sesiones
	Export   bool // planifica exportaciones
	Import   bool // planifica importaciones
	Auth     bool // estado, exportación e importación de credenciales
	Accounts bool // varias cuentas con carpeta propia
	// NativeImport: importa con la CLI de la herramienta (Import también es true).
	NativeImport bool
	Credentials  bool // credenciales nativas que se listan y cambian
	LoginGuide   bool // explica cómo iniciar sesión a mano
	Extensions   bool // lista extensiones (skills, commands, agents o reglas)
	ExtInstall   bool // instala extensiones traducidas del modelo canónico
	// Hub: sus conversaciones pueden ir al servidor propio (catálogo,
	// exportar, importar y registro principal; docs/SERVIDOR.md).
	Hub bool
}

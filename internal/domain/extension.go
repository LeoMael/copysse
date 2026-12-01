package domain

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// ExtKind es el tipo de una extensión.
type ExtKind string

// Tipos de extensión.
const (
	ExtSkill       ExtKind = "skill"
	ExtCommand     ExtKind = "command"
	ExtAgent       ExtKind = "agent"
	ExtRule        ExtKind = "rule"
	ExtMCP         ExtKind = "mcp"
	ExtPlugin      ExtKind = "plugin"
	ExtMarketplace ExtKind = "marketplace"
	ExtHook        ExtKind = "hook"
)

// Valid indica si k es un tipo conocido.
func (k ExtKind) Valid() bool {
	switch k {
	case ExtSkill, ExtCommand, ExtAgent, ExtRule, ExtMCP, ExtPlugin, ExtMarketplace, ExtHook:
		return true
	}
	return false
}

// ExtOrigin dice de dónde viene una extensión.
type ExtOrigin string

// Orígenes de extensión.
const (
	OriginUser    ExtOrigin = "user"    // la puso el usuario
	OriginProject ExtOrigin = "project" // vive en el repositorio
	OriginPlugin  ExtOrigin = "plugin"  // pertenece a un plugin
	OriginSynced  ExtOrigin = "synced"  // caché de la cuenta en la nube (claude.ai)
	OriginBuiltin ExtOrigin = "builtin" // viene con el producto
	OriginManaged ExtOrigin = "managed" // la impone una política de la organización
)

// Valid indica si o es un origen conocido.
func (o ExtOrigin) Valid() bool {
	switch o {
	case OriginUser, OriginProject, OriginPlugin, OriginSynced, OriginBuiltin, OriginManaged:
		return true
	}
	return false
}

// ExtScope dice quién ve una extensión: una cuenta, todo el equipo o un
// proyecto.
type ExtScope string

// Alcances de extensión.
const (
	ScopeAccount ExtScope = "account" // vive en la carpeta de la cuenta
	ScopeMachine ExtScope = "machine" // la comparten todas las cuentas del equipo
	ScopeProject ExtScope = "project" // vive en el repositorio
)

// Valid indica si s es un alcance conocido.
func (s ExtScope) Valid() bool {
	switch s {
	case ScopeAccount, ScopeMachine, ScopeProject:
		return true
	}
	return false
}

// TransferMode dice cómo viaja una extensión.
type TransferMode string

// Modos de transferencia.
const (
	TransferFiles     TransferMode = "files"     // carpeta o archivo entero
	TransferMerge     TransferMode = "merge"     // una clave dentro de un archivo vivo
	TransferReference TransferMode = "reference" // solo una referencia (plugins)
	TransferInfo      TransferMode = "info"      // solo informativa, no se copia
)

// Valid indica si m es un modo conocido.
func (m TransferMode) Valid() bool {
	switch m {
	case TransferFiles, TransferMerge, TransferReference, TransferInfo:
		return true
	}
	return false
}

// Extension es una fila del inventario. No lleva contenido ni secretos.
type Extension struct {
	Tool        ToolID
	Account     string // "" si el alcance es machine o project
	Kind        ExtKind
	Name        string // identidad legible (nombre del frontmatter, clave MCP, id plugin@mkt)
	Key         string // identidad normalizada: ExtKey(Kind, Name)
	Origin      ExtOrigin
	Scope       ExtScope
	Project     string // ruta del proyecto si Scope == ScopeProject
	Version     string
	Hash        string // hash del contenido (extkit.HashTree); "" si no aplica
	Size        int64  // bytes del contenido; 0 si no se lee (solo informativa)
	Description string
	Path        string // solo para mostrar
	Transfer    TransferMode
	HasSecrets  bool // lleva o puede llevar secretos
	RunsCode    bool // ejecuta código al usarse (hooks, MCP stdio, scripts)
	// Plugin: es también un plugin (extkit.IsPlugin): puede ejecutar código al
	// abrir una sesión, sin usarla.
	Plugin bool
	// Removable: está en una carpeta de la que la herramienta deja borrar
	// (lo pone app; el adaptador no tiene que rellenarlo).
	Removable bool
	Warnings  []Warning
}

// Place es dónde está la fila: la misma clave puede estar en la cuenta y en el
// equipo, o ser también de un proyecto.
func (e Extension) Place() ExtRef {
	return ExtRef{Kind: e.Kind, Name: e.Key, Origin: e.Origin, Scope: e.Scope, Project: e.Project}
}

// WarnExtPlugin: es también un plugin: donde se instale ejecutará código.
const WarnExtPlugin = "ext_plugin"

// ConfirmExtPlugin (peligro): instalar una extensión que es también un plugin.
const ConfirmExtPlugin = "ext_plugin"

// ExtPayload es el contenido canónico de una extensión, para exportar o
// instalar. Según Ext.Kind solo se rellena una de las tres formas.
type ExtPayload struct {
	Ext     Extension
	Files   []PayloadFile // skill, command, agent, rule: árbol relativo
	MCP     *MCPServer    // Kind == ExtMCP
	Plugin  *PluginRef    // Kind == ExtPlugin: referencia, nunca archivos
	Secrets []SecretRef   // valores sensibles que acompañan al MCP (--with-secrets)
}

// PayloadFile es un archivo de un árbol canónico. Path es relativo, con '/'.
type PayloadFile struct {
	Path string
	Mode uint32 // bits de permiso (0o755…); solo importa si es ejecutable
	Data []byte
}

// Executable indica si el archivo tiene algún bit de ejecución.
func (f PayloadFile) Executable() bool { return f.Mode&0o111 != 0 }

// Nombre y archivo canónicos de la regla global de una cuenta o equipo (el
// CLAUDE.md de Claude, el AGENTS.md de Codex, el GEMINI.md de agy). Los tres
// catálogos la listan con este Name, así la matriz la ve como la misma
// extensión aunque cada herramienta la guarde con otro nombre de archivo
// (Extension.Path conserva el real). ExtInstructionsFile es la ruta de su
// único PayloadFile: igual en las tres para que el Hash sea comparable.
const (
	ExtNameInstructions = "instructions"
	ExtInstructionsFile = "instructions.md"
)

// IsInstructionsName indica si name es el nombre canónico de la regla global
// (ExtNameInstructions) o el que usaban antes los catálogos: CLAUDE.md,
// AGENTS.md o GEMINI.md, con o sin ".md". Los escritores lo aceptan para no
// romper paquetes y cargas anteriores.
func IsInstructionsName(name string) bool {
	switch strings.TrimSuffix(NormalizeExtName(name), ".md") {
	case ExtNameInstructions, "claude", "agents", "gemini":
		return true
	}
	return false
}

// ExtRef señala una extensión concreta para leerla o instalarla.
type ExtRef struct {
	Kind    ExtKind
	Name    string
	Origin  ExtOrigin
	Project string // ruta del proyecto si el origen es ExtOrigin project
	// Scope distingue la de la cuenta de la del equipo ("" = la que haya).
	Scope ExtScope
}

// Ref señala la fila.
func (e Extension) Ref() ExtRef {
	return ExtRef{Kind: e.Kind, Name: e.Name, Origin: e.Origin, Project: e.Project, Scope: e.Scope}
}

// Key es la identidad normalizada de la referencia.
func (r ExtRef) Key() string { return ExtKey(r.Kind, r.Name) }

// NormalizeExtName normaliza un nombre de extensión para compararlo: NFKC
// y minúsculas. No valida (eso lo hace extkit.ValidName).
func NormalizeExtName(name string) string {
	return strings.ToLower(norm.NFKC.String(name))
}

// ExtKey es la identidad de una extensión: el tipo y el nombre normalizado,
// separados por ':' (p. ej. "skill:mi-skill").
func ExtKey(kind ExtKind, name string) string {
	return string(kind) + ":" + NormalizeExtName(name)
}

package present

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// ExtSharedLabel es la frase fija de lo que comparten todas las cuentas.
const ExtSharedLabel = "compartido por todas las cuentas"

// ExtSharedNote explica el alcance «equipo» de las extensiones: se muestra
// siempre que haya alguna.
const ExtSharedNote = "(equipo = " + ExtSharedLabel + " de la herramienta; en Antigravity, solo por la principal)"

// extKindOrder es el orden de los grupos de un inventario.
var extKindOrder = []domain.ExtKind{domain.ExtSkill, domain.ExtCommand, domain.ExtAgent, domain.ExtRule,
	domain.ExtMCP, domain.ExtPlugin, domain.ExtMarketplace, domain.ExtHook}

// ExtKindLabel es el nombre en plural de un tipo de extensión.
func ExtKindLabel(k domain.ExtKind) string {
	switch k {
	case domain.ExtSkill:
		return "Skills"
	case domain.ExtCommand:
		return "Comandos"
	case domain.ExtAgent:
		return "Agentes"
	case domain.ExtRule:
		return "Reglas e instrucciones"
	case domain.ExtMCP:
		return "Servidores MCP"
	case domain.ExtPlugin:
		return "Plugins"
	case domain.ExtMarketplace:
		return "Marketplaces"
	case domain.ExtHook:
		return "Hooks"
	}
	return san(string(k))
}

// ExtOriginLabel dice de dónde viene una extensión.
func ExtOriginLabel(o domain.ExtOrigin) string {
	switch o {
	case domain.OriginUser:
		return "tuya"
	case domain.OriginProject:
		return "proyecto"
	case domain.OriginPlugin:
		return "de un plugin"
	case domain.OriginSynced:
		return "de tu cuenta en la nube"
	case domain.OriginBuiltin:
		return "de fábrica"
	case domain.OriginManaged:
		return "de tu organización"
	}
	return san(string(o))
}

// ExtScopeLabel dice quién ve una extensión: la cuenta, el equipo
// (compartido) o un proyecto.
func ExtScopeLabel(e domain.Extension) string {
	switch e.Scope {
	case domain.ScopeAccount:
		return "cuenta"
	case domain.ScopeMachine:
		return "equipo"
	case domain.ScopeProject:
		return "proyecto " + san(baseName(e.Project))
	}
	return san(string(e.Scope))
}

// ExtStatusLabel es el estado de una extensión frente al servidor: el de una
// conversación (StatusLabel), menos cuando se separaron. De una extensión no se
// guarda ninguna copia aparte.
func ExtStatusLabel(s app.SyncStatus) string {
	if s == app.SyncDiverged {
		return "Distinta aquí y en el servidor: no se toca salvo que la reemplaces"
	}
	return StatusLabel(s)
}

// ExtTransferLabel dice si una extensión se puede copiar y cómo.
func ExtTransferLabel(m domain.TransferMode) string {
	switch m {
	case domain.TransferFiles, domain.TransferMerge:
		return "copiable"
	case domain.TransferReference:
		return "por referencia"
	case domain.TransferInfo:
		return "solo informativa"
	}
	return san(string(m))
}

// extFlags son las marcas de una extensión (ejecuta código, secretos).
func extFlags(e domain.Extension) string {
	var fs []string
	if e.Plugin {
		fs = append(fs, "es también un plugin")
	}
	if e.RunsCode {
		fs = append(fs, "ejecuta código")
	}
	if e.HasSecrets {
		fs = append(fs, "puede llevar secretos")
	}
	return strings.Join(fs, ", ")
}

// extColumnLabel es el título de una columna de la matriz.
func extColumnLabel(c app.ExtColumn) string {
	if c.Scope == domain.ScopeMachine {
		return san(string(c.Tool)) + " (equipo)"
	}
	return san(string(c.Tool)) + "/" + san(c.Account)
}

package extkit

import (
	"strings"

	"copysse/internal/domain"
)

// IsGlobalRule indica si la regla p es la regla global de su herramienta
// (la que va al archivo principal de otra: CLAUDE.md, AGENTS.md, GEMINI.md).
// Es el nombre canónico "instructions" o, para cargas de paquetes antiguos,
// uno de los nombres de archivo de domain.IsInstructionsName. Una carga de
// agy es más estricta: AGENTS.md (y CLAUDE.md) son allí reglas sueltas con
// otro nombre, distintas de GEMINI.md, y no se confunden con la global.
// Sin esto, dos reglas de agy competirían por el mismo archivo destino.
func IsGlobalRule(p domain.ExtPayload) bool {
	if p.Ext.Tool != domain.ToolAgy {
		return domain.IsInstructionsName(p.Ext.Name)
	}
	switch strings.TrimSuffix(domain.NormalizeExtName(p.Ext.Name), ".md") {
	case domain.ExtNameInstructions, "gemini":
		return true
	}
	return false
}

// OverrideRuleName es el nombre canónico de las instrucciones de prioridad
// de Codex (AGENTS.override.md), que sustituyen a AGENTS.md en lugar de
// sumarse a él.
const OverrideRuleName = "instructions-override"

// IsOverrideRule indica si p son las instrucciones de prioridad de Codex.
func IsOverrideRule(p domain.ExtPayload) bool {
	n := domain.NormalizeExtName(p.Ext.Name)
	return n == OverrideRuleName || n == "agents.override.md"
}

package claude

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// claudeFrontmatterKeys son las claves de encabezado que Claude Code
// conoce en skills y commands. Las demás no hacen nada en Claude.
var claudeFrontmatterKeys = map[string]bool{
	"name": true, "description": true, "allowed-tools": true, "model": true, "context": true,
	"agent": true, "argument-hint": true, "disable-model-invocation": true, "user-invocable": true,
	"hooks": true, "license": true, "metadata": true, "compatibility": true, "effort": true,
	"paths": true, "shell": true, "when_to_use": true, "version": true,
}

// openaiMeta es el archivo de metadatos de las skills de Codex.
const openaiMeta = "agents/openai.yaml"

// lossyWarnings avisa de lo que una extensión de otra herramienta trae y
// Claude no usa. Se conserva en los archivos, pero no hace nada. Una carga de
// Claude (o sin herramienta de origen) no pierde nada.
func lossyWarnings(p domain.ExtPayload, files []domain.PayloadFile) []domain.Warning {
	if p.Ext.Tool == "" || p.Ext.Tool == domain.ToolClaude {
		return nil
	}
	var out []domain.Warning
	for _, f := range files {
		if f.Path == openaiMeta {
			out = append(out, lossy(p, fmt.Sprintf("%s es de Codex: se copia, pero Claude Code no lo usa", openaiMeta)))
		}
	}
	if keys := foreignKeys(p, files); len(keys) > 0 {
		out = append(out, lossy(p, fmt.Sprintf("su encabezado trae claves que Claude Code no usa (%s): se conservan pero no hacen nada", strings.Join(keys, ", "))))
	}
	return out
}

func lossy(p domain.ExtPayload, text string) domain.Warning {
	return domain.Warning{Code: domain.WarnLossy, Text: fmt.Sprintf("%s %q: %s", p.Ext.Kind, p.Ext.Name, text)}
}

// foreignKeys son las claves del encabezado (de SKILL.md o del command) que
// Claude no conoce, ordenadas.
func foreignKeys(p domain.ExtPayload, files []domain.PayloadFile) []string {
	var data []byte
	switch p.Ext.Kind {
	case domain.ExtSkill:
		md, _ := extkit.FindFile(files, skillFileName)
		data = md.Data
	case domain.ExtCommand:
		data = files[0].Data
	default:
		return nil
	}
	fm, _, err := extkit.Parse(data)
	if err != nil {
		return nil
	}
	return extkit.UnknownKeys(fm, claudeFrontmatterKeys)
}

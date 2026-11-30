package claude

import (
	"regexp"

	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
)

// Lo que sale hacia un grupo o hacia otra persona de los archivos de
// instrucciones y de memoria (domain.IsPersonalPath): los adjuntos, y las
// lecturas y ediciones del agente con sus herramientas de archivos. Lo que
// lea con un comando (cat CLAUDE.md) es una salida más y viaja.

// pathKeys son las claves con la ruta de un archivo: viajan (se reescriben
// al importar) y dicen de qué archivo es lo demás.
var pathKeys = map[string]bool{"filename": true, "filePath": true, "file_path": true, "path": true,
	"displayPath": true, "notebook_path": true}

// agentDocs son los documentos de configuración del agente que se adjuntan
// solos al cambiar (habilidades, órdenes, agentes, estilos).
var agentDocs = regexp.MustCompile(`(?:^|[/\\])\.claude[^/\\]*[/\\](?:skills|commands|agents|output-styles)[/\\].*\.md$`)

func isTypeOrPath(k string) bool { return isType(k) || pathKeys[k] }

// isToolKey son las claves de un bloque que no son contenido.
func isToolKey(k string) bool { return isTypeOrPath(k) || k == "tool_use_id" || k == "media_type" }

// personalAttachment dice si un adjunto es de un archivo de instrucciones o
// de memoria, o de un documento de configuración del agente.
func personalAttachment(att map[string]any) bool {
	found := false
	pathmap.WalkObjects(att, func(obj map[string]any) bool {
		for k := range pathKeys {
			p, _ := obj[k].(string)
			found = found || domain.IsPersonalPath(p) || agentDocs.MatchString(p)
		}
		return !found
	})
	return found
}

// personalFile dice si obj (la entrada o el resultado de una herramienta, o
// su «file») es de un archivo de instrucciones o de memoria.
func personalFile(v any) bool {
	obj, _ := v.(map[string]any)
	if obj == nil {
		return false
	}
	for k := range pathKeys {
		if p, _ := obj[k].(string); domain.IsPersonalPath(p) {
			return true
		}
	}
	file, _ := obj["file"].(map[string]any)
	return file != nil && personalFile(file)
}

// blocks son los bloques de un mensaje (nil si es un texto).
func blocks(rec map[string]any) []map[string]any {
	msg, _ := rec["message"].(map[string]any)
	list, _ := msg["content"].([]any)
	var out []map[string]any
	for _, b := range list {
		if m, ok := b.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// assistant tapa lo que el agente escribe en un archivo de instrucciones o de
// memoria, y anota sus usos de herramienta.
func (s *sharer) assistant(rec map[string]any) bool {
	changed := false
	for _, b := range blocks(rec) {
		id, _ := b["id"].(string)
		switch {
		case b["type"] != "tool_use":
		case b["name"] == "Skill":
			s.skills[id] = true
		case personalFile(b["input"]):
			s.files[id] = true
			changed = s.blankMemory(b, isTypeOrPath, "input") || changed
		}
	}
	return changed
}

// results tapa lo que una herramienta devolvió de un archivo de instrucciones
// o de memoria.
func (s *sharer) results(rec map[string]any) bool {
	bs := blocks(rec)
	personal := personalFile(rec["toolUseResult"])
	hide := personal
	for _, b := range bs {
		id, _ := b["tool_use_id"].(string)
		hide = hide || (b["type"] == "tool_result" && s.files[id])
	}
	if !hide || s.WithMemory {
		if hide {
			s.Stats.KeptMemory++
		}
		return false
	}
	n := blankFields(rec, isTypeOrPath, "toolUseResult")
	for _, b := range bs {
		id, _ := b["tool_use_id"].(string)
		if b["type"] == "tool_result" && (personal || s.files[id]) {
			n += blankFields(b, isToolKey, "content")
		}
	}
	if n > 0 {
		s.Stats.Memory++
	}
	return n > 0
}

// replacements tapa los resultados que la herramienta resumió aparte.
func (s *sharer) replacements(rec map[string]any) bool {
	changed := false
	list, _ := rec["replacements"].([]any)
	for _, e := range list {
		m, _ := e.(map[string]any)
		if id, _ := m["toolUseId"].(string); s.files[id] {
			changed = s.blankMemory(m, isType, "replacement") || changed
		}
	}
	return changed
}

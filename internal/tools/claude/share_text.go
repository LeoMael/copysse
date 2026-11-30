package claude

import (
	"regexp"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
)

// Lo que Claude Code mete en los mensajes del usuario sin que lo escriba
// (recordatorios con instrucciones o el email, cuerpos de habilidades) y las
// claves con datos de la cuenta. Lo que el usuario escribe no se tapa.

const (
	reminderTag = "<system-reminder>"
	reminderEnd = "</system-reminder>"
)

var (
	// reminderAt: los recordatorios van al principio de un texto o de una
	// línea; uno citado en medio de otra (código, la salida de un grep) no lo
	// puso la herramienta.
	reminderAt  = regexp.MustCompile(`(?m)^[ \t]*` + reminderTag)
	reminderAny = regexp.MustCompile(reminderTag)
	// personalReminder reconoce el texto de CLAUDE.md, de la memoria, de otro
	// .md de instrucciones o de las habilidades abiertas.
	personalReminder = regexp.MustCompile(`Contents of [^\n]*\.mdc?\b|# claudeMd\b|` +
		`Codebase and user instructions are shown|skills were invoked in this session|` +
		`Note: [^\n]*(?:CLAUDE(?:\.local)?|AGENTS|MEMORY)\.md was `)
	// emailReminder es el apartado con el email de la cuenta: el resto de su
	// línea y la siguiente que no esté en blanco.
	emailReminder = regexp.MustCompile(`(# userEmail)([^\n]*)(?:(\n\s*)([^\n]*))?`)
	// skillBody empieza el cuerpo de una habilidad.
	skillBody = regexp.MustCompile(`^\s*Base directory for this skill:`)
	// identityKey son las claves con datos de la cuenta o de la organización.
	// Solo letras: en algunos registros las claves son rutas de archivos.
	identityKey = regexp.MustCompile(`(?i)^(?:[a-z_]*(?:organi[sz]ation|account|e_?mail)[a-z_]*|` +
		`org_?(?:id|uuid|name|role|type)s?|user_?u?uid|user_?id)$`)
)

// opaqueKeys son la conversación y lo que devuelven las herramientas: sus
// claves las pone quien las escribió, no son de la cuenta.
var opaqueKeys = map[string]bool{"message": true, "toolUseResult": true, "mcpMeta": true, "structuredContent": true,
	"input": true, "snapshot": true, "trackedFileBackups": true}

// identity quita del registro, fuera del mensaje y de la salida de las
// herramientas, el email y los identificadores de la cuenta.
func (s *sharer) identity(rec map[string]any) bool {
	n := pathmap.DeleteKeys(rec, identityKey.MatchString, func(k string) bool { return opaqueKeys[k] })
	s.Stats.Identity += n
	return n > 0
}

// user filtra un mensaje del usuario: los resultados de archivos de
// instrucciones, el cuerpo de las habilidades y los recordatorios.
func (s *sharer) user(rec map[string]any) bool {
	changed := s.results(rec)
	msg, ok := rec["message"].(map[string]any)
	if !ok {
		return changed
	}
	meta, _ := rec["isMeta"].(bool)
	body := meta && s.isSkill(rec)
	if text, _ := msg["content"].(string); strings.Contains(text, "<command-name>") && !meta {
		s.command, _ = rec["uuid"].(string)
	}
	if body && s.hideText(msg) {
		return true
	}
	if body {
		return changed
	}
	var n int
	msg["content"], n = pathmap.MapStrings(msg["content"], func(v string) (string, bool) { return s.reminder(v, meta) })
	return n > 0 || changed
}

// isSkill dice si un mensaje que no escribió el usuario es el cuerpo de una
// habilidad o de una orden (/algo).
func (s *sharer) isSkill(rec map[string]any) bool {
	if id, _ := rec["sourceToolUseID"].(string); s.skills[id] {
		return true
	}
	text := firstText(rec)
	if parent, _ := rec["parentUuid"].(string); parent != "" && parent == s.command {
		return !strings.HasPrefix(strings.TrimSpace(text), "<")
	}
	return skillBody.MatchString(text)
}

// firstText es el primer texto de un mensaje.
func firstText(rec map[string]any) string {
	msg, _ := rec["message"].(map[string]any)
	if v, ok := msg["content"].(string); ok {
		return v
	}
	for _, b := range blocks(rec) {
		if v, ok := b["text"].(string); ok {
			return v
		}
	}
	return ""
}

// hideText tapa los textos de un mensaje.
func (s *sharer) hideText(msg map[string]any) bool {
	if _, ok := msg["content"].(string); ok {
		return s.blankMemory(msg, isType, "content")
	}
	list, _ := msg["content"].([]any)
	changed := false
	for _, b := range list {
		if m, ok := b.(map[string]any); ok && m["type"] == "text" {
			changed = s.blankMemory(m, isType, "text") || changed
		}
	}
	return changed
}

// reminder tapa en v los recordatorios con instrucciones o memoria (salvo
// --with-memory) y, siempre, el email de la cuenta; el resto del texto
// queda. En un mensaje que no escribió el usuario (meta), estén donde estén.
func (s *sharer) reminder(v string, meta bool) (string, bool) {
	if !strings.Contains(v, reminderTag) {
		return v, false
	}
	start := personalStart(v, meta)
	if start < 0 {
		return v, false
	}
	end := start + blockEnd(v[start:], meta)
	block, changed := s.email(v[start:end])
	if personalReminder.MatchString(block) && !s.Memory() {
		block, changed = domain.ShareMarker, true
	}
	rest, more := s.reminder(v[end:], meta)
	return v[:start] + block + rest, changed || more
}

// blockEnd es dónde acaba el recordatorio con el que empieza v: en su cierre
// si detrás hay otro y cada uno tiene exactamente un cierre (entre los dos
// puede haber texto del usuario). Ante la duda (uno sin cierre, uno citado
// dentro de otro, un mensaje que no escribió el usuario), en el último cierre
// del texto o al final.
func blockEnd(v string, meta bool) int {
	at := reminderAt.FindAllStringIndex(v, -1)
	if !meta && len(at) > 1 && eachClosed(v, at) {
		return strings.Index(v, reminderEnd) + len(reminderEnd)
	}
	if i := strings.LastIndex(v, reminderEnd); i >= 0 {
		return i + len(reminderEnd)
	}
	return len(v)
}

func eachClosed(v string, at [][]int) bool {
	for i, loc := range at {
		end := len(v)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		if strings.Count(v[loc[0]:end], reminderEnd) != 1 {
			return false
		}
	}
	return true
}

// personalStart es dónde empieza el primer recordatorio con instrucciones,
// memoria o el email (-1 si ninguno).
func personalStart(v string, meta bool) int {
	at := reminderAt.FindAllStringIndex(v, -1)
	if meta {
		at = reminderAny.FindAllStringIndex(v, -1)
	}
	for i, loc := range at {
		end := len(v)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		if b := v[loc[0]:end]; personalReminder.MatchString(b) || emailReminder.MatchString(b) {
			return loc[1] - len(reminderTag)
		}
	}
	return -1
}

// email tapa el email de la cuenta de un recordatorio.
func (s *sharer) email(block string) (string, bool) {
	n := 0
	out := emailReminder.ReplaceAllStringFunc(block, func(m string) string {
		p := emailReminder.FindStringSubmatch(m)
		same, a := hideEmail(p[2])
		next, b := p[4], false
		if !strings.HasPrefix(next, "#") { // otro apartado
			next, b = hideEmail(next)
		}
		if !a && !b {
			return m
		}
		n++
		return p[1] + same + p[3] + next
	})
	s.Stats.Identity += n
	return out, n > 0
}

// hideEmail tapa un trozo de línea del apartado del email, salvo el cierre
// del recordatorio.
func hideEmail(line string) (string, bool) {
	body, end := line, ""
	if i := strings.Index(line, reminderEnd); i >= 0 {
		body, end = line[:i], line[i:]
	}
	value := strings.Trim(body, " \t\r:")
	if value == "" || domain.IsShareMarker(value) {
		return line, false
	}
	return body[:strings.Index(body, value)] + domain.ShareMarker + end, true
}

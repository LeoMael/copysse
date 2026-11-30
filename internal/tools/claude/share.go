package claude

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
)

// Lo que sale hacia un grupo (auditoría A1 de la fase 2): Claude Code guarda
// dentro del propio registro el texto de CLAUDE.md y de la memoria del
// proyecto (adjuntos «instructions» y de memoria), el email de la cuenta
// (session_context), la cuenta y la organización (session-owner,
// credential_org), el cuerpo de las habilidades y, en algunas versiones, el
// prompt de sistema y las peticiones al modelo. El filtro es una lista blanca de tipos de registro y
// de adjunto: el contenido de los demás se cambia por domain.ShareMarker sin
// quitar la línea, para no romper la cadena uuid/parentUuid.

var _ app.ShareScrubber = (*Tool)(nil)

// shareTypes son los registros que viajan (sin los campos de identidad).
var shareTypes = map[string]bool{
	"user": true, "assistant": true, "system": true, "summary": true, "custom-title": true, "ai-title": true,
	"tag": true, "last-prompt": true, "file-history-snapshot": true, "file-history-delta": true,
	"queue-operation": true, "mode": true, "permission-mode": true, "agent-name": true, "agent-color": true,
	"agent-setting": true, "pr-link": true, "worktree-state": true, "content-replacement": true, "relocated": true,
	"session-owner": true, "hybrid-organization": true, "progress": true,
	"marble-origami-commit": true, "marble-origami-snapshot": true,
}

// shareAttachments son los adjuntos que son parte de la conversación
// (archivos que el agente leyó o editó, mensajes en cola, planes, tareas).
var shareAttachments = map[string]bool{
	"file": true, "edited_text_file": true, "edited_image_file": true, "queued_command": true,
	"compact_file_reference": true, "plan_file_reference": true, "plan_mode": true, "plan_mode_exit": true,
	"plan_mode_reentry": true, "todo": true, "todo_reminder": true, "task_status": true, "date": true,
	"read_truncation_notice": true, "selected_lines_in_ide": true, "opened_file_in_ide": true,
	"diagnostics": true, "directory": true, "new_directory": true, "pdf_reference": true, "image": true,
	"total_tokens_reminder": true, "silent_turn_reminder": true, "model": true,
}

// structuralKeys se conservan en un registro desconocido: la cadena de la
// conversación y lo que la ordena.
var structuralKeys = map[string]bool{"type": true, "subtype": true, "uuid": true, "parentUuid": true,
	"logicalParentUuid": true, "leafUuid": true, "messageId": true, "sessionId": true, "session_id": true,
	"timestamp": true, "isSidechain": true, "userType": true, "version": true, "cwd": true, "gitBranch": true,
	"role": true}

// titleKeys son los registros con un título: viaja sin posibles secretos.
var titleKeys = map[string]string{"ai-title": "aiTitle", "custom-title": "customTitle", "summary": "summary",
	"agent-name": "agentName"}

// ShareFilter (app.ShareScrubber) filtra el .jsonl de cada sesión y los de su
// carpeta hermana (subagentes); la memoria y los checkpoints solo van con
// --with-memory y --with-checkpoints, que ya se confirmaron.
func (t *Tool) ShareFilter(dst string, r app.ShareRules) func([]byte) []byte {
	if !strings.HasPrefix(dst, bundleSessions+"/") {
		return nil
	}
	sh := &sharer{ShareRules: r, files: map[string]bool{}, skills: map[string]bool{}}
	return pathmap.FilterRecords(sh.record, func() { r.Stats.Invalid++ })
}

// sharer filtra los registros de una entrada, en orden.
type sharer struct {
	app.ShareRules
	// files son los usos de herramienta sobre archivos de instrucciones o
	// memoria y skills los que abren una habilidad (por id): su resultado
	// llega en otro registro.
	files, skills map[string]bool
	// command es el uuid del último mensaje con una orden del usuario
	// (/algo): el cuerpo de la orden es su hijo.
	command string
}

// record filtra un registro; true si cambió.
func (s *sharer) record(rec map[string]any) bool {
	typ, _ := rec["type"].(string)
	changed := s.identity(rec)
	switch {
	case isEntry(rec):
		return s.entry(rec) || changed
	case titleKeys[typ] != "":
		return s.title(rec, titleKeys[typ]) || changed
	case typ == "content-replacement":
		return s.replacements(rec) || changed
	case shareTypes[typ]:
		return s.nested(rec) || changed
	}
	if blankExcept(rec, structuralKeys) > 0 {
		s.Stats.AddOther(typeLabel(typ))
		return true
	}
	return changed
}

// isEntry dice si rec es un registro de la conversación o un adjunto, en el
// primer nivel o dentro de otro (los de progreso de un subagente).
func isEntry(rec map[string]any) bool {
	switch rec["type"] {
	case "attachment":
		return true
	case "user", "assistant":
		_, ok := rec["message"].(map[string]any)
		return ok
	}
	return false
}

func (s *sharer) entry(rec map[string]any) bool {
	switch rec["type"] {
	case "attachment":
		return s.attachment(rec)
	case "assistant":
		return s.assistant(rec)
	}
	return s.user(rec)
}

// nested filtra los registros que rec lleva dentro.
func (s *sharer) nested(rec map[string]any) bool {
	changed := false
	for k, v := range rec {
		if k == "message" || k == "toolUseResult" || k == "snapshot" {
			continue
		}
		pathmap.WalkObjects(v, func(obj map[string]any) bool {
			if !isEntry(obj) {
				return true
			}
			changed = s.entry(obj) || changed
			return false
		})
	}
	return changed
}

// title quita los posibles secretos de un título.
func (s *sharer) title(rec map[string]any, key string) bool {
	old, _ := rec[key].(string)
	if s.Title(old) == old {
		return false
	}
	rec[key] = s.Title(old)
	return true
}

// attachment deja los adjuntos de la conversación, salvo los de un archivo
// de instrucciones o memoria; tapa los de instrucciones y memoria (salvo
// --with-memory) y los demás, que son contexto que la herramienta añade sola.
func (s *sharer) attachment(rec map[string]any) bool {
	att, _ := rec["attachment"].(map[string]any)
	kind, _ := att["type"].(string)
	personal := memoryAttachment(kind)
	keep := isType
	if shareAttachments[kind] {
		if personal = personalAttachment(att); !personal {
			return s.reminders(rec)
		}
		keep = isTypeOrPath
	}
	if personal {
		return s.blankMemory(rec, keep, "attachment", "rendered")
	}
	n := blankFields(rec, keep, "attachment", "rendered")
	if n > 0 {
		s.Stats.AddOther("attachment:" + typeLabel(kind))
	}
	return n > 0
}

// reminders tapa los recordatorios de un adjunto que viaja.
func (s *sharer) reminders(rec map[string]any) bool {
	changed := false
	for _, k := range []string{"attachment", "rendered"} {
		v, ok := rec[k]
		if !ok {
			continue
		}
		var n int
		rec[k], n = pathmap.MapStrings(v, func(t string) (string, bool) { return s.reminder(t, false) })
		changed = changed || n > 0
	}
	return changed
}

// blankMemory tapa los textos de las claves names de obj, que son de
// instrucciones o memoria (salvo --with-memory, que los deja).
func (s *sharer) blankMemory(obj map[string]any, keep func(string) bool, names ...string) bool {
	if s.WithMemory {
		s.Stats.KeptMemory++
		return false
	}
	if blankFields(obj, keep, names...) == 0 {
		return false
	}
	s.Stats.Memory++
	return true
}

// blankFields tapa los textos de las claves names de obj y devuelve cuántos.
func blankFields(obj map[string]any, keep func(string) bool, names ...string) int {
	n := 0
	for _, k := range names {
		if v, ok := obj[k]; ok {
			var c int
			obj[k], c = pathmap.BlankStrings(v, shareBlanks(keep))
			n += c
		}
	}
	return n
}

// memoryAttachment: adjuntos con el texto de CLAUDE.md o de la memoria.
func memoryAttachment(kind string) bool {
	return kind == "instructions" || kind == "claude_md" || strings.Contains(kind, "memory")
}

// blankExcept tapa los textos de rec salvo los de las claves de keep (en el
// primer nivel). Devuelve cuántos tapó.
func blankExcept(rec map[string]any, keep map[string]bool) int {
	n := 0
	for k, v := range rec {
		if keep[k] {
			continue
		}
		var c int
		rec[k], c = pathmap.BlankStrings(v, shareBlanks(isType))
		n += c
	}
	return n
}

// shareBlanks tapa los textos, salvo los de las claves que keep elige.
func shareBlanks(keep func(string) bool) pathmap.Blanks {
	return pathmap.Blanks{Marker: domain.ShareMarker, Done: domain.IsShareMarker, Keep: keep}
}

func isType(k string) bool { return k == "type" }

func typeLabel(t string) string {
	if t == "" {
		return "(sin tipo)"
	}
	return t
}

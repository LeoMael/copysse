package claude

import (
	"regexp"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
)

// Lo que sale hacia un grupo (auditoría A1 de la fase 2): Claude Code guarda
// dentro del propio registro el texto de CLAUDE.md y de la memoria del
// proyecto (adjuntos «instructions» y de memoria), el email de la cuenta
// (session_context), la cuenta y la organización (session-owner,
// credential_org) y, en algunas versiones, el prompt de sistema y las
// peticiones al modelo. El filtro es una lista blanca de tipos de registro y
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

// identityKeys nunca viajan, en ningún registro (fuera del mensaje).
var identityKeys = map[string]bool{"accountUuid": true, "organizationUuid": true, "userEmail": true,
	"emailAddress": true, "oauthAccount": true}

// structuralKeys se conservan en un registro desconocido: la cadena de la
// conversación y lo que la ordena.
var structuralKeys = map[string]bool{"type": true, "subtype": true, "uuid": true, "parentUuid": true,
	"logicalParentUuid": true, "leafUuid": true, "messageId": true, "sessionId": true, "session_id": true,
	"timestamp": true, "isSidechain": true, "userType": true, "version": true, "cwd": true, "gitBranch": true,
	"role": true}

// oldMemory reconoce el texto de CLAUDE.md o de MEMORY.md que las versiones
// antiguas metían en un <system-reminder> del mensaje del usuario.
var oldMemory = regexp.MustCompile(`Contents of [^\n]*(?:CLAUDE(?:\.local)?\.md|MEMORY\.md)`)

// ShareFilter (app.ShareScrubber) filtra el .jsonl de cada sesión y los de su
// carpeta hermana (subagentes); la memoria y los checkpoints solo van con
// --with-memory y --with-checkpoints, que ya se confirmaron.
func (t *Tool) ShareFilter(dst string, withMemory bool, st *app.ShareStats) func([]byte) []byte {
	if !strings.HasPrefix(dst, bundleSessions+"/") {
		return nil
	}
	sh := sharer{withMemory: withMemory, st: st}
	return func(line []byte) []byte { return pathmap.EditRecord(line, sh.record) }
}

type sharer struct {
	withMemory bool
	st         *app.ShareStats
}

// record filtra un registro; true si cambió.
func (s sharer) record(rec map[string]any) bool {
	typ, _ := rec["type"].(string)
	changed := s.identity(rec)
	switch {
	case typ == "attachment":
		return s.attachment(rec) || changed
	case typ == "user":
		return s.oldReminders(rec) || changed
	case shareTypes[typ]:
		return changed
	}
	if blankExcept(rec, structuralKeys) > 0 {
		s.st.AddOther(typeLabel(typ))
		return true
	}
	return changed
}

// identity quita del registro, fuera del mensaje y de la salida de las
// herramientas, el email y los identificadores de la cuenta.
func (s sharer) identity(rec map[string]any) bool {
	n := 0
	for k, v := range rec {
		switch {
		case identityKeys[k]:
			delete(rec, k)
			n++
		case k != "message" && k != "toolUseResult":
			n += pathmap.DeleteKeys(v, identityKeys)
		}
	}
	s.st.Identity += n
	return n > 0
}

// attachment deja los adjuntos de la conversación; tapa los de
// instrucciones y memoria (salvo --with-memory) y los demás, que son
// contexto que la herramienta añade sola.
func (s sharer) attachment(rec map[string]any) bool {
	att, _ := rec["attachment"].(map[string]any)
	kind, _ := att["type"].(string)
	switch {
	case shareAttachments[kind]:
		return false
	case memoryAttachment(kind) && s.withMemory:
		s.st.KeptMemory++
		return false
	}
	n := 0
	if att != nil {
		_, n = pathmap.BlankStrings(att, domain.ShareMarker, isType)
	}
	if r, ok := rec["rendered"]; ok {
		var m int
		rec["rendered"], m = pathmap.BlankStrings(r, domain.ShareMarker, isType)
		n += m
	}
	if n == 0 {
		return false
	}
	if memoryAttachment(kind) {
		s.st.Memory++
	} else {
		s.st.AddOther("attachment:" + typeLabel(kind))
	}
	return true
}

// oldReminders tapa el texto de CLAUDE.md o MEMORY.md que algunas versiones
// guardaban dentro del mensaje del usuario (salvo --with-memory).
func (s sharer) oldReminders(rec map[string]any) bool {
	msg, ok := rec["message"].(map[string]any)
	if !ok {
		return false
	}
	var n int
	msg["content"], n = pathmap.MapStrings(msg["content"], func(v string) (string, bool) {
		if !strings.Contains(v, "<system-reminder>") || !oldMemory.MatchString(v) {
			return v, false
		}
		if s.withMemory {
			s.st.KeptMemory++
			return v, false
		}
		s.st.Memory++
		return domain.ShareMarker, true
	})
	return n > 0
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
		rec[k], c = pathmap.BlankStrings(v, domain.ShareMarker, isType)
		n += c
	}
	return n
}

func isType(k string) bool { return k == "type" }

func typeLabel(t string) string {
	if t == "" {
		return "(sin tipo)"
	}
	return t
}

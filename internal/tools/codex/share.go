package codex

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
	"copysse/internal/infra/text"
)

// Lo que sale hacia un grupo (auditoría A1 e I1 de la fase 2): Codex guarda
// en el rollout el AGENTS.md del proyecto y el de $CODEX_HOME como un
// mensaje del usuario («# AGENTS.md instructions for …» o
// <user_instructions>), las instrucciones del desarrollador de config.toml y
// las habilidades como mensajes «developer», el prompt de sistema entero en
// session_meta.base_instructions y quién lo escribió (creator_user_id,
// creator_account_id, git.repository_url). El filtro es una lista blanca de
// tipos de registro: el contenido de los demás se cambia por
// domain.ShareMarker sin quitar la línea.

var _ app.ShareScrubber = (*Tool)(nil)

// shareTypes son los registros que viajan (después de filtrarlos).
var shareTypes = map[string]bool{"session_meta": true, "response_item": true, "event_msg": true,
	"turn_context": true, "compacted": true}

// instructionPrefixes empiezan el texto de AGENTS.md que Codex inyecta.
var instructionPrefixes = []string{"# AGENTS.md instructions for", "<user_instructions>"}

// systemTags empiezan los mensajes «developer» que escribe Codex mismo
// (permisos, entorno, modo): los demás son instrucciones de la persona.
var systemTags = []string{"<permissions instructions>", "<collaboration_mode>", "<environment_context>",
	"<multi_agent_mode>", "<multi_agent_role>", "<tools>", "<turn_aborted>", "<recommended_plugins>"}

// creatorKeys de session_meta identifican la cuenta que escribió el chat.
var creatorKeys = map[string]bool{"creator_user_id": true, "creator_account_id": true}

// ShareFilter (app.ShareScrubber) filtra los rollouts; el índice de sesiones
// solo lleva títulos y fechas.
func (t *Tool) ShareFilter(dst string, withMemory bool, st *app.ShareStats) func([]byte) []byte {
	if !strings.HasPrefix(dst, bundleSessions) {
		return nil
	}
	sh := sharer{withMemory: withMemory, st: st}
	return func(line []byte) []byte { return pathmap.EditRecord(line, sh.record) }
}

type sharer struct {
	withMemory bool
	st         *app.ShareStats
}

func (s sharer) record(rec map[string]any) bool {
	typ, _ := rec["type"].(string)
	if !shareTypes[typ] {
		return s.other(rec, typ)
	}
	changed := s.agentsText(rec)
	payload, _ := rec["payload"].(map[string]any)
	switch typ {
	case "session_meta":
		changed = s.meta(payload) || changed
	case "response_item":
		changed = s.developer(payload) || changed
	}
	return changed
}

// other tapa un registro de un tipo que no está en la lista blanca.
func (s sharer) other(rec map[string]any, typ string) bool {
	n := 0
	for k, v := range rec {
		if k == "type" || k == "timestamp" {
			continue
		}
		var c int
		rec[k], c = pathmap.BlankStrings(v, domain.ShareMarker, isType)
		n += c
	}
	if n == 0 {
		return false
	}
	if typ == "" {
		typ = "(sin tipo)"
	}
	s.st.AddOther(typ)
	return true
}

// agentsText tapa, en cualquier parte del registro (también en el
// historial de una compactación), el texto de AGENTS.md (salvo
// --with-memory).
func (s sharer) agentsText(rec map[string]any) bool {
	_, n := pathmap.MapStrings(rec, func(v string) (string, bool) {
		if !hasAnyPrefix(strings.TrimSpace(v), instructionPrefixes) {
			return v, false
		}
		return s.memory(v)
	})
	return n > 0
}

// meta quita de session_meta la cuenta y el prompt de sistema (con el que el
// agente de quien lo recibe arrancaría al seguirlo: I1), las instrucciones
// de las versiones antiguas (salvo --with-memory) y las credenciales del
// remoto.
func (s sharer) meta(p map[string]any) bool {
	if p == nil {
		return false
	}
	n := pathmap.DeleteKeys(p, creatorKeys)
	s.st.Identity += n
	if _, ok := p["base_instructions"]; ok {
		delete(p, "base_instructions")
		s.st.AddOther("session_meta:base_instructions")
		n++
	}
	if v, ok := p["instructions"].(string); ok && v != "" {
		if nv, ch := s.memory(v); ch {
			p["instructions"], n = nv, n+1
		}
	}
	if git, ok := p["git"].(map[string]any); ok {
		if u, ok := git["repository_url"].(string); ok && text.StripRemoteCredentials(u) != u {
			git["repository_url"] = text.StripRemoteCredentials(u)
			s.st.Identity++
			n++
		}
	}
	return n > 0
}

// developer tapa los mensajes «developer» que no escribió Codex mismo: las
// instrucciones de config.toml, las habilidades, la personalidad (salvo
// --with-memory).
func (s sharer) developer(p map[string]any) bool {
	if p == nil || p["type"] != "message" || p["role"] != "developer" {
		return false
	}
	blocks, _ := p["content"].([]any)
	n := 0
	for _, b := range blocks {
		block, _ := b.(map[string]any)
		v, ok := block["text"].(string)
		t := strings.TrimSpace(v)
		if !ok || t == "" || t == domain.ShareMarker || hasAnyPrefix(t, systemTags) {
			continue
		}
		if nv, ch := s.memory(v); ch {
			block["text"], n = nv, n+1
		}
	}
	return n > 0
}

// memory decide qué hacer con un texto de instrucciones o memoria.
func (s sharer) memory(v string) (string, bool) {
	if s.withMemory {
		s.st.KeptMemory++
		return v, false
	}
	s.st.Memory++
	return domain.ShareMarker, true
}

func hasAnyPrefix(s string, ps []string) bool {
	for _, p := range ps {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func isType(k string) bool { return k == "type" }

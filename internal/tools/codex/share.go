package codex

import (
	"regexp"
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
// las habilidades como mensajes «developer» (también en el historial de una
// compactación y en los ajustes de cada turno), el prompt de sistema entero en
// session_meta.base_instructions y quién lo escribió (creator_user_id,
// creator_account_id, git.repository_url). El filtro es una lista blanca de
// tipos de registro: el contenido de los demás se cambia por
// domain.ShareMarker sin quitar la línea.

var _ app.ShareScrubber = (*Tool)(nil)

// shareTypes son los registros que viajan (después de filtrarlos).
var shareTypes = map[string]bool{"session_meta": true, "response_item": true, "event_msg": true,
	"turn_context": true, "compacted": true}

// instructionText empieza el texto de AGENTS.md, o el de una habilidad, que
// Codex inyecta como mensaje del usuario.
var instructionText = regexp.MustCompile(`^\s*(?:# AGENTS\.md instructions for|<user_instructions>|<INSTRUCTIONS>\s|` +
	`<skill>\s*<name>)`)

// instructionKeys son las instrucciones de la persona, en cualquier registro.
var instructionKeys = map[string]bool{"user_instructions": true, "developer_instructions": true}

// systemTags empiezan los mensajes «developer» que escribe Codex mismo
// (permisos, entorno, modo): los demás son instrucciones de la persona.
var systemTags = []string{"<permissions instructions>", "<collaboration_mode>", "<environment_context>",
	"<multi_agent_mode>", "<multi_agent_role>", "<tools>", "<turn_aborted>", "<recommended_plugins>"}

// accountKey son las claves de la cabecera y de los turnos que identifican
// la cuenta que escribió el chat.
var accountKey = regexp.MustCompile(`^(?:creator_)?(?:(?:user|account|organization|org|workspace)_(?:id|uuid|name|email)|email)$`)

// ShareFilter (app.ShareScrubber) filtra los rollouts; del índice de
// sesiones, los títulos.
func (t *Tool) ShareFilter(dst string, r app.ShareRules) func([]byte) []byte {
	sh := sharer{r}
	bad := func() { r.Stats.Invalid++ }
	switch {
	case dst == bundleIndex:
		return pathmap.FilterRecords(sh.title, bad)
	case strings.HasPrefix(dst, bundleSessions):
		return pathmap.FilterRecords(sh.record, bad)
	}
	return nil
}

type sharer struct{ app.ShareRules }

func (s sharer) record(rec map[string]any) bool {
	typ, _ := rec["type"].(string)
	if !shareTypes[typ] {
		return s.other(rec, typ)
	}
	changed := s.agentsText(rec)
	payload, _ := rec["payload"].(map[string]any)
	if payload == nil {
		return changed
	}
	switch typ {
	case "session_meta":
		changed = s.meta(payload) || changed
	case "turn_context":
		changed = s.account(payload) || changed
	case "event_msg":
		changed = s.title(payload) || changed
	}
	pathmap.WalkObjects(payload, func(obj map[string]any) bool {
		changed = s.object(obj) || changed
		return true
	})
	return changed
}

// object filtra un objeto de cualquier parte de un registro: los mensajes
// «developer», las instrucciones y las ediciones de archivos de instrucciones
// o de memoria.
func (s sharer) object(obj map[string]any) bool {
	changed := s.developer(obj)
	for k := range instructionKeys {
		changed = s.blank(obj, k) || changed
	}
	if changes, ok := obj["changes"].(map[string]any); ok {
		for p := range changes {
			changed = (domain.IsPersonalPath(p) && s.blank(changes, p)) || changed
		}
	}
	return s.patches(obj) || changed
}

// title quita los posibles secretos del nombre de un chat.
func (s sharer) title(obj map[string]any) bool {
	old, _ := obj["thread_name"].(string)
	if s.Title(old) == old {
		return false
	}
	obj["thread_name"] = s.Title(old)
	return true
}

// account quita las claves de la cuenta.
func (s sharer) account(p map[string]any) bool {
	n := pathmap.DeleteKeys(p, accountKey.MatchString, nil)
	s.Stats.Identity += n
	return n > 0
}

// blank tapa los textos de una clave con instrucciones o memoria (salvo
// --with-memory).
func (s sharer) blank(obj map[string]any, key string) bool {
	v, ok := obj[key]
	if !ok || v == nil || v == "" {
		return false
	}
	if s.WithMemory {
		s.Stats.KeptMemory++
		return false
	}
	var n int
	if obj[key], n = pathmap.BlankStrings(v, shareBlanks); n > 0 {
		s.Stats.Memory++
	}
	return n > 0
}

// other tapa un registro de un tipo que no está en la lista blanca.
func (s sharer) other(rec map[string]any, typ string) bool {
	n := 0
	for k, v := range rec {
		if k == "type" || k == "timestamp" {
			continue
		}
		var c int
		rec[k], c = pathmap.BlankStrings(v, shareBlanks)
		n += c
	}
	if n == 0 {
		return false
	}
	if typ == "" {
		typ = "(sin tipo)"
	}
	s.Stats.AddOther(typ)
	return true
}

// agentsText tapa, en cualquier parte del registro (también en el
// historial de una compactación), el texto de AGENTS.md (salvo
// --with-memory).
func (s sharer) agentsText(rec map[string]any) bool {
	_, n := pathmap.MapStrings(rec, func(v string) (string, bool) {
		if !instructionText.MatchString(v) {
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
	n := 0
	if s.account(p) {
		n++
	}
	if _, ok := p["base_instructions"]; ok {
		delete(p, "base_instructions")
		s.Stats.AddOther("session_meta:base_instructions")
		n++
	}
	if s.blank(p, "instructions") {
		n++
	}
	if git, ok := p["git"].(map[string]any); ok {
		if u, ok := git["repository_url"].(string); ok && text.StripRemoteCredentials(u) != u {
			git["repository_url"] = text.StripRemoteCredentials(u)
			s.Stats.Identity++
			n++
		}
	}
	return n > 0
}

// developer tapa los mensajes «developer» que no escribió Codex mismo: las
// instrucciones de config.toml, las habilidades, la personalidad (salvo
// --with-memory).
func (s sharer) developer(p map[string]any) bool {
	if p["type"] != "message" || p["role"] != "developer" {
		return false
	}
	blocks, _ := p["content"].([]any)
	n := 0
	for _, b := range blocks {
		block, _ := b.(map[string]any)
		v, ok := block["text"].(string)
		t := strings.TrimSpace(v)
		if !ok || t == "" || domain.IsShareMarker(t) || hasAnyPrefix(t, systemTags) {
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
	if s.Memory() {
		return v, false
	}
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

// shareBlanks tapa los textos de un registro, salvo el tipo de cada cosa.
var shareBlanks = pathmap.Blanks{Marker: domain.ShareMarker, Done: domain.IsShareMarker, Keep: isType}

func isType(k string) bool { return k == "type" || k == "move_path" }

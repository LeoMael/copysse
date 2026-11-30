package app

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// shareWarnings dicen lo que viaja a un grupo además del texto y lo que no:
// rutas de este equipo, los posibles secretos, lo que el filtro tapó y las
// conversaciones cuyo id ya usa otra persona del grupo.
func (h *Hub) shareWarnings(v *view, pv *HubPushPreview, items []pushItem) []domain.Warning {
	where := ""
	for _, it := range items {
		if uploads(it.status) && it.lc.session.Cwd != "" {
			where = " (como " + it.lc.session.Cwd + ")"
			break
		}
	}
	private := shareScope
	if pv.WithMemory {
		private = "van también tus instrucciones del agente y la memoria del proyecto; copysse tapa los datos de tu cuenta " +
			"(email e identificadores) que reconoce"
	}
	out := []domain.Warning{{Code: domain.WarnTeamShare, Text: fmt.Sprintf("%s. Las conversaciones llevan rutas de "+
		"este equipo%s; %s. El grupo %s las verá.", domain.TeamShareText, where, private, v.space)}}
	out = append(out, secretsWarning(pv)...)
	out = append(out, scrubWarnings(pv)...)
	return append(out, h.clashWarnings(v, items)...)
}

// secretsWarning cuenta los posibles secretos de toda la subida.
func secretsWarning(pv *HubPushPreview) []domain.Warning {
	total, chats := 0, 0
	for _, l := range pv.Chats {
		if n := domain.SecretTotal(l.Secrets); n > 0 {
			total, chats = total+n, chats+1
		}
	}
	if total == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnSecrets, Text: fmt.Sprintf("%s con posibles secretos en %s "+
		"(arriba, el tipo de cada uno; nunca se muestra el valor): revísalas antes de subirlas al grupo",
		text.Pluralf(total, "%d línea", "%d líneas"), text.Pluralf(chats, "%d conversación", "%d conversaciones"))}}
}

// scrubWarnings dicen qué registros que no son de la conversación se taparon
// (por tipo), cuántas líneas ilegibles se quitaron y qué
// conversaciones viajan sin revisar.
func scrubWarnings(pv *HubPushPreview) []domain.Warning {
	other, invalid := map[string]int{}, 0
	var unchecked []string
	for _, l := range pv.Chats {
		if l.Share == nil {
			continue
		}
		for k, n := range l.Share.Other {
			other[k] += n
		}
		invalid += l.Share.Invalid
		if l.Share.Unchecked {
			unchecked = append(unchecked, shortID(l.ID))
		}
	}
	var out []domain.Warning
	if len(other) > 0 {
		kinds, total := make([]string, 0, len(other)), 0
		for k, n := range other {
			kinds, total = append(kinds, k), total+n
		}
		sort.Strings(kinds)
		out = append(out, domain.Warning{Code: domain.WarnTeamScrub, Text: fmt.Sprintf("Se %s %s que no son de la "+
			"conversación (contexto que el agente añade solo o tipos que copysse no conoce: %s): quien la siga no "+
			"tendrá ese contexto", text.Plural(total, "tapa", "tapan"), text.Pluralf(total, "%d registro", "%d registros"),
			strings.Join(kinds, ", "))})
	}
	if invalid > 0 {
		out = append(out, domain.Warning{Code: domain.WarnTeamScrub, Text: text.Pluralf(invalid, "Se quita %d línea ilegible",
			"Se quitan %d líneas ilegibles") + " (la herramienta no las lee y copysse no puede saber qué llevan)"})
	}
	if len(unchecked) > 0 {
		out = append(out, domain.Warning{Code: domain.WarnTeamScrub, Text: "copysse no sabe revisar " +
			text.Plural(len(unchecked), "la conversación ", "las conversaciones ") + strings.Join(unchecked, ", ") +
			": viajan tal cual, quizá con tus instrucciones o datos de tu cuenta"})
	}
	return out
}

// clashWarnings avisan de cada conversación de este equipo cuyo id ya está
// en el grupo sin que la subiera este equipo (M2): otra persona pudo usar
// ese id a propósito para llevarse la tuya.
func (h *Hub) clashWarnings(v *view, items []pushItem) []domain.Warning {
	var out []domain.Warning
	for _, it := range items {
		if !uploads(it.status) || it.chat == nil || v.state.Chats[it.lc.key()] != nil {
			continue
		}
		by := "otra persona"
		if head := it.chat.Head(); head != nil {
			by = head.By.Label() + " (según el grupo)"
		}
		out = append(out, domain.Warning{Code: domain.WarnTeamIDClash, Text: fmt.Sprintf("Ya hay una conversación "+
			"con el id de «%s» (%s) que no subiste tú: la subió %s. Si sigues, la tuya se sube como rama aparte y en "+
			"ese id quedará la de esa persona (la tuya sigue entera en la rama).",
			text.Trunc(h.d.Secrets.Redact(it.lc.session.Label()), 60), shortID(it.lc.session.ID), by)})
	}
	return out
}

// uncheckedTools son las herramientas de la subida que no saben revisar sus
// registros (no son ShareScrubber), por su nombre.
func (h *Hub) uncheckedTools(pv *HubPushPreview) []string {
	var out []string
	for _, l := range pv.Chats {
		if l.Share == nil || !l.Share.Unchecked {
			continue
		}
		name := string(l.Tool)
		if t, err := lookupTool(h.d.Tools, l.Tool); err == nil {
			name, _ = Describe(t)
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// shortID son los 8 primeros caracteres de un id.
func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// redactLines tapa, en un grupo, los posibles secretos de los títulos que se
// enseñan (el título puede ser el primer mensaje; B2).
func (h *Hub) redactLines(v *view, lss ...[]HubChatLine) {
	if !v.team {
		return
	}
	for _, ls := range lss {
		for i := range ls {
			ls[i].Title = h.d.Secrets.Redact(ls[i].Title)
		}
	}
}

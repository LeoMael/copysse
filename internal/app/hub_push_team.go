package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ErrNoConsent: este equipo no dio su consentimiento para compartir con el
// grupo (team init o team join con --accept team_share).
var ErrNoConsent = errors.New("falta tu consentimiento para compartir conversaciones con el grupo")

// firstPromptLen es lo que se enseña del primer mensaje de cada chat.
const firstPromptLen = 160

// requireConsent falla si la subida va a un grupo sin el consentimiento
// guardado en el estado local (§4.3).
func requireConsent(v *view) error {
	if !v.team || (v.state.Team != nil && !v.state.Team.ConsentAt.IsZero()) {
		return nil
	}
	return fmt.Errorf("%w %s: únete con «copysse team join %s --accept %s» (o créalo con team init)",
		ErrNoConsent, v.space, v.space, domain.ConfirmTeamShare)
}

// pushAsks son las confirmaciones de push: subir; en un grupo, la de
// peligro team_new si van por primera vez conversaciones que no se eligieron
// por su id (con -y no bastaría para que todo el proyecto acabe en el
// grupo), y team_memory si va la memoria personal.
func pushAsks(v *view, pv *HubPushPreview, byID bool) []domain.Confirmation {
	asks := []domain.Confirmation{{ID: domain.ConfirmHubPush, Text: "¿Subir " +
		text.Pluralf(len(pv.Chats), "%d conversación", "%d conversaciones") + " a " + v.srv.Name + "?"}}
	if n := newToTeam(v, pv); n > 0 && !byID {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmTeamNew, Danger: true, Text: fmt.Sprintf(
			"%s aún no %s en el grupo %s y se compartirán ahora con todas sus personas (arriba, cuáles). Para subir solo "+
				"algunas, nómbralas por su id. ¿Compartirlas?", text.Pluralf(n, "%d conversación", "%d conversaciones"),
			text.Plural(n, "está", "están"), v.space)})
	}
	if v.team && pv.WithMemory {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmTeamMemory, Danger: true, Text: fmt.Sprintf(
			"--with-memory sube también la memoria de cada proyecto (memory/), que es tuya: todas las personas del "+
				"grupo %s podrán leerla. ¿Subirla?", v.space)})
	}
	return asks
}

// newToTeam cuenta las conversaciones que irían al grupo por primera vez
// (no están en el índice ni son una rama que copysse hizo de una que sí).
func newToTeam(v *view, pv *HubPushPreview) int {
	if !v.team {
		return 0
	}
	n := 0
	for _, l := range pv.Chats {
		if b := v.state.Chats[domain.ChatKey(l.Tool, l.ID)]; l.Status == SyncLocalOnly && (b == nil || b.Parent == nil) {
			n++
		}
	}
	return n
}

// completePush añade a la vista previa los avisos de las herramientas
// experimentales y, en un grupo, el detalle de §4.3.
func (h *Hub) completePush(ctx context.Context, v *view, pv *HubPushPreview, items []pushItem) error {
	pv.Warnings = append(pv.Warnings, h.experimentalWarnings(chatTools(pv.Chats), "push")...)
	if !v.team || len(pv.Chats) == 0 {
		return nil
	}
	pv.Team = true
	i := 0
	for _, it := range items {
		if !uploads(it.status) {
			continue
		}
		l := &pv.Chats[i]
		i++
		l.Modified = it.lc.session.ModTime.UTC()
		l.Title = h.d.Secrets.Redact(l.Title)
		l.FirstPrompt = text.Trunc(h.d.Secrets.Redact(it.lc.session.FirstPrompt), firstPromptLen)
		found, err := h.scanChat(ctx, it.lc, pv.WithMemory)
		if err != nil {
			return fmt.Errorf("buscar posibles secretos en %s: %w", it.lc.session.ID, err)
		}
		l.Secrets = found
	}
	pv.Warnings = append(pv.Warnings, shareWarnings(v, pv, items)...)
	return nil
}

// shown es el título que se enseña de un chat subido: en un grupo, sin
// posibles secretos (el título puede ser el primer mensaje).
func (h *Hub) shown(v *view, title string) string {
	if v.team {
		return h.d.Secrets.Redact(title)
	}
	return title
}

// scanChat cuenta los posibles secretos de lo que llevaría el paquete del
// chat (el mismo plan de exportación que se subirá).
func (h *Hub) scanChat(ctx context.Context, lc localChat, withMemory bool) ([]domain.SecretCount, error) {
	var out []domain.SecretCount
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: withMemory}
	err := h.d.Sessions.ScanExport(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, func(es []ExportEntry) error {
		var err error
		out, err = h.d.Secrets.ScanSecrets(ctx, es)
		return err
	})
	return out, err
}

// shareWarnings dicen lo que viaja además del texto: rutas de este equipo,
// el identificador de la cuenta y, si los hay, cuántos posibles secretos.
func shareWarnings(v *view, pv *HubPushPreview, items []pushItem) []domain.Warning {
	where := ""
	for _, it := range items {
		if uploads(it.status) && it.lc.session.Cwd != "" {
			where = " (como " + it.lc.session.Cwd + ")"
			break
		}
	}
	out := []domain.Warning{{Code: domain.WarnTeamShare, Text: fmt.Sprintf("%s. Las conversaciones llevan rutas de "+
		"este equipo%s y el identificador de la cuenta con la que se escribieron, y el grupo %s las verá.",
		domain.TeamShareText, where, v.space)}}
	total, chats := 0, 0
	for _, l := range pv.Chats {
		if n := domain.SecretTotal(l.Secrets); n > 0 {
			total, chats = total+n, chats+1
		}
	}
	if total > 0 {
		out = append(out, domain.Warning{Code: domain.WarnSecrets, Text: fmt.Sprintf("%s con posibles secretos en %s "+
			"(arriba, el tipo de cada uno; nunca se muestra el valor): revísalas antes de subirlas al grupo",
			text.Pluralf(total, "%d línea", "%d líneas"), text.Pluralf(chats, "%d conversación", "%d conversaciones"))})
	}
	return out
}

// experimentalWarnings avisan, una vez por herramienta, de las que son
// experimentales (p. ej. agy, §3): se suben, pero al bajarlas puede que no
// se reanuden con otra cuenta.
func (h *Hub) experimentalWarnings(tools []domain.ToolID, op string) []domain.Warning {
	var out []domain.Warning
	for _, id := range tools {
		name, ok := h.experimental(id)
		if !ok {
			continue
		}
		msg := "%s es EXPERIMENTAL en el servidor: su conversación se sube, pero al bajarla en otro equipo solo se " +
			"reanuda con la misma cuenta (la herramienta la comprueba en su servidor)"
		if op == "pull" {
			msg = "%s es EXPERIMENTAL: la conversación solo se reanuda con la misma cuenta con la que se escribió " +
				"(la herramienta la comprueba en su servidor); con otra puede fallar o empezar una nueva"
		}
		out = append(out, domain.Warning{Code: domain.WarnExperimental, Text: fmt.Sprintf(msg, name)})
	}
	return out
}

// experimental dice si la herramienta es experimental, con su nombre.
func (h *Hub) experimental(id domain.ToolID) (string, bool) {
	t, err := lookupTool(h.d.Tools, id)
	if err != nil {
		return "", false
	}
	name, exp := Describe(t)
	return name, exp
}

// chatTools son las herramientas de las líneas, sin repetir y en orden.
func chatTools(ls []HubChatLine) []domain.ToolID {
	var out []domain.ToolID
	seen := map[domain.ToolID]bool{}
	for _, l := range ls {
		if !seen[l.Tool] {
			seen[l.Tool] = true
			out = append(out, l.Tool)
		}
	}
	return out
}

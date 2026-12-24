package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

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
	return WithSteps(fmt.Errorf("%w %s: únete con «copysse team join %s --accept %s» (o créalo con team init)",
		ErrNoConsent, v.space, v.space, domain.ConfirmTeamShare), fmt.Sprintf("%v %s", ErrNoConsent, v.space), StepTeams)
}

// pushAsks son las confirmaciones de push: subir; en un grupo, la de
// peligro team_new si van por primera vez conversaciones que no se eligieron
// por su id (con -y no bastaría para que todo el proyecto acabe en el
// grupo), team_memory si van las instrucciones y la memoria, y experimental
// si va una conversación que copysse no sabe revisar (I4).
func (h *Hub) pushAsks(v *view, pv *HubPushPreview, byID bool) []domain.Confirmation {
	asks := []domain.Confirmation{{ID: domain.ConfirmHubPush, Text: "¿Subir " +
		text.Pluralf(len(pv.Chats), "%d conversación", "%d conversaciones") + " a " + v.srv.Name + "?"}}
	if !v.team {
		return append(plainAsks(v), asks...)
	}
	if n := newToTeam(v, pv); n > 0 && !byID {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmTeamNew, Danger: true, Text: fmt.Sprintf(
			"%s aún no %s en el grupo %s y se compartirán ahora con todas sus personas (arriba, cuáles). Para subir solo "+
				"algunas, elígelas una a una. ¿Compartirlas?", text.Pluralf(n, "%d conversación", "%d conversaciones"),
			text.Plural(n, "está", "están"), v.space)})
	}
	if pv.WithMemory {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmTeamMemory, Danger: true, Text: fmt.Sprintf(
			"Se suben también tus instrucciones del agente (CLAUDE.md, AGENTS.md) y la memoria de cada proyecto, que "+
				"son tuyas: todas las personas del grupo %s podrán leerlas. ¿Subirlas?", v.space)})
	}
	if names := h.uncheckedTools(pv); len(names) > 0 {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmExperimental, Danger: true, Text: fmt.Sprintf(
			"copysse no sabe revisar las conversaciones de %s (no puede tapar tus instrucciones ni los datos de tu "+
				"cuenta, y apenas busca secretos en ellas): el grupo %s las recibirá tal cual. ¿Subirlas?",
			strings.Join(names, ", "), v.space)})
	}
	return asks
}

// newToTeam cuenta las conversaciones que irían al grupo por primera vez
// desde este equipo: toda la que no tiene base aquí, aunque su id ya esté
// en el índice (otra persona pudo subir una con el mismo id para que la
// tuya salga como rama sin team_new: M2), y la que no está en el índice ni
// es una rama que copysse hizo de una que sí.
func newToTeam(v *view, pv *HubPushPreview) int {
	if !v.team {
		return 0
	}
	n := 0
	for _, l := range pv.Chats {
		b := v.state.Chats[domain.ChatKey(l.Tool, l.ID)]
		if b == nil || (l.Status == SyncLocalOnly && b.Parent == nil) {
			n++
		}
	}
	return n
}

// completePush añade a la vista previa los avisos de las herramientas
// experimentales y, en un grupo, el detalle de §4.3: quiénes lo verán, y
// por chat la fecha, el primer mensaje, los posibles secretos y lo que se
// tapó, todo sobre lo que saldría de verdad (con el filtro del grupo).
func (h *Hub) completePush(ctx context.Context, v *view, pv *HubPushPreview, items []pushItem) error {
	pv.Warnings = append(pv.Warnings, h.experimentalWarnings(chatTools(pv.Chats), "push")...)
	if !v.team || len(pv.Chats) == 0 {
		return nil
	}
	pv.Team = true
	pv.Members = memberNames(v.index)
	h.redactLines(v, pv.Behind)
	i := 0
	for _, it := range items {
		if !uploads(it.status) {
			continue
		}
		if err := h.teamLine(ctx, it, &pv.Chats[i], pv.WithMemory); err != nil {
			return err
		}
		i++
	}
	pv.Warnings = append(pv.Warnings, h.shareWarnings(v, pv, items)...)
	return nil
}

// teamLine completa la línea de un chat que va a un grupo.
func (h *Hub) teamLine(ctx context.Context, it pushItem, l *HubChatLine, withMemory bool) error {
	l.Modified = it.lc.session.ModTime.UTC()
	l.Title = h.d.Secrets.Redact(l.Title)
	l.FirstPrompt = text.Trunc(h.d.Secrets.Redact(it.lc.session.FirstPrompt), firstPromptLen)
	found, share, err := h.scanChat(ctx, it.lc, withMemory)
	if err != nil {
		return fmt.Errorf("buscar posibles secretos en %s: %w", it.lc.session.ID, err)
	}
	l.Secrets, l.Share = found, share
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
// chat en un grupo (el mismo plan de exportación, con el filtro del grupo y
// el manifiesto) y devuelve lo que el filtro tapó.
func (h *Hub) scanChat(ctx context.Context, lc localChat, withMemory bool) ([]domain.SecretCount, *ShareStats, error) {
	var out []domain.SecretCount
	req := ExportRequest{IDs: []string{lc.session.ID}, ProjectCwd: lc.session.Cwd, WithMemory: withMemory, ForTeam: true}
	st, err := h.d.Sessions.ScanExport(ctx, Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, req, func(es []ExportEntry) error {
		var err error
		out, err = h.d.Secrets.ScanSecrets(ctx, es)
		return err
	})
	return out, st, err
}

// memberNames son los miembros declarados del grupo, sin repetir.
func memberNames(idx *domain.HubIndex) []string {
	var out []string
	for _, m := range idx.Members {
		if !slices.Contains(out, m.Name) {
			out = append(out, m.Name)
		}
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

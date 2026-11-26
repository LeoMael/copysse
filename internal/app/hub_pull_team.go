package app

import (
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// pullAsks son las confirmaciones de pull: instalar y, por cada herramienta
// experimental que se instala (§3, agy), la de peligro experimental. Se
// piden antes de empezar: la importación de esas herramientas la vuelve a
// preguntar y, con --accept, ya está aceptada.
func (h *Hub) pullAsks(v *view, pv *HubPullPreview) []domain.Confirmation {
	asks := []domain.Confirmation{{ID: domain.ConfirmHubPull, Text: "¿Instalar " +
		text.Pluralf(len(pv.Chats), "%d conversación", "%d conversaciones") + " de " + v.srv.Name + "?"}}
	for _, id := range chatTools(pv.Chats) {
		if name, ok := h.experimental(id); ok {
			asks = append(asks, domain.Confirmation{ID: domain.ConfirmExperimental, Danger: true, Text: fmt.Sprintf(
				"Instalar conversaciones de %s es EXPERIMENTAL: puede que no se reanuden con otra cuenta ni en otro "+
					"equipo. ¿Seguir?", name)})
			break
		}
	}
	return asks
}

// foreign dice si, en un grupo, la última versión del chat no la subió este
// equipo (§4.2): entonces se sigue como rama, no se reanuda. Lo decide lo
// que sabe este equipo (su estado: la subió él, con esa revisión), nunca el
// autor del índice, que es declarado y otro miembro puede poner el tuyo
// (B5). En el espacio personal todo es de uno mismo.
func (h *Hub) foreign(v *view, ch *domain.HubChat) bool {
	head := ch.Head()
	if !v.team || head == nil {
		return false
	}
	b := v.state.Chats[domain.ChatKey(ch.Tool, ch.ID)]
	return b == nil || !b.Mine || b.Rev != head.N
}

// continueHints cambian la orden de reanudar por la de rama nativa
// (ForkResumer) en un chat ajeno. Sin ForkResumer se deja la de reanudar.
func (h *Hub) continueHints(ch *domain.HubChat, foreign bool, acc domain.Account, hints []ResumeHint) ([]ResumeHint, bool) {
	if !foreign {
		return hints, false
	}
	t, err := lookupTool(h.d.Tools, ch.Tool)
	if err != nil {
		return hints, false
	}
	fr, ok := As[ForkResumer](t)
	if !ok {
		return hints, false
	}
	out := make([]ResumeHint, 0, len(hints))
	for _, rh := range hints {
		if argv, env := fr.ForkArgs(acc, rh.SessionID); len(argv) > 0 {
			rh.Argv, rh.Env = argv, env
		}
		out = append(out, rh)
	}
	return out, true
}

// foreignWarning avisa, al bajar de un grupo, de las conversaciones que no
// subió este equipo (I1): su historial lo escribió otra persona (puede no
// ser real) y puede traer sus instrucciones para el agente, que el tuyo
// leerá al seguirla.
func (h *Hub) foreignWarning(v *view, items []pullItem) []domain.Warning {
	n := 0
	for _, it := range items {
		if it.work() && h.foreign(v, it.chat) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnForeignChat, Text: fmt.Sprintf("%s de otra persona del grupo: lo "+
		"que dicen lo escribió ella (puede no ser real) y pueden traer sus instrucciones para el agente. Al seguirlas, "+
		"tu agente las leerá como parte de la conversación: revísalas antes de dejarle hacer cambios.",
		text.Pluralf(n, "%d conversación es", "%d conversaciones son"))}}
}

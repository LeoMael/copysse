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

// foreign dice si la última versión del chat la subió otra persona u otro
// equipo de un grupo (§4.2): entonces se sigue como rama, no se reanuda.
// En el espacio personal todo es de uno mismo.
func (h *Hub) foreign(v *view, ch *domain.HubChat) bool {
	head := ch.Head()
	return v.team && head != nil && !head.By.Same(h.member(v))
}

// continueHints cambian la orden de reanudar por la de rama nativa
// (ForkResumer) en un chat ajeno. Sin ForkResumer se deja la de reanudar.
func (h *Hub) continueHints(v *view, ch *domain.HubChat, acc domain.Account, hints []ResumeHint) ([]ResumeHint, bool) {
	if !h.foreign(v, ch) {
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

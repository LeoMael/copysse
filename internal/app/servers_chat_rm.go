package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

var (
	// ErrChatHandedOff: la conversación tiene un traspaso vivo (o que se
	// trajo y se quedó) y no se borra del servidor.
	ErrChatHandedOff = errors.New("la conversación tiene un traspaso en el servidor")
	// ErrNotMine: en un grupo, la conversación no la subió este miembro.
	ErrNotMine = errors.New("esa conversación del grupo no es solo tuya")
	// ErrRemovalUnknown: se perdió la respuesta (también al cancelar a medias)
	// y el servidor pudo borrar las conversaciones. No es una cancelación
	// limpia aunque la envuelva.
	ErrRemovalUnknown = errors.New("no se sabe si se borró")
)

// ChatRemoveRequest es `server chat rm`. Los ids valen enteros, por su
// principio (8 caracteres o más) o como «herramienta:id», y con «@versión»
// (HubStoredChat.Ref) atan el borrado a lo que se vio.
type ChatRemoveRequest struct {
	Hub    HubTarget
	IDs    []string
	DryRun bool
}

// ChatRemovePreview es lo que se va a borrar del servidor. Lo de este
// equipo no se toca.
type ChatRemovePreview struct {
	Server   domain.Server
	Space    string
	Plain    bool // el workspace va sin cifrar
	Team     bool
	Chats    []HubStoredChat // su Ref ata el borrado a lo que se enseña
	Freed    int64           // lo que se libera en el servidor (sin lo que usa otro chat)
	Warnings []domain.Warning
	DryRun   bool
}

func (*ChatRemovePreview) isPreview() {}

// ChatRemoveResult es el resultado de RemoveChats.
type ChatRemoveResult struct {
	Server string
	Space  string
	Team   bool
	Rev    int
	// Removed son las borradas, con su estado de ahora: SyncLocalOnly si
	// sigue en este equipo, SyncNone si no y SyncUnknown si no se sabe.
	Removed []HubStoredChat
	Freed   int64
	// Warnings: se borró, pero algo de después falló.
	Warnings []domain.Warning
	DryRun   bool
	Preview  *ChatRemovePreview
}

// RemoveChats borra del servidor conversaciones guardadas, con todas sus
// versiones; nunca las de este equipo. Es irreversible: pide la confirmación
// de peligro server_chat_rm, que ata el borrado a las versiones enseñadas
// (aceptada de antemano, cada id tiene que llevar la suya). Los objetos se borran después de publicar el
// índice nuevo (los que ningún otro chat nombra) y el índice se confirma
// con la misma comprobación que push: si otro equipo escribió a la vez, se
// relee, y si cambió alguna de las elegidas no se borra nada.
func (c *ServerContent) RemoveChats(ctx context.Context, req ChatRemoveRequest, cf Confirmer) (*ChatRemoveResult, error) {
	if cf == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if len(req.IDs) == 0 {
		return nil, usageError("elige al menos una conversación")
	}
	h := c.d.Hub
	v, err := h.openWith(ctx, req.Hub, hasStored(req.IDs[0]))
	if err != nil {
		return nil, notJoined(domain.Server{Name: req.Hub.Server, Team: teamOf(req.Hub)}, err)
	}
	chats, pinned, err := pickStored(v, req.IDs)
	if err != nil {
		return nil, err
	}
	if err := c.removable(ctx, v, chats); err != nil {
		return nil, err
	}
	pv, err := h.removePreview(ctx, v, chats)
	if err != nil {
		return nil, err
	}
	pv.DryRun = req.DryRun
	res := &ChatRemoveResult{Server: v.srv.Name, Space: v.space, Team: v.team, Rev: v.head.Rev, Freed: pv.Freed,
		DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return res, review(ctx, cf, pv)
	}
	if err := requirePinned(cf, pv, pinned); err != nil {
		return nil, err
	}
	if err := gateAsk(ctx, cf, pv, chatRemoveAsk(v, pv)); err != nil {
		return nil, err
	}
	if err := c.removeLoop(ctx, v, chats, res); err != nil {
		return nil, err
	}
	res.Removed = removedChats(pv.Chats)
	if err := h.saveState(ctx, v); err != nil {
		// No es un fallo del borrado, y al volver a mirar el estado se arregla
		// solo (dropStaleBases).
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnStateNotSaved, Text: fmt.Sprintf(
			"se borró del servidor, pero no se pudo anotar en este equipo: %v", err)})
	}
	return res, nil
}

// hasStored dice si un índice tiene el chat de ref.
func hasStored(ref string) func(*domain.HubIndex) bool {
	id, _, err := splitRef(ref)
	return func(idx *domain.HubIndex) bool { return err == nil && len(findStored(idx, id)) > 0 }
}

// removedChats son los chats con su estado de después de borrarlos.
func removedChats(chats []HubStoredChat) []HubStoredChat {
	out := make([]HubStoredChat, 0, len(chats))
	for _, sc := range chats {
		switch {
		case sc.LocalAccount != "":
			sc.Status = SyncLocalOnly
		case sc.Status != SyncUnknown:
			sc.Status = SyncNone
		}
		out = append(out, sc)
	}
	return out
}

// teamOf es el grupo de tg ("" si es el servidor propio).
func teamOf(tg HubTarget) string {
	if tg.Space == domain.PersonalSpace {
		return ""
	}
	return tg.Space
}

// removable rechaza los chats que no se pueden borrar: los que tienen un
// traspaso de este equipo (vivo o Kept, en cualquier servidor) y, en un
// grupo, los que no son de este miembro.
func (c *ServerContent) removable(ctx context.Context, v *view, chats []*domain.HubChat) error {
	recs, err := c.d.Handoff.d.Records.List(ctx)
	if err != nil {
		return fmt.Errorf("leer los traspasos de este equipo: %w", err)
	}
	for _, ch := range chats {
		for _, r := range recs {
			if r.Chat == ch.ID && r.Tool == ch.Tool {
				return handedOff(ch.ID, r)
			}
		}
		if err := c.d.Hub.mine(v, ch); err != nil {
			return err
		}
	}
	return nil
}

func handedOff(chat string, r domain.HandoffRecord) error {
	what := "está traspasada al servidor " + r.Server
	if r.Kept || r.Returned {
		what = "ya se trajo de " + r.Server + ", pero allí se quedó como estaba"
	}
	base := fmt.Sprintf("la conversación %s %s: no se borra hasta cerrar ese traspaso", shortID(chat), what)
	return WithSteps(fmt.Errorf("%w: %s (tráelo de vuelta con «copysse handoff back --id %s»)", ErrChatHandedOff, base, r.ID),
		base, StepHandoffs)
}

// mine rechaza, en un grupo, un chat que no es solo de este miembro. El
// autor del índice es declarado, no firmado: otro miembro puede poner tu
// nombre en lo suyo, así que hace falta además que la última versión la
// subiera este equipo según su propio estado (SyncBase.Mine). Lo declarado
// solo quita permiso (si alguna versión dice ser de otra persona u otro
// equipo, no se borra), nunca lo da; los nombres anteriores de este equipo
// que constan aquí cuentan como suyos.
func (h *Hub) mine(v *view, ch *domain.HubChat) error {
	if !v.team {
		return nil
	}
	title := text.Trunc(text.Sanitize(h.shown(v, ch.Title)), 60)
	for _, r := range ch.Revs {
		if !h.own(v, r.By) {
			return fmt.Errorf("%w: «%s» (%s) tiene versiones de %s (según el grupo); solo se borra lo que subiste desde este equipo",
				ErrNotMine, title, shortID(ch.ID), text.Sanitize(r.By.Label()))
		}
	}
	if !h.own(v, ch.Author) {
		return fmt.Errorf("%w: «%s» (%s) la creó %s (según el grupo); solo se borra lo que subiste desde este equipo",
			ErrNotMine, title, shortID(ch.ID), text.Sanitize(ch.Author.Label()))
	}
	if h.foreign(v, ch) {
		return fmt.Errorf("%w: la última versión de «%s» (%s) dice ser tuya, pero no la subió este equipo; bórrala desde "+
			"el equipo que la subió", ErrNotMine, title, shortID(ch.ID))
	}
	return nil
}

func (h *Hub) removePreview(ctx context.Context, v *view, chats []*domain.HubChat) (*ChatRemovePreview, error) {
	_, drop, err := withoutChats(v.index, chats)
	if err != nil {
		return nil, err
	}
	pv := &ChatRemovePreview{Server: v.srv, Space: v.space, Plain: v.plain, Team: v.team}
	sizes := v.index.ObjectSizes()
	for _, o := range drop {
		pv.Freed += sizes[objectOf(o)]
	}
	for _, ch := range chats {
		pv.Chats = append(pv.Chats, h.storedChat(ctx, v, ch))
	}
	pv.Warnings = removeWarnings(pv.Chats)
	return pv, ctx.Err()
}

// removeWarnings dicen qué se puede perder al borrar chats del servidor.
func removeWarnings(chats []HubStoredChat) []domain.Warning {
	unknown, gone, newer := 0, 0, 0
	for _, sc := range chats {
		switch {
		case sc.Status == SyncUnknown:
			unknown++
		case sc.LocalAccount == "":
			gone++
		case sc.Status == SyncServerNewer || sc.Status == SyncDiverged:
			newer++
		}
	}
	var out []domain.Warning
	if gone > 0 {
		out = append(out, domain.Warning{Code: domain.WarnOnlyCopy, Text: text.Pluralf(gone,
			"%d conversación no está en este equipo", "%d conversaciones no están en este equipo") +
			": si ningún otro equipo la bajó, se pierde para siempre"})
	}
	if newer > 0 {
		out = append(out, domain.Warning{Code: domain.WarnServerNewer, Text: text.Pluralf(newer,
			"%d conversación tiene", "%d conversaciones tienen") + " en el servidor partes que no están en este equipo: " +
			"tráelas antes si las quieres"})
	}
	if unknown > 0 {
		out = append(out, domain.Warning{Code: domain.WarnNotCompared, Text: text.Pluralf(unknown,
			"%d conversación no se pudo", "%d conversaciones no se pudieron") + " comparar con este equipo: no se sabe si " +
			"lo del servidor está aquí"})
	}
	return out
}

func chatRemoveAsk(v *view, pv *ChatRemovePreview) domain.Confirmation {
	n := len(pv.Chats)
	out := fmt.Sprintf("Se %s de %s %s, con todas sus versiones. No se puede deshacer. ", text.Plural(n, "borra", "borran"),
		storedPlace(v), text.Pluralf(n, "%d conversación", "%d conversaciones"))
	if v.team {
		out += "Quien ya la bajó la conserva. "
	}
	return domain.Confirmation{ID: domain.ConfirmServerChatRm, Danger: true,
		Text: out + "Lo de este equipo no se toca. ¿Borrar?"}
}

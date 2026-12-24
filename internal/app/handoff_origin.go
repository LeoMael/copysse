package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// Un traspaso que salió de una conversación guardada en un workspace (server
// run) vuelve también a él: la versión nueva se sube como con un push.

// savedText dice, al traerlo de vuelta, dónde se guarda además.
func savedText(o *domain.HandoffOrigin) string {
	if o == nil {
		return ""
	}
	return " La versión nueva se guarda también en el workspace " + o.Space + "."
}

// saveOrigin guarda en su workspace la conversación que acaba de volver. Si no
// se puede, el trabajo ya está aquí: es un aviso con cómo repetirlo.
func (h *Handoff) saveOrigin(ctx context.Context, rec *domain.HandoffRecord, res *HandoffBackResult, c Confirmer) {
	if rec.Origin == nil {
		return
	}
	next, err := h.d.Hub.pushReturned(ctx, *rec.Origin, Target{Tool: rec.Tool, Account: rec.Account}, c)
	if err != nil {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnOriginNotSaved, Text: fmt.Sprintf("la conversación "+
			"ya está aquí, pero la versión nueva no se pudo guardar en el workspace %s de %s (%v): súbela desde este equipo",
			rec.Origin.Space, rec.Origin.Server, err)})
		return
	}
	rec.Origin, res.Saved = next, next
}

// pushReturned sube la conversación de o tal como volvió. La base pasa a ser la
// versión que se llevó: si otro equipo subió otra mientras tanto, se separan
// como en cualquier push, sin perder nada.
func (h *Hub) pushReturned(ctx context.Context, o domain.HandoffOrigin, tg Target, c Confirmer) (*domain.HandoffOrigin, error) {
	at := HubTarget{Server: o.Server, Workspace: o.Space}
	v, err := h.open(ctx, at)
	if err != nil {
		return nil, err
	}
	base := &domain.SyncBase{Rev: o.Rev, Object: o.Object}
	if now := v.state.Chats[o.Chat]; now != nil {
		base.Mine, base.Parent = now.Mine && now.Rev == o.Rev, now.Parent
	}
	v.state.Chats[o.Chat] = base
	if err := h.saveState(ctx, v); err != nil {
		return nil, err
	}
	_, id, _ := strings.Cut(o.Chat, ":")
	// Subirla ya se aceptó al traerla; lo demás (la primera subida a un
	// workspace sin cifrar) se pregunta.
	res, err := h.Push(ctx, PushRequest{Hub: at, Local: tg, IDs: []string{id}}, scope(c, domain.ConfirmHubPush))
	if err != nil {
		return nil, err
	}
	if v, err = h.open(ctx, at); err != nil {
		return nil, err
	}
	next := o
	if head := v.index.Chats[o.Chat].Head(); head != nil && len(res.Forked) == 0 {
		next.Rev, next.Object = head.N, head.Object
	}
	return &next, nil
}

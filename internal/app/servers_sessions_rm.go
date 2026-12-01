package app

import (
	"cmp"
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ServerSessionRmRequest es `server session rm`.
type ServerSessionRmRequest struct {
	Server string
	ID     string // id, principio de su id, «herramienta:id» o «herramienta:cuenta:id»
	DryRun bool
}

// ServerSessionRmPreview es la conversación que va a la papelera del servidor.
type ServerSessionRmPreview struct {
	Server domain.Server
	Chat   RemoteChat
	DryRun bool
}

func (*ServerSessionRmPreview) isPreview() {}

// ServerSessionRmResult es el resultado de Remove.
type ServerSessionRmResult struct {
	Server  string
	DryRun  bool
	Preview *ServerSessionRmPreview
}

// Remove manda una conversación del servidor a la papelera de allí (la mueve
// el copysse del servidor). No si está abierta o traspasada: lo mira este
// equipo y lo vuelve a mirar el de allí.
func (x *ServerSessions) Remove(ctx context.Context, req ServerSessionRmRequest, c Confirmer) (*ServerSessionRmResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	p, err := x.place(ctx, req.Server)
	if err != nil {
		return nil, err
	}
	if p.bin == "" {
		return nil, noRemoteCopysse(p.srv)
	}
	res, err := x.list(ctx, p, true)
	if err == nil {
		err = firstErr(res.SessionsErr, res.HandoffsErr)
	}
	if err != nil {
		return nil, err
	}
	chat, err := findChat(res.Sessions, req.ID)
	if err != nil {
		return nil, err
	}
	if err := x.removable(ctx, res, chat); err != nil {
		return nil, err
	}
	pv := &ServerSessionRmPreview{Server: p.srv, Chat: *chat, DryRun: req.DryRun}
	out := &ServerSessionRmResult{Server: p.srv.Name, DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return out, review(ctx, c, pv)
	}
	ask := domain.Confirmation{ID: domain.ConfirmServerSessionRm, Text: fmt.Sprintf("¿Mandar «%s» a la papelera de %s? Se puede "+
		"recuperar allí durante 30 días.", text.Trunc(text.Sanitize(chat.Title), 60), p.srv.Name)}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	return out, x.d.Remote.RemoveSession(ctx, p.srv, p.bin, chat.RemoteSession)
}

// removable rechaza la abierta y la que es de un traspaso, también de uno de
// este equipo que el servidor no diga. Si de algún traspaso no se sabe qué
// conversación es, ninguna.
func (x *ServerSessions) removable(ctx context.Context, res *ServerSessionsResult, chat *RemoteChat) error {
	srv := res.Server
	if chat.Open != nil || chat.State == domain.ChatOpen {
		return fmt.Errorf("%w en %s: ciérrala antes de borrarla", ErrChatOpen, srv.Name)
	}
	for _, h := range res.Handoffs {
		if h.Unreadable && h.Chat == "" {
			return fmt.Errorf("%w (%s) y puede ser el de esta conversación: no se borra nada en %s hasta arreglarlo; %s", ErrHandoffUnreadable,
				cmp.Or(text.Sanitize(h.LiveErr), h.ID), srv.Name, UnreadableFix)
		}
	}
	id := chat.Handoff
	recs, err := x.records(ctx, srv)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if r.Chat == chat.ID && r.Tool == chat.Tool {
			id = r.ID
		}
	}
	if id != "" || chat.State == domain.ChatHandedOff {
		return fmt.Errorf("%w: es del traspaso %s y no se borra hasta cerrarlo", ErrChatHandedOff, id)
	}
	return nil
}

func firstErr(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Attach es la orden para entrar en una sesión del servidor: solo si está en
// el tmux de copysse.
func (x *ServerSessions) Attach(ctx context.Context, server, id string) (*RemoteHandoff, error) {
	p, err := x.place(ctx, server)
	if err != nil {
		return nil, err
	}
	if domain.ValidHandoffID(id) != nil {
		return nil, usageHint(text.Sanitize(id)+" no está en el tmux de copysse: solo se entra en un traspaso", seeSessions)
	}
	if p.bin == "" {
		return nil, noRemoteCopysse(p.srv)
	}
	recs, err := x.records(ctx, p.srv)
	if err != nil {
		return nil, err
	}
	hs, _, err := x.handoffs(ctx, p, recs)
	h := findHandoff(hs, id)
	switch {
	case h == nil && err != nil:
		return nil, err
	case h == nil:
		return nil, noRemoteSession(id)
	case len(h.Attach) == 0:
		return nil, fmt.Errorf("%w: el traspaso %s ya no tiene su sesión de tmux en %s", ErrHubMissing, id, p.srv.Name)
	}
	return h, nil
}

const seeSessions = " (míralas con «copysse server sessions»)"

func findHandoff(hs []RemoteHandoff, id string) *RemoteHandoff {
	for i := range hs {
		if hs[i].ID == id {
			return &hs[i]
		}
	}
	return nil
}

func noRemoteSession(id string) error {
	return usageHint("no hay ninguna sesión "+text.Sanitize(id)+" en el servidor", seeSessions)
}

func noRemoteCopysse(s domain.Server) error {
	base := "copysse no está en " + s.Name
	return WithSteps(fmt.Errorf("%w: %s (instálalo con «copysse server check --install-copysse»)", ErrEnvIncomplete, base),
		fmt.Sprintf("%v: %s", ErrEnvIncomplete, base), StepServers)
}

// findChat es la única conversación de ref: id, principio de id,
// «herramienta:id» o «herramienta:cuenta:id» (RemoteSession.Ref: la misma
// conversación puede estar en dos cuentas).
func findChat(list []RemoteChat, ref string) (*RemoteChat, error) {
	tool, account, id := splitChatRef(ref)
	var found []*RemoteChat
	var refs []string
	for i, c := range list {
		if (tool == "" || string(c.Tool) == tool) && (account == "" || c.Account == account) &&
			(c.ID == id || len(id) >= minRef && strings.HasPrefix(c.ID, id)) {
			found = append(found, &list[i])
			refs = append(refs, text.Sanitize(c.Ref()))
		}
	}
	switch len(found) {
	case 0:
		return nil, noRemoteSession(ref)
	case 1:
		return found[0], nil
	}
	return nil, usageHint(text.Sanitize(ref)+" puede ser "+text.Pluralf(len(found), "%d conversación", "%d conversaciones")+
		" del servidor: "+strings.Join(refs[:min(len(refs), 5)], ", "), " (usa una de esas referencias: HERRAMIENTA:CUENTA:ID)")
}

// splitChatRef separa «[herramienta:[cuenta:]]id».
func splitChatRef(ref string) (tool, account, id string) {
	tool, rest, ok := strings.Cut(ref, ":")
	if !ok {
		return "", "", ref
	}
	if account, id, ok = strings.Cut(rest, ":"); ok {
		return tool, account, id
	}
	return tool, "", rest
}

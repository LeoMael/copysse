package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// TeamEntry es una fila de `team ls`.
type TeamEntry struct {
	Team    string
	Server  string
	Joined  bool     // este equipo tiene la llave del grupo
	Members []string // nombres declarados en el índice, sin repetir
	Chats   int
	Consent bool // consentimiento guardado aquí (push --team lo exige)
	// Error: no se pudo leer este grupo (servidor caído, índice ilegible…);
	// los demás se listan igual (B4 de la fase 2). Va saneado.
	Error string
}

// List son los grupos de los servidores de grupo registrados (o del
// nombrado). De los que este equipo tiene la llave lee el índice (miembros
// y conversaciones); de los demás, solo dice que falta unirse. Un grupo que
// no se puede leer no hace fallar la lista: sale con su Error.
func (t *Team) List(ctx context.Context, server string) ([]TeamEntry, error) {
	h := t.d.Hub
	list, err := h.d.Servers.ListServers(ctx)
	if err != nil {
		return nil, err
	}
	var out []TeamEntry
	for _, srv := range list {
		if srv.Team == "" || (server != "" && srv.Name != server) {
			continue
		}
		e, err := t.entry(ctx, srv)
		if err != nil {
			e = TeamEntry{Team: srv.Team, Server: srv.Name, Joined: e.Joined, Error: text.Sanitize(err.Error())}
		}
		out = append(out, e)
	}
	return out, nil
}

func (t *Team) entry(ctx context.Context, srv domain.Server) (TeamEntry, error) {
	h := t.d.Hub
	e := TeamEntry{Team: srv.Team, Server: srv.Name}
	if _, err := h.d.Keys.LoadKey(ctx, srv.Name, srv.Team); errors.Is(err, ErrNotConnected) {
		return e, nil
	} else if err != nil {
		return e, err
	}
	v, err := h.open(ctx, HubTarget{Server: srv.Name, Space: srv.Team})
	if err != nil {
		return e, err
	}
	e.Joined, e.Chats, e.Consent = true, len(v.index.Chats), v.state.Team != nil && !v.state.Team.ConsentAt.IsZero()
	for _, m := range v.index.Members {
		if !slices.Contains(e.Members, m.Name) {
			e.Members = append(e.Members, m.Name)
		}
	}
	return e, h.saveState(ctx, v)
}

// addMember anota al miembro en el índice del espacio si no estaba: una
// confirmación sin objetos, con los mismos reintentos que push si otro
// equipo escribió a la vez.
func (h *Hub) addMember(ctx context.Context, v *view, me domain.Member) error {
	for try := 1; ; try++ {
		if h.hasMember(v, v.index) {
			return h.saveState(ctx, v)
		}
		next, err := cloneIndex(v.index)
		if err != nil {
			return err
		}
		m := me
		m.JoinedAt = h.now()
		next.Members = append(next.Members, m)
		_, err = h.commit(ctx, v, next, HubCommit{})
		switch {
		case err == nil:
			return h.saveState(ctx, v)
		case !errors.Is(err, ErrHubStale):
			return err
		case try == maxCommitTries:
			return fmt.Errorf("%w: el servidor cambió %d veces mientras te unías", ErrHubLocked, try)
		}
		if err := h.reload(ctx, v); err != nil {
			return err
		}
	}
}

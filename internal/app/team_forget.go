package app

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
)

// MemberForgetter quita de la lista de miembros del índice de un grupo a
// quienes llevan una etiqueta de llave (lo implementa Hub; lo usa
// `server setup --team --remove-member`).
type MemberForgetter interface {
	// ForgetMember busca el servidor del grupo registrado en este equipo
	// (el de destino target o, si no, el único de ese grupo) y, si este
	// equipo tiene la llave del grupo, confirma un índice sin los miembros
	// cuyo nombre da la etiqueta label.
	ForgetMember(ctx context.Context, team, target, label string) (*MemberForget, error)
}

// MemberForget es lo que hizo ForgetMember.
type MemberForget struct {
	Server    string   // servidor del grupo registrado aquí ("" = ninguno)
	Joined    bool     // este equipo tiene la llave del grupo
	Forgotten []string // nombres quitados de la lista de miembros
}

var _ MemberForgetter = (*Hub)(nil)

// ForgetMember: ver MemberForgetter. Sin la llave del grupo no se conecta.
func (h *Hub) ForgetMember(ctx context.Context, team, target, label string) (*MemberForget, error) {
	srv, ok, err := h.teamServerFor(ctx, team, target)
	if err != nil || !ok {
		return &MemberForget{}, err
	}
	out := &MemberForget{Server: srv.Name}
	if _, err := h.d.Keys.LoadKey(ctx, srv.Name, team); errors.Is(err, ErrNotConnected) {
		return out, nil
	} else if err != nil {
		return out, err
	}
	out.Joined = true
	v, err := h.open(ctx, HubTarget{Server: srv.Name, Space: team})
	if err != nil {
		return out, err
	}
	out.Forgotten, err = h.dropMembers(ctx, v, label)
	return out, err
}

// teamServerFor es el servidor del grupo registrado aquí: el de destino
// target o, si no hay ninguno, el único de ese grupo.
func (h *Hub) teamServerFor(ctx context.Context, team, target string) (domain.Server, bool, error) {
	list, err := h.d.Servers.ListServers(ctx)
	if err != nil {
		return domain.Server{}, false, err
	}
	var same []domain.Server
	for _, s := range list {
		if s.Team != team {
			continue
		}
		if s.Target == target {
			return s, true, nil
		}
		same = append(same, s)
	}
	if len(same) == 1 {
		return same[0], true, nil
	}
	return domain.Server{}, false, nil
}

// dropMembers confirma el índice sin los miembros de esa etiqueta, con los
// mismos reintentos que addMember si otro equipo escribió a la vez.
func (h *Hub) dropMembers(ctx context.Context, v *view, label string) ([]string, error) {
	for try := 1; ; try++ {
		next, gone, err := withoutLabel(v.index, label)
		if err != nil {
			return nil, err
		}
		if len(gone) == 0 {
			return nil, h.saveState(ctx, v)
		}
		_, err = h.commit(ctx, v, next, HubCommit{})
		switch {
		case err == nil:
			return gone, h.saveState(ctx, v)
		case !errors.Is(err, ErrHubStale):
			return nil, err
		case try == maxCommitTries:
			return nil, fmt.Errorf("%w: el servidor cambió %d veces mientras se quitaba al miembro", ErrHubLocked, try)
		}
		if err := h.reload(ctx, v); err != nil {
			return nil, err
		}
	}
}

// withoutLabel es una copia del índice sin los miembros cuyo nombre da la
// etiqueta label (keyLabelFor), y los nombres quitados, sin repetir.
func withoutLabel(idx *domain.HubIndex, label string) (*domain.HubIndex, []string, error) {
	next, err := cloneIndex(idx)
	if err != nil {
		return nil, nil, err
	}
	var gone []string
	next.Members = slices.DeleteFunc(next.Members, func(m domain.Member) bool {
		if keyLabelFor(m.Name) != label {
			return false
		}
		if !slices.Contains(gone, m.Name) {
			gone = append(gone, m.Name)
		}
		return true
	})
	return next, gone, nil
}

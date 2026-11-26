package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// TeamRepairResult es el resultado de Repair.
type TeamRepairResult struct {
	Team   string
	Server domain.Server
	Rev    int // revisión del índice nuevo
	Member domain.Member
}

// Repair confirma un índice vacío encima de un HEAD cuyo índice no se puede
// leer (auditoría B4 de la fase 2): un miembro con la llave del grupo puede
// confirmar un índice basura con su sha correcto, y entonces nadie puede
// abrir el grupo ni volver a subir. Es una confirmación de peligro
// (team_repair): el grupo pierde la lista de conversaciones y cada miembro
// vuelve a subir las suyas (las de cada equipo no se tocan). Nunca baja la
// revisión más alta vista aquí: si el servidor volvió atrás, no se repara.
func (t *Team) Repair(ctx context.Context, req TeamRequest, c Confirmer) (*TeamRepairResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	srv, me, err := t.target(ctx, req)
	if err != nil {
		return nil, err
	}
	v, why, err := t.broken(ctx, srv, req.Team)
	if err != nil {
		return nil, err
	}
	pv := &TeamPreview{Action: TeamActionRepair, Server: srv, Team: req.Team, Member: me}
	ask := domain.Confirmation{ID: domain.ConfirmTeamRepair, Danger: true, Text: fmt.Sprintf("El índice del grupo %s "+
		"no se puede leer (%s). Repararlo confirma uno vacío encima: el grupo pierde la lista de conversaciones y cada "+
		"miembro tendrá que volver a subir las suyas (las que tiene en su equipo no se tocan). ¿Repararlo?", req.Team, why)}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	next := newIndex(req.Team)
	m := me
	m.JoinedAt = t.d.Hub.now()
	next.Members = []domain.Member{m}
	rev, err := t.d.Hub.commit(ctx, v, next, HubCommit{})
	if err != nil {
		return nil, err
	}
	if v.state.Team != nil {
		me = v.state.Team.Member
	}
	return &TeamRepairResult{Team: req.Team, Server: srv, Rev: rev, Member: me}, t.d.Hub.saveState(ctx, v)
}

// broken lee el espacio sin descifrar el índice y comprueba que de verdad
// está roto: HEAD es legible, pero su índice no.
func (t *Team) broken(ctx context.Context, srv domain.Server, team string) (*view, string, error) {
	h := t.d.Hub
	v := &view{srv: srv, space: team, team: true}
	var err error
	if v.identity, err = h.d.Keys.LoadKey(ctx, srv.Name, team); err != nil {
		return nil, "", err
	}
	if v.recipient, err = h.d.Cipher.Recipient(v.identity); err != nil {
		return nil, "", err
	}
	if v.state, err = h.d.State.Load(ctx, srv.Name, team); err != nil {
		return nil, "", err
	}
	head, enc, err := h.d.Reader.Head(ctx, srv, team)
	if err != nil {
		return nil, "", fmt.Errorf("leer HEAD del grupo (eso no se repara desde aquí: hay que mirarlo en el servidor): %w", err)
	}
	if head.Rev < v.state.MaxRev {
		return nil, "", integrityError("el servidor devolvió el índice %d y este equipo ya vio el %d: no se repara "+
			"encima de un almacén que volvió atrás", head.Rev, v.state.MaxRev)
	}
	if head.Rev == 0 {
		return nil, "", usageError("el grupo %s aún no tiene índice: no hay nada que reparar", team)
	}
	idx, derr := decodeIndex(h.d.Cipher, v.identity, enc)
	if derr == nil && idx.Rev == head.Rev && idx.Space == team {
		return nil, "", usageError("el índice del grupo %s se lee bien: no hay nada que reparar", team)
	}
	why := "no es de este grupo o de esta revisión"
	if derr != nil {
		why = derr.Error()
	}
	v.head, v.index = head, newIndex(team)
	return v, why, nil
}

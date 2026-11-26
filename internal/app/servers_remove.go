package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// ServerPreview es lo que se va a hacer con un servidor (quitarlo o
// arreglar sus permisos), para mostrarlo antes de confirmar.
type ServerPreview struct {
	Server domain.Server
	Purge  bool          // se borrará el almacén entero del servidor
	Checks []DoctorCheck // comprobación (server check)
}

func (*ServerPreview) isPreview() {}

// ServerRemoveResult es `server rm`.
type ServerRemoveResult struct {
	Name      string
	Purged    bool
	KeysFound int // llaves de espacios borradas de este equipo
}

// Remove olvida el servidor en este equipo (llaves, estado y registro). Con
// purge borra antes el almacén del servidor, tras una confirmación de
// peligro: afecta a todos los equipos conectados.
func (s *Servers) Remove(ctx context.Context, name string, purge bool, c Confirmer) (*ServerRemoveResult, error) {
	srv, err := s.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	if purge && srv.Team != "" {
		return nil, usageError("el almacén del grupo %s no se borra desde un miembro (su puerta no lo permite): "+
			"lo hace el administrador del servidor, borrando el usuario %s", srv.Team, domain.TeamUser(srv.Team))
	}
	pv := &ServerPreview{Server: srv, Purge: purge}
	asks := []domain.Confirmation{{ID: domain.ConfirmApply, Text: fmt.Sprintf("¿Quitar el servidor %s de este equipo?", srv.Name)}}
	if purge {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmPurge, Danger: true, Text: fmt.Sprintf(
			"Se borrará %s en %s con todas las conversaciones y entregas, también para tus otros equipos. ¿Seguro?",
			srv.Hub(), srv.Target)})
	}
	if err := gateAsk(ctx, c, pv, asks...); err != nil {
		return nil, err
	}
	if purge {
		if err := s.d.Admin.Purge(ctx, srv); err != nil {
			return nil, fmt.Errorf("borrar el almacén del servidor: %w", err)
		}
	}
	ctx = context.WithoutCancel(ctx)
	n, err := s.d.Keys.RemoveServer(ctx, srv.Name)
	if err != nil {
		return nil, fmt.Errorf("borrar las llaves de %s: %w", srv.Name, err)
	}
	if err := s.d.Repo.RemoveServer(ctx, srv.Name); err != nil {
		return nil, err
	}
	return &ServerRemoveResult{Name: srv.Name, Purged: purge, KeysFound: n}, nil
}

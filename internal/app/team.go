package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// TeamDeps son las dependencias de Team: Hub (el que lee y escribe los
// espacios) y Admin (crea y abre el espacio del grupo).
type TeamDeps struct {
	Hub   *Hub
	Admin HubAdmin
}

// Team crea un grupo, se une a uno y los lista (docs/SERVIDOR.md §4 y §7).
// Un grupo es un espacio "team" en el usuario del grupo en el servidor
// (copysse-<grupo>); quien tiene su frase lee todo el grupo. Se construye
// con NewTeam.
type Team struct{ d TeamDeps }

// NewTeam valida las dependencias.
func NewTeam(d TeamDeps) (*Team, error) {
	if err := requireDeps("Team", has("Hub", d.Hub != nil), has("Admin", d.Admin != nil)); err != nil {
		return nil, err
	}
	return &Team{d: d}, nil
}

// TeamRequest es `team init` y `team join`.
type TeamRequest struct {
	Team   string
	Server string // "" = el único servidor del grupo
	Name   string // nombre declarado en el grupo ("" = el usuario de este equipo)
}

// Acciones de TeamPreview.
const (
	TeamActionInit   = "team_init"
	TeamActionJoin   = "team_join"
	TeamActionRepair = "team_repair"
)

// TeamPreview es lo que se va a hacer, con el consentimiento que se pide.
type TeamPreview struct {
	Action string
	Server domain.Server
	Team   string
	Member domain.Member
}

func (*TeamPreview) isPreview() {}

// TeamResult es el resultado de Init y de Join.
type TeamResult struct {
	Team    string
	Server  domain.Server
	Member  domain.Member
	Created bool // Init: el espacio se creó ahora
	Members int  // miembros declarados en el índice
	Chats   int
}

// Init crea el grupo en el servidor del grupo (frase nueva), guarda su llave
// y el consentimiento en este equipo y anota al miembro en el índice.
func (t *Team) Init(ctx context.Context, req TeamRequest, c Confirmer) (*TeamResult, error) {
	return t.connect(ctx, req, TeamActionInit, c)
}

// Join se une a un grupo que ya existe con su frase (si este equipo ya tiene
// la llave, no la pide), guarda el consentimiento y anota al miembro.
func (t *Team) Join(ctx context.Context, req TeamRequest, c Confirmer) (*TeamResult, error) {
	return t.connect(ctx, req, TeamActionJoin, c)
}

func (t *Team) connect(ctx context.Context, req TeamRequest, action string, c Confirmer) (*TeamResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	srv, me, err := t.target(ctx, req)
	if err != nil {
		return nil, err
	}
	pv := &TeamPreview{Action: action, Server: srv, Team: req.Team, Member: me}
	if err := gateAsk(ctx, c, pv, teamShareAsk(req.Team)); err != nil {
		return nil, err
	}
	created, err := t.ensureKey(ctx, srv, req.Team, action)
	if err != nil {
		return nil, err
	}
	return t.enroll(ctx, srv, req.Team, me, created)
}

// teamShareAsk es la confirmación de peligro del consentimiento (§4.3).
func teamShareAsk(team string) domain.Confirmation {
	return domain.Confirmation{ID: domain.ConfirmTeamShare, Danger: true, Text: fmt.Sprintf(
		"%s del grupo %s. Lo que subas al grupo no se puede retirar de quien ya lo bajó. ¿Seguir?",
		domain.TeamShareText, team)}
}

// target valida el grupo y el nombre y elige el servidor del grupo.
func (t *Team) target(ctx context.Context, req TeamRequest) (domain.Server, domain.Member, error) {
	if err := domain.ValidTeamName(req.Team); err != nil {
		return domain.Server{}, domain.Member{}, usageError("%v", err)
	}
	me := t.d.Hub.d.Me()
	if req.Name != "" {
		if err := domain.ValidMemberName(req.Name); err != nil {
			return domain.Server{}, domain.Member{}, usageError("%v", err)
		}
		me.Name = req.Name
	}
	srv, err := resolveFor(ctx, t.d.Hub.d.Servers, req.Server, req.Team)
	return srv, me, err
}

// ensureKey deja en este equipo la llave del grupo: Init la crea (el grupo
// no puede existir); Join la abre con la frase, salvo que ya esté aquí.
func (t *Team) ensureKey(ctx context.Context, srv domain.Server, team, action string) (bool, error) {
	keys := t.d.Hub.d.Keys
	if _, err := keys.LoadKey(ctx, srv.Name, team); err == nil && action == TeamActionJoin {
		return false, nil
	} else if err != nil && !errors.Is(err, ErrNotConnected) {
		return false, err
	}
	o := t.opener()
	exists, err := o.exists(ctx, srv, team)
	if err != nil {
		return false, err
	}
	id, err := t.openOrCreate(ctx, o, srv, team, action, exists)
	if err != nil {
		return false, err
	}
	if err := keys.SaveKey(ctx, srv.Name, team, id); err != nil {
		return false, fmt.Errorf("guardar la llave del grupo: %w", err)
	}
	return !exists, nil
}

func (t *Team) openOrCreate(ctx context.Context, o spaceOpener, srv domain.Server, team, action string, exists bool) (string, error) {
	switch {
	case action == TeamActionInit && exists:
		return "", fmt.Errorf("%w: el grupo %s ya está en %s; únete con «copysse team join %s»", ErrHubExists, team, srv.Name, team)
	case action == TeamActionJoin && !exists:
		return "", fmt.Errorf("%w: el grupo %s todavía no existe en %s; créalo con «copysse team init %s»",
			ErrHubMissing, team, srv.Name, team)
	case exists:
		return o.open(ctx, srv, team)
	}
	return o.create(ctx, srv, team, domain.SpaceTeam)
}

func (t *Team) opener() spaceOpener {
	d := t.d.Hub.d
	return spaceOpener{admin: t.d.Admin, cipher: d.Cipher, pass: d.Pass, phrases: d.Phrases, clock: d.Clock}
}

// enroll guarda el consentimiento y anota al miembro en el índice.
func (t *Team) enroll(ctx context.Context, srv domain.Server, team string, me domain.Member, created bool) (*TeamResult, error) {
	h := t.d.Hub
	v, err := h.open(ctx, HubTarget{Server: srv.Name, Space: team})
	if err != nil {
		return nil, err
	}
	v.state.Team = &domain.TeamConsent{Member: me, ConsentAt: h.now()}
	if err := h.saveState(ctx, v); err != nil {
		return nil, err
	}
	if err := h.addMember(ctx, v, me); err != nil {
		return nil, err
	}
	return &TeamResult{Team: team, Server: srv, Member: me, Created: created, Members: len(v.index.Members),
		Chats: len(v.index.Chats)}, nil
}

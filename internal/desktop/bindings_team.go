package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Grupos (DESKTOP_BRIDGE.md, "Ampliación: servidor propio, fase 2"): listar,
// crear y unirse (team ls|init|join), y la vista previa de lo que se sube a
// un grupo. El consentimiento de una vez por grupo (team_share) es una
// confirmación de peligro de la operación, como en la CLI con --accept.

// TeamList son los grupos de los servidores de grupo registrados aquí. De
// los que este equipo tiene la llave lee el índice (miembros y
// conversaciones): una conexión por grupo.
func (a *API) TeamList() ([]TeamEntry, error) {
	list, err := a.d.Server.Team.List(a.base, "")
	if err != nil {
		return nil, userError(err)
	}
	servers, err := a.d.Server.Servers.List(a.base)
	if err != nil {
		return nil, userError(err)
	}
	targets := make(map[string]string, len(servers))
	for _, s := range servers {
		targets[s.Server.Name] = s.Server.Target
	}
	out := make([]TeamEntry, 0, len(list))
	for _, e := range list {
		out = append(out, teamEntryOf(e, targets))
	}
	return out, nil
}

// HubPushPreview es lo que subiría StartPush con la misma petición, sin
// subir nada ni preguntar nada (push --dry-run). En un grupo, cada
// conversación con su fecha, su primer mensaje y sus posibles secretos
// (solo el tipo y el recuento), y los avisos de lo que verá el grupo.
func (a *API) HubPushPreview(req PushReq) (PushPreview, error) {
	r := pushRequest(req)
	r.DryRun = true
	res, err := a.d.Server.Hub.Push(a.base, r, noQuestions{})
	if err != nil {
		return PushPreview{}, userError(teamHubError(err, req.Team))
	}
	return pushPreviewOf(res.Preview), nil
}

// noQuestions es el Confirmer de una vista previa: una subida simulada no
// pregunta nada y, si algo preguntara, la respuesta sería «no».
type noQuestions struct{}

func (noQuestions) Confirm(context.Context, domain.Confirmation) (bool, error) { return false, nil }

// StartTeamInit crea un grupo con una frase nueva y te une a él (team init),
// con la confirmación de peligro team_share. Con req.Admin prepara antes,
// en la misma operación, el usuario del grupo en el servidor (server setup
// --team): así la frase del grupo cruza el puente una sola vez.
func (a *API) StartTeamInit(req TeamInitReq, groupPassphrase string) (string, error) {
	tr, err := teamRequest(req.Team, req.Name)
	if err != nil {
		return "", err
	}
	if err := checkNewPhrase(groupPassphrase); err != nil {
		return "", err
	}
	var setup *app.ServerSetupRequest
	if strings.TrimSpace(req.Admin) == "" {
		tr.Server = strings.TrimSpace(req.Server)
	} else {
		r, err := setupRequest(ServerSetupReq{Admin: req.Admin, Name: req.Server, Team: tr.Team})
		if err != nil {
			return "", err
		}
		setup = &r
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		return a.runTeamInit(ctx, c, setup, tr, groupPassphrase)
	}), nil
}

func (a *API) runTeamInit(ctx context.Context, c app.Confirmer, setup *app.ServerSetupRequest, tr app.TeamRequest,
	phrase string) (outcome, error) {
	p := &opPhrases{space: phrase}
	var out outcome
	if setup != nil {
		srv, _, err := a.hubWith(c, p)
		if err != nil {
			return outcome{}, err
		}
		res, err := srv.Setup(ctx, *setup, c)
		if err != nil {
			return outcome{lines: hubFailure(err)}, err
		}
		out.lines, tr.Server = present.ServerSetupResultWith(res, desktopOpts), res.Server.Name
	}
	team, err := a.teamWith(c, p)
	if err != nil {
		return out, err
	}
	res, err := team.Init(ctx, tr, c)
	if err != nil {
		return out, teamError(err, tr.Team)
	}
	out.lines = append(present.TeamResultWith(res, desktopOpts), out.lines...)
	return out, nil
}

// StartTeamJoin te une a un grupo que ya existe con su frase (team join),
// con la confirmación de peligro team_share. Si este equipo ya tiene la
// llave del grupo no hace falta la frase: así se da el consentimiento que
// falta. Con req.Host registra antes el usuario del grupo, copysse-<grupo>
// en ese equipo (server add --team), con el nombre req.Server.
func (a *API) StartTeamJoin(req TeamJoinReq, groupPassphrase string) (string, error) {
	tr, err := teamRequest(req.Team, req.Name)
	if err != nil {
		return "", err
	}
	if err := checkPhraseLine(groupPassphrase); err != nil {
		return "", err
	}
	tr.Server = strings.TrimSpace(req.Server)
	add, err := teamServer(tr, req.Host)
	if err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		p := &opPhrases{space: groupPassphrase}
		if add != nil {
			srv, _, err := a.hubWith(c, p)
			if err != nil {
				return outcome{}, err
			}
			if _, err := srv.Add(ctx, app.ServerAddRequest{Server: *add}, c); err != nil {
				return outcome{lines: hubFailure(err)}, err
			}
		}
		team, err := a.teamWith(c, p)
		if err != nil {
			return outcome{}, err
		}
		res, err := team.Join(ctx, tr, c)
		if err != nil {
			return outcome{}, teamError(err, tr.Team)
		}
		return outcome{lines: present.TeamResultWith(res, desktopOpts)}, nil
	}), nil
}

// teamServer es el servidor del grupo que se registra al unirse (nil si
// host está vacío: ya está registrado). copysse entra siempre como el
// usuario del grupo, así que host no lleva usuario.
func teamServer(tr app.TeamRequest, host string) (*domain.Server, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return nil, nil
	}
	if strings.Contains(host, "@") {
		return nil, fmt.Errorf("escribe solo el equipo del servidor, sin usuario: copysse entra como %s",
			domain.TeamUser(tr.Team))
	}
	srv := domain.Server{Name: tr.Server, Target: domain.TeamUser(tr.Team) + "@" + host, Team: tr.Team}
	if err := srv.Validate(); err != nil {
		return nil, userError(err)
	}
	return &srv, nil
}

// teamRequest valida el grupo y tu nombre en él antes de lanzar nada.
func teamRequest(team, name string) (app.TeamRequest, error) {
	r := app.TeamRequest{Team: strings.TrimSpace(team), Name: strings.TrimSpace(name)}
	if r.Team == "" {
		return r, errors.New("escribe el nombre del grupo")
	}
	if err := domain.ValidTeamName(r.Team); err != nil {
		return r, userError(err)
	}
	if r.Name != "" {
		if err := domain.ValidMemberName(r.Name); err != nil {
			return r, userError(err)
		}
	}
	return r, nil
}

// teamWith es Team con las frases de una sola operación; la de sudo, si
// hiciera falta, se pide con op:input (como hubWith).
func (a *API) teamWith(c app.Confirmer, p *opPhrases) (TeamService, error) {
	if ui, ok := c.(app.TokenFlowUI); ok {
		p.input = ui.Input
	}
	t, err := a.d.Server.TeamWith(p)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", app.ErrMisconfig, err)
	}
	return t, nil
}

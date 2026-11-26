package app

import (
	"context"

	"copysse/internal/domain"
)

// resolveServer elige un servidor cualquiera (personal o de grupo): el
// nombrado o, sin nombre, el único o el de por defecto.
func resolveServer(ctx context.Context, repo ServerRepo, name string) (domain.Server, error) {
	list, err := repo.ListServers(ctx)
	if err != nil {
		return domain.Server{}, err
	}
	return pickServer(list, name, noServers)
}

// resolveFor elige el servidor de un espacio: para el personal, entre los
// que no son de un grupo; para un grupo, entre los de ese grupo (su usuario
// copysse-<grupo>). Un grupo nunca va al usuario personal: los demás
// miembros podrían entrar en él (docs/SERVIDOR.md §14).
func resolveFor(ctx context.Context, repo ServerRepo, name, space string) (domain.Server, error) {
	list, err := repo.ListServers(ctx)
	if err != nil {
		return domain.Server{}, err
	}
	team := ""
	if space != "" && space != domain.PersonalSpace {
		team = space
	}
	var cands []domain.Server
	for _, s := range list {
		if s.Team == team {
			cands = append(cands, s)
		} else if s.Name == name {
			return domain.Server{}, wrongKind(s, team)
		}
	}
	none := noServers
	if team != "" {
		none = func() error { return noTeamServer(team) }
	}
	return pickServer(cands, name, none)
}

// pickServer: el nombrado o, sin nombre, el único o el de por defecto.
func pickServer(list []domain.Server, name string, none func() error) (domain.Server, error) {
	for _, srv := range list {
		if srv.Name == name || (name == "" && (srv.Default || len(list) == 1)) {
			return srv, nil
		}
	}
	switch {
	case len(list) == 0:
		return domain.Server{}, none()
	case name == "":
		return domain.Server{}, usageError("hay varios servidores: elige uno con --server")
	}
	return domain.Server{}, usageError("no hay ningún servidor %q (míralos con «copysse server ls»)", name)
}

func noServers() error {
	return usageError("no hay servidores: conecta uno con «copysse server add NOMBRE usuario@host»")
}

func noTeamServer(team string) error {
	return usageError("no hay ningún servidor para el grupo %s: el administrador lo prepara con «copysse server setup "+
		"ADMIN@HOST --team %s» y, en los demás equipos, se registra con «copysse server add NOMBRE %s@HOST --team %s»",
		team, team, domain.TeamUser(team), team)
}

// wrongKind explica que el servidor nombrado es de otro espacio.
func wrongKind(s domain.Server, team string) error {
	switch {
	case team == "":
		return usageError("%s es el servidor del grupo %s: úsalo con --team %s", s.Name, s.Team, s.Team)
	case s.Team == "":
		return usageError("%s es tu servidor personal: el grupo %s tiene su propio usuario en el servidor (%s)",
			s.Name, team, domain.TeamUser(team))
	}
	return usageError("%s es el servidor del grupo %s, no del grupo %s", s.Name, s.Team, team)
}

package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// resolveServer elige un servidor cualquiera (personal o de grupo): el
// nombrado o, sin nombre, el que elige pickServer.
func resolveServer(ctx context.Context, repo ServerRepo, name string) (domain.Server, error) {
	list, err := repo.ListServers(ctx)
	if err != nil {
		return domain.Server{}, err
	}
	return pickServer(list, name, lastUsed(ctx, repo), noServers, StepServers)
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
	if team != "" {
		return pickServer(cands, name, "", func() error { return noTeamServer(team) }, StepTeams)
	}
	return pickServer(cands, name, lastUsed(ctx, repo), noServers, StepServers)
}

// lastUsed es el último servidor usado, si repo lo recuerda.
func lastUsed(ctx context.Context, repo ServerRepo) string {
	m, ok := repo.(ServerMemory)
	if !ok {
		return ""
	}
	name, err := m.LastUsed(ctx)
	if err != nil {
		return ""
	}
	return name
}

// pickServer: el nombrado o, sin nombre, el fijado (Default), el último usado
// o el único. none es el error sin ninguno y where, dónde se miran en la app.
func pickServer(list []domain.Server, name, last string, none func() error, where NextStep) (domain.Server, error) {
	if len(list) == 0 {
		return domain.Server{}, none()
	}
	find := func(ok func(domain.Server) bool) (domain.Server, bool) {
		for _, srv := range list {
			if ok(srv) {
				return srv, true
			}
		}
		return domain.Server{}, false
	}
	if name != "" {
		if srv, ok := find(func(s domain.Server) bool { return s.Name == name }); ok {
			return srv, nil
		}
		return domain.Server{}, usageHint(fmt.Sprintf("no hay ningún servidor %q", name), " (míralos con «copysse server ls»)", where)
	}
	if srv, ok := find(func(s domain.Server) bool { return s.Default }); ok {
		return srv, nil
	}
	if srv, ok := find(func(s domain.Server) bool { return s.Name == last }); ok {
		return srv, nil
	}
	if len(list) == 1 {
		return list[0], nil
	}
	return domain.Server{}, usageHint("hay varios servidores", ": elige uno con --server", where)
}

// flagsError es un error de uso sobre opciones de la terminal: cli las nombra
// y base dice lo mismo sin ellas, para la app.
func flagsError(cli, base string) error { return WithSteps(usageError("%s", cli), base) }

func noServers() error {
	return usageHint("no hay servidores", ": conecta uno con «copysse server add NOMBRE usuario@host»", StepServers)
}

func noTeamServer(team string) error {
	return usageHint("no hay ningún servidor para el grupo "+team, fmt.Sprintf(": el administrador lo prepara con «copysse "+
		"server setup ADMIN@HOST --team %s» y, en los demás equipos, se registra con «copysse server add NOMBRE %s@HOST "+
		"--team %s»", team, domain.TeamUser(team), team), StepTeams)
}

// wrongKind explica que el servidor nombrado es de otro espacio.
func wrongKind(s domain.Server, team string) error {
	switch {
	case team == "":
		return usageHint(s.Name+" es el servidor del grupo "+s.Team, ": úsalo con --team "+s.Team)
	case s.Team == "":
		return usageError("%s es tu servidor personal: el grupo %s tiene su propio usuario en el servidor (%s)",
			s.Name, team, domain.TeamUser(team))
	}
	return usageError("%s es el servidor del grupo %s, no del grupo %s", s.Name, s.Team, team)
}

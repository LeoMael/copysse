package main

import (
	"context"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// teamActions son las acciones de `copysse team` (docs/SERVIDOR.md §7).
var teamActions = map[string]func(*cli, context.Context, []string) error{
	"init":   (*cli).cmdTeamInit,
	"join":   (*cli).cmdTeamJoin,
	"ls":     (*cli).cmdTeamList,
	"repair": (*cli).cmdTeamRepair,
}

func (c *cli) cmdTeam(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, teamHelp)
		return nil
	}
	act, ok := teamActions[args[0]]
	if !ok {
		return c.optionErr("team", args, fmt.Errorf("acción desconocida: team %s (mira «copysse team help»)", args[0]))
	}
	return act(c, ctx, args[1:])
}

func (c *cli) cmdTeamInit(ctx context.Context, args []string) error {
	return c.teamConnect(ctx, "team init", args, (*app.Team).Init)
}

func (c *cli) cmdTeamJoin(ctx context.Context, args []string) error {
	return c.teamConnect(ctx, "team join", args, (*app.Team).Join)
}

// teamConnect es `team init` y `team join`: EQUIPO [--server S] [--name TU_NOMBRE].
func (c *cli) teamConnect(ctx context.Context, name string, args []string,
	run func(*app.Team, context.Context, app.TeamRequest, app.Confirmer) (*app.TeamResult, error)) error {
	fs := c.newFlags(name)
	req := app.TeamRequest{}
	fs.StringVar(&req.Name, "name", "", "tu nombre en el grupo (por defecto tu usuario de este equipo)")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr(name, args, err)
	}
	if req.Team, err = onePositional(pos, "uso: copysse "+name+" EQUIPO"); err != nil {
		return c.optionErr(name, args, err)
	}
	req.Server = hf.server
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := run(e.team, ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.Team(res), lines: present.TeamResult(res)}, nil
	})
}

func (c *cli) cmdTeamList(ctx context.Context, args []string) error {
	fs := c.newFlags("team ls")
	hf := addHubFlags(fs, true)
	if _, err := parse(fs, args); err != nil {
		return c.optionErr("team ls", args, err)
	}
	return c.hubRun(ctx, "team ls", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		list, err := e.team.List(ctx, hf.server)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.TeamList(list), lines: present.TeamList(list)}, nil
	})
}

// cmdTeamRepair es `team repair EQUIPO [--server S] --accept team_repair`:
// un índice vacío encima de uno que no se puede leer (B4 de la fase 2).
func (c *cli) cmdTeamRepair(ctx context.Context, args []string) error {
	fs := c.newFlags("team repair")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("team repair", args, err)
	}
	req := app.TeamRequest{Server: hf.server}
	if req.Team, err = onePositional(pos, "uso: copysse team repair EQUIPO --accept team_repair"); err != nil {
		return c.optionErr("team repair", args, err)
	}
	return c.hubRun(ctx, "team repair", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.team.Repair(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.TeamRepair(res), lines: present.TeamRepairResult(res)}, nil
	})
}

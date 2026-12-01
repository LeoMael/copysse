package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/infra/remote"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdServerSessions es `server sessions`: lo que hay abierto en el servidor.
// Solo lee.
func (c *cli) cmdServerSessions(ctx context.Context, args []string) error {
	fs := c.newFlags("server sessions")
	req := app.ServerSessionsRequest{}
	fs.BoolVar(&req.All, "all", false, "también las conversaciones cerradas")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err == nil && len(pos) != 0 {
		err = errors.New("uso: copysse server sessions [--server S] [--all]")
	}
	if err != nil {
		return c.optionErr("server sessions", args, err)
	}
	req.Server = hf.server
	return c.hubRun(ctx, "server sessions", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.serverSessions.List(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerSessions(res), lines: present.ServerSessions(res, present.PlanOptions{})}, nil
	})
}

// serverSessionActions son las acciones de `server session`.
var serverSessionActions = map[string]func(*cli, context.Context, []string) error{
	"attach": (*cli).cmdServerAttach,
	"stop":   (*cli).cmdServerStop,
	"rm":     (*cli).cmdServerSessionRm,
}

func (c *cli) cmdServerSession(ctx context.Context, args []string) error {
	return c.subAction(ctx, "server session", serverSessionActions, args)
}

// subAction ejecuta la acción de una orden de dos palabras.
func (c *cli) subAction(ctx context.Context, name string, acts map[string]func(*cli, context.Context, []string) error, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, serverHelp)
		return nil
	}
	act, ok := acts[args[0]]
	if !ok {
		return c.optionErr(name, args, fmt.Errorf("acción desconocida: %s %s (mira «copysse server help»)", name, args[0]))
	}
	return act(c, ctx, args[1:])
}

// idFlags lee las opciones comunes y el ID de una orden de server; extra, las
// propias. Con error, ya es el de opciones.
func (c *cli) idFlags(name string, args []string, extra func(*flag.FlagSet)) (string, *hubFlags, error) {
	fs := c.newFlags(name)
	if extra != nil {
		extra(fs)
	}
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err != nil {
		return "", nil, c.optionErr(name, args, err)
	}
	id, err := onePositional(pos, "uso: copysse "+name+" ID [--server S]")
	if err != nil {
		return "", nil, c.optionErr(name, args, err)
	}
	return id, hf, nil
}

// cmdServerAttach entra en la sesión de un traspaso (con la terminal de aquí);
// con --print o --json, solo da la orden.
func (c *cli) cmdServerAttach(ctx context.Context, args []string) error {
	show := false
	id, hf, err := c.idFlags("server session attach", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&show, "print", false, "solo mostrar la orden de ssh")
	})
	if err != nil {
		return err
	}
	var argv []string
	err = c.hubRun(ctx, "server session attach", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		h, err := e.serverSessions.Attach(ctx, hf.server, id)
		if err != nil {
			return nil, err
		}
		out := &hubOutput{data: jsonv1.ServerAttach(h)}
		if show {
			out.lines = present.ServerAttach(h)
		} else {
			argv = h.Attach
		}
		return out, nil
	})
	if err != nil || hf.json || len(argv) == 0 {
		return err
	}
	return remote.Attach(ctx, argv)
}

func (c *cli) cmdServerStop(ctx context.Context, args []string) error {
	id, hf, err := c.idFlags("server session stop", args, nil)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "server session stop", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.serverSessions.Stop(ctx, app.ServerStopRequest{Server: hf.server, ID: id}, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerStop(res), lines: present.ServerStopResult(res)}, nil
	})
}

func (c *cli) cmdServerSessionRm(ctx context.Context, args []string) error {
	req := app.ServerSessionRmRequest{}
	id, hf, err := c.idFlags("server session rm", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se mandaría a la papelera sin hacer nada")
	})
	if err != nil {
		return err
	}
	req.Server, req.ID = hf.server, id
	return c.hubRun(ctx, "server session rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.serverSessions.Remove(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerSessionRm(res), lines: present.ServerSessionRmResult(res)}, nil
	})
}

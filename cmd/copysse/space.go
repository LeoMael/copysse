package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// spaceActions son las acciones de `copysse space`.
var spaceActions = map[string]func(*cli, context.Context, []string) error{
	"ls":   (*cli).cmdSpaceList,
	"new":  (*cli).cmdSpaceNew,
	"open": (*cli).cmdSpaceOpen,
	"pair": (*cli).cmdSpacePair,
	"rm":   (*cli).cmdSpaceRemove,
}

func (c *cli) cmdSpace(ctx context.Context, args []string) error {
	return c.helpAction(ctx, "space", spaceHelp, spaceActions, args)
}

// helpAction ejecuta la acción de una orden que tiene su propia ayuda.
func (c *cli) helpAction(ctx context.Context, name, help string, acts map[string]func(*cli, context.Context, []string) error, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, help)
		return nil
	}
	act, ok := acts[args[0]]
	if !ok {
		return c.optionErr(name, args, fmt.Errorf("acción desconocida: %s %s (mira «copysse %s help»)", name, args[0], name))
	}
	return act(c, ctx, args[1:])
}

// noArgFlags lee una orden sin argumentos sueltos; extra, sus opciones propias.
func (c *cli) noArgFlags(name string, args []string, extra func(*flag.FlagSet)) (*hubFlags, error) {
	fs := c.newFlags(name)
	if extra != nil {
		extra(fs)
	}
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err == nil && len(pos) != 0 {
		err = errors.New("uso: copysse " + name + " [--server S]")
	}
	if err != nil {
		return nil, c.optionErr(name, args, err)
	}
	return hf, nil
}

func (c *cli) cmdSpaceList(ctx context.Context, args []string) error {
	req := app.WorkspaceListRequest{}
	hf, err := c.noArgFlags("space ls", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&req.Items, "items", false, "contar las conversaciones y las skills de los que se pueden leer aquí")
	})
	if err != nil {
		return err
	}
	req.Server = hf.server
	return c.hubRun(ctx, "space ls", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.workspaces.List(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.WorkspaceList(res), lines: present.WorkspaceList(res, present.PlanOptions{})}, nil
	})
}

func (c *cli) cmdSpaceNew(ctx context.Context, args []string) error {
	const name = "space new"
	encrypted, plain, rec := false, false, recoveryFlags{}
	ws, hf, err := c.idFlags(name, args, func(fs *flag.FlagSet) {
		fs.BoolVar(&encrypted, "encrypted", false, "con frase: el servidor no puede leer nada")
		fs.BoolVar(&plain, "plain", false, "sin cifrar (peligro: --accept "+domain.ConfirmPlainSpace+")")
		rec.add(fs)
	})
	if err != nil {
		return err
	}
	if encrypted == plain {
		return c.optionErr(name, args, errors.New("di cómo va: --encrypted (con frase) o --plain (sin cifrar)"))
	}
	if plain && hf.passStdin {
		return c.optionErr(name, args, errors.New("--passphrase-stdin no va con --plain: sin cifrar no hay frase"))
	}
	if err := rec.check(hf, encrypted); err != nil {
		return c.optionErr(name, args, err)
	}
	req := app.WorkspaceNewRequest{Server: hf.server, Name: ws, Encrypted: encrypted, Recovery: rec.sink()}
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.workspaces.New(ctx, req, g)
		if err != nil {
			return nil, err
		}
		lines := present.WorkspaceNew(res)
		if rec.on {
			lines = present.WorkspaceNewRecovery(res, rec.out.code, rec.out.path)
		}
		return &hubOutput{data: jsonv1.WorkspaceNew(res), lines: lines}, nil
	})
}

func (c *cli) cmdSpaceOpen(ctx context.Context, args []string) error {
	code := false
	ws, hf, err := c.idFlags("space open", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&code, "code", false, "con el código de «space pair» de otro equipo, en vez de con su frase")
	})
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "space open", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.workspaces.Open(ctx, app.WorkspaceOpenRequest{Server: hf.server, Name: ws, Code: code})
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.WorkspaceOpen(res), lines: present.WorkspaceOpen(res)}, nil
	})
}

func (c *cli) cmdSpaceRemove(ctx context.Context, args []string) error {
	req := app.WorkspaceRemoveRequest{}
	ws, hf, err := c.idFlags("space rm", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se borraría sin borrar nada")
	})
	if err != nil {
		return err
	}
	req.Server, req.Name = hf.server, ws
	return c.hubRun(ctx, "space rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.workspaces.Remove(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.WorkspaceRemove(res), lines: present.WorkspaceRemove(res)}, nil
	})
}

// cmdServerSummary es `server summary`. Solo lee.
func (c *cli) cmdServerSummary(ctx context.Context, args []string) error {
	hf, err := c.noArgFlags("server summary", args, nil)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "server summary", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.summary.Summary(ctx, hf.server)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerSummary(res), lines: present.ServerSummary(res, present.PlanOptions{})}, nil
	})
}

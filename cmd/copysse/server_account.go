package main

import (
	"context"
	"flag"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// serverAccountActions son las acciones de `server account`.
var serverAccountActions = map[string]func(*cli, context.Context, []string) error{
	"ls": (*cli).cmdServerAccountList,
	"rm": (*cli).cmdServerAccountRm,
}

func (c *cli) cmdServerAccount(ctx context.Context, args []string) error {
	return c.subAction(ctx, "server account", serverAccountActions, args)
}

func (c *cli) cmdServerAccountList(ctx context.Context, args []string) error {
	space := ""
	hf, err := c.noArgFlags("server account ls", args, func(fs *flag.FlagSet) {
		fs.StringVar(&space, "space", "", "de ese workspace (por defecto, el último usado)")
	})
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "server account ls", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		return deliveries(ctx, e, hf, space)
	})
}

// deliveries es el registro de entregas de cuenta (también `server ls --accounts`).
func deliveries(ctx context.Context, e *env, hf *hubFlags, space string) (*hubOutput, error) {
	list, err := e.hub.Deliveries(ctx, app.HubTarget{Server: hf.server, Workspace: space})
	if err != nil {
		return nil, err
	}
	srv, _ := e.servers.Resolve(ctx, hf.server)
	return &hubOutput{data: jsonv1.Accounts(srv.Name, list), lines: present.Deliveries(srv.Name, list)}, nil
}

func (c *cli) cmdServerAccountRm(ctx context.Context, args []string) error {
	req := app.AccountRemoveRequest{}
	id, hf, err := c.idFlags("server account rm", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se borraría sin borrar nada")
		fs.StringVar(&req.Workspace, "space", "", "de ese workspace (por defecto, donde esté)")
	})
	if err != nil {
		return err
	}
	req.Server, req.ID = hf.server, id
	return c.hubRun(ctx, "server account rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.hub.RemoveDelivery(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.AccountRemove(res), lines: present.AccountRemoveResult(res)}, nil
	})
}

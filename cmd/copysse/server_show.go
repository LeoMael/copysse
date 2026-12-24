package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// errSpaceTeam: un grupo tiene su propio espacio.
var errSpaceTeam = errors.New("--space y --team no van juntos: un grupo tiene su propio espacio")

// cmdServerShow es `server show`: los traspasos y lo guardado en cada
// espacio, o las versiones de un chat. Solo lee.
func (c *cli) cmdServerShow(ctx context.Context, args []string) error {
	fs := c.newFlags("server show")
	req := app.ServerShowRequest{}
	fs.StringVar(&req.Team, "team", "", "solo ese grupo")
	fs.StringVar(&req.Space, "space", "", "solo ese workspace")
	versions := fs.String("versions", "", "las versiones guardadas de esa conversación (id o su principio)")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server show", args, err)
	}
	if len(pos) != 0 {
		return c.optionErr("server show", args, errors.New("uso: copysse server show [--server S] [--space W | --team EQUIPO] [--versions ID]"))
	}
	if req.Space != "" && req.Team != "" {
		return c.optionErr("server show", args, errSpaceTeam)
	}
	req.Server = hf.server
	return c.hubRun(ctx, "server show", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		if *versions != "" {
			res, err := e.content.Versions(ctx, req, *versions)
			if err != nil {
				return nil, err
			}
			return &hubOutput{data: jsonv1.ChatVersions(res), lines: present.ChatVersions(res)}, nil
		}
		res, err := e.content.Show(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerShow(res), lines: present.ServerShow(res, time.Now(), present.PlanOptions{})}, nil
	})
}

// cmdServerChat es `server chat show|rm`.
func (c *cli) cmdServerChat(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, serverHelp)
		return nil
	}
	switch args[0] {
	case "show":
		return c.cmdServerChatShow(ctx, args[1:])
	case "rm":
		return c.cmdServerChatRm(ctx, args[1:])
	}
	return c.optionErr("server chat", args, fmt.Errorf("acción desconocida: server chat %s (mira «copysse server help»)", args[0]))
}

// cmdServerChatShow es `server chat show ID[@N]`.
func (c *cli) cmdServerChatShow(ctx context.Context, args []string) error {
	const name = "server chat show"
	fs := c.newFlags(name)
	req := app.ServerChatShowRequest{}
	fs.StringVar(&req.Team, "team", "", "del grupo en lugar de tus workspaces")
	fs.StringVar(&req.Space, "space", "", "de ese workspace (por defecto, donde esté)")
	fs.IntVar(&req.Page.From, "from", 1, "primer mensaje (negativo: los últimos N)")
	fs.IntVar(&req.Page.Limit, "limit", 0, fmt.Sprintf("cuántos mensajes (por defecto %d)", app.DefaultPage))
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err == nil {
		req.Ref, err = onePositional(pos, "uso: copysse "+name+" ID[@N]")
	}
	if err == nil && req.Space != "" && req.Team != "" {
		err = errSpaceTeam
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	req.Server = hf.server
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.content.ShowChat(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ServerChatShow(res), lines: present.ServerTranscript(res)}, nil
	})
}

// cmdServerChatRm es `server chat rm ID...`.
func (c *cli) cmdServerChatRm(ctx context.Context, args []string) error {
	fs := c.newFlags("server chat rm")
	req := app.ChatRemoveRequest{}
	fs.StringVar(&req.Hub.Space, "team", "", "del grupo en lugar de tus workspaces")
	fs.StringVar(&req.Hub.Workspace, "space", "", "de ese workspace (por defecto, donde esté)")
	fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se borraría sin borrar nada")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("server chat rm", args, err)
	}
	req.Hub.Server, req.IDs = hf.server, pos
	return c.hubRun(ctx, "server chat rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.content.RemoveChats(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.ChatRemove(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ChatRemoveResult(res)}, nil
	})
}

package main

import (
	"context"
	"errors"
	"flag"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// placeFlags dicen dónde va lo que se sube o se baja: un workspace o suelto.
type placeFlags struct {
	space string
	// Solo al subir:
	loose, plain bool
	label        string
}

func (p *placeFlags) add(fs *flag.FlagSet, push bool) {
	fs.StringVar(&p.space, "space", "", "workspace del servidor (por defecto, el último usado)")
	if push {
		fs.BoolVar(&p.loose, "loose", false, "suelto: fuera de un workspace, con su propia frase o --plain")
		fs.BoolVar(&p.plain, "plain", false, "con --loose: sin cifrar (peligro: --accept "+domain.ConfirmLoosePlain+")")
		fs.StringVar(&p.label, "label", "", "con --loose: el nombre que se verá sin la frase (solo con una cosa)")
	}
}

// check dice qué opciones no van juntas.
func (p *placeFlags) check(hf *hubFlags) error {
	switch {
	case !p.loose && (p.plain || p.label != ""):
		return errors.New("--plain y --label solo van con --loose")
	case p.loose && p.space != "":
		return errors.New("--loose y --space no van juntos: lo suelto va fuera de los workspaces")
	case p.plain && hf.passStdin:
		return errors.New("--passphrase-stdin no va con --plain: sin cifrar no hay frase")
	}
	return nil
}

// looseActions son las acciones de `copysse loose`.
var looseActions = map[string]func(*cli, context.Context, []string) error{
	"ls": (*cli).cmdLooseList,
	"rm": (*cli).cmdLooseRemove,
}

func (c *cli) cmdLoose(ctx context.Context, args []string) error {
	return c.helpAction(ctx, "loose", looseHelp, looseActions, args)
}

func (c *cli) cmdLooseList(ctx context.Context, args []string) error {
	hf, err := c.noArgFlags("loose ls", args, nil)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "loose ls", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.loose.List(ctx, hf.server)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.LooseList(res), lines: present.LooseList(res)}, nil
	})
}

func (c *cli) cmdLooseRemove(ctx context.Context, args []string) error {
	const name = "loose rm"
	fs := c.newFlags(name)
	req := app.LooseRemoveRequest{}
	fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se borraría sin borrar nada")
	hf := addHubFlags(fs, true)
	pos, err := parse(fs, args)
	if err == nil && len(pos) == 0 {
		err = errors.New("uso: copysse loose rm ID... [--server S]")
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	req.Server, req.IDs = hf.server, pos
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.loose.Remove(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.LooseRemove(res), lines: present.LooseRemove(res)}, nil
	})
}

// loosePush sube con push algo suelto y lo enseña.
func (c *cli) loosePush(ctx context.Context, name string, hf *hubFlags, push func(*env, *app.ConfirmGate) (*app.LoosePushResult, error)) error {
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := push(e, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.LoosePush(res)
		return &hubOutput{data: data, warnings: ws, lines: present.LoosePush(res)}, nil
	})
}

// looseID es el id de lo suelto que se pide en `pull l-ID` ("" si no es eso).
func looseID(ids []string) (string, error) {
	for _, id := range ids {
		if domain.ValidLooseID(id) {
			if len(ids) != 1 {
				return "", errors.New("lo suelto (l-…) se baja de uno en uno: copysse pull l-ID")
			}
			return id, nil
		}
	}
	return "", nil
}

// loosePull es `pull l-ID`.
func (c *cli) loosePull(ctx context.Context, f *chatFlags, req app.LoosePullRequest) error {
	req.Server, req.DryRun = f.hub.server, f.dryRun
	return c.hubRun(ctx, "pull", f.hub, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.loose.Pull(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.LoosePull(res)
		return &hubOutput{data: data, warnings: ws, lines: present.LoosePull(res, e.shell)}, nil
	})
}

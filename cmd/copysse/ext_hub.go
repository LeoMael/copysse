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

// extHubFlags son las opciones comunes de ext push, pull y remote. --team se
// declara solo para decir por qué no vale.
type extHubFlags struct {
	hf     *hubFlags
	place  placeFlags
	team   string
	dryRun bool
}

func addExtHub(fs *flag.FlagSet, push bool) *extHubFlags {
	f := &extHubFlags{hf: addHubFlags(fs, true)}
	f.place.add(fs, push)
	fs.StringVar(&f.team, "team", "", "no se admite: las extensiones solo van a tus workspaces")
	return f
}

func (f *extHubFlags) addDryRun(fs *flag.FlagSet) {
	fs.BoolVar(&f.dryRun, "dry-run", false, "mostrar lo que se haría sin cambiar nada")
}

// target rechaza --team (código 2).
func (f *extHubFlags) target() (app.HubTarget, error) {
	if f.team != "" {
		return app.HubTarget{}, errors.New("--team no vale con las extensiones: en un grupo serían código de otra persona; " +
			"van solo a tus workspaces")
	}
	return app.HubTarget{Server: f.hf.server, Workspace: f.place.space}, f.place.check(f.hf)
}

// cmdExtPush sube extensiones a un workspace del servidor o sueltas.
func (c *cli) cmdExtPush(ctx context.Context, args []string) error {
	const name = "ext push"
	fs := c.newFlags(name)
	req := app.ExtPushRequest{}
	from := fs.String("from", string(domain.DefaultTool), "cuenta de origen: HERRAMIENTA[:CUENTA]")
	fs.BoolVar(&req.Fav, "fav", false, "las favoritas que tenga la cuenta")
	kinds := fs.String("kind", "", kindFlagHelp)
	all := fs.Bool("all", false, "todas las extensiones de "+extKindList())
	scope := fs.String("scope", "", scopeFlagHelp)
	fs.BoolVar(&req.Replace, "replace", false, "subir también las que se separaron (la del servidor queda como versión anterior)")
	fs.BoolVar(&req.WithSecrets, "with-secrets", false, "subir también las que llevan posibles secretos (peligro: --accept with_secrets)")
	f := addExtHub(fs, true)
	f.addDryRun(fs)
	pos, err := parse(fs, args)
	if err == nil {
		req.Hub, err = f.target()
	}
	if err == nil {
		req.From, err = parseEnd("--from", *from)
	}
	if err == nil {
		req.Select, err = pushSelection(pos, *kinds, *all, req.Fav)
	}
	if err == nil {
		req.Select.Scope, err = parseScope(*scope)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	req.DryRun = f.dryRun
	if f.place.loose {
		loose := app.LooseExtRequest{ExtPushRequest: req, Plain: f.place.plain, Label: f.place.label}
		return c.loosePush(ctx, name, f.hf, func(e *env, g *app.ConfirmGate) (*app.LoosePushResult, error) {
			res, err := e.loose.PushExts(ctx, loose, g)
			return res, extFailure(err, req.From)
		})
	}
	return c.hubRun(ctx, name, f.hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.Push(ctx, req, g)
		if err != nil {
			return nil, extFailure(err, req.From)
		}
		data, ws := jsonv1.ExtPush(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtPushResult(res)}, nil
	})
}

// pushSelection: referencias, --kind, --all o --fav; una sola forma.
func pushSelection(pos []string, kinds string, all, fav bool) (app.ExtSelection, error) {
	ks, err := parseKinds(kinds)
	if err != nil {
		return app.ExtSelection{}, err
	}
	n := 0
	for _, on := range []bool{len(pos) > 0, len(ks) > 0, all, fav} {
		if on {
			n++
		}
	}
	switch {
	case n == 0:
		return app.ExtSelection{}, errors.New("indica qué extensiones: TIPO:NOMBRE..., --fav, --kind TIPO o --all")
	case n > 1:
		return app.ExtSelection{}, errors.New("elige una sola forma: TIPO:NOMBRE..., --fav, --kind o --all")
	case all:
		ks = cliExtKinds
	}
	refs, err := parseExtRefs(pos)
	return app.ExtSelection{Refs: refs, Kinds: ks}, err
}

// cmdExtPull trae extensiones de un workspace del servidor.
func (c *cli) cmdExtPull(ctx context.Context, args []string) error {
	const name = "ext pull"
	fs := c.newFlags(name)
	req := app.ExtPullRequest{}
	to := fs.String("to", "", "cuenta de destino: HERRAMIENTA[:CUENTA], o :CUENTA de la herramienta de cada una (por defecto, su principal)")
	fs.BoolVar(&req.Fav, "fav", false, "las favoritas")
	fs.BoolVar(&req.All, "all", false, "todas")
	fs.BoolVar(&req.Replace, "replace", false, "reemplazar, con respaldo, las que aquí son distintas; por defecto se conservan")
	fs.BoolVar(&req.AllowPlugin, "allow-plugin", false, allowPluginHelp)
	list := fs.Bool("list", false, "solo listar lo que hay en el servidor")
	f := addExtHub(fs, false)
	f.addDryRun(fs)
	pos, err := parse(fs, args)
	if err == nil {
		req.Hub, err = f.target()
	}
	if err == nil && *to != "" {
		req.To, err = parseImportEnd(*to)
	}
	if err == nil {
		err = checkPull(pos, req, *list)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	if *list {
		return c.extRemoteList(ctx, name, f.hf, req.Hub)
	}
	req.Refs, req.DryRun = pos, f.dryRun
	return c.hubRun(ctx, name, f.hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.Pull(ctx, req, g)
		if err != nil {
			return nil, extFailure(err, app.Target{})
		}
		data, ws := jsonv1.ExtPull(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtPullResult(res)}, nil
	})
}

func checkPull(pos []string, req app.ExtPullRequest, list bool) error {
	some := len(pos) > 0 || req.Fav || req.All
	switch {
	case list && some:
		return errors.New("--list enseña todo lo del servidor: no va con referencias, --fav ni --all")
	case !list && !some:
		return errors.New("indica qué extensiones: TIPO:NOMBRE..., --fav o --all (míralas con --list)")
	case req.All && (len(pos) > 0 || req.Fav):
		return errors.New("--all no se combina con referencias ni con --fav")
	}
	return nil
}

func (c *cli) extRemoteList(ctx context.Context, name string, hf *hubFlags, tg app.HubTarget) error {
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.RemoteList(ctx, tg)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ExtRemote(res), lines: present.ExtRemoteTable(res)}, nil
	})
}

// cmdExtRemote es ext remote ls|show|rm.
func (c *cli) cmdExtRemote(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, extUsageText())
		return nil
	}
	switch args[0] {
	case "ls", "list":
		return c.extRemoteLs(ctx, args[1:])
	case "show":
		return c.extRemoteShow(ctx, args[1:])
	case "rm":
		return c.extRemoteRm(ctx, args[1:])
	}
	return c.optionErr("ext remote", args, fmt.Errorf("acción desconocida: ext remote %s (ls, show o rm)", args[0]))
}

func (c *cli) extRemoteLs(ctx context.Context, args []string) error {
	const name = "ext remote ls"
	fs := c.newFlags(name)
	f := addExtHub(fs, false)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, name)
	}
	var tg app.HubTarget
	if err == nil {
		tg, err = f.target()
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.extRemoteList(ctx, name, f.hf, tg)
}

func (c *cli) extRemoteRm(ctx context.Context, args []string) error {
	const name = "ext remote rm"
	fs := c.newFlags(name)
	f := addExtHub(fs, false)
	f.addDryRun(fs)
	pos, err := parse(fs, args)
	if err == nil && len(pos) == 0 {
		err = errors.New("uso: copysse ext remote rm TIPO:NOMBRE@VERSIÓN...")
	}
	req := app.ExtRemoteRemoveRequest{Refs: pos, DryRun: f.dryRun}
	if err == nil {
		req.Hub, err = f.target()
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, f.hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.RemoteRemove(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.ExtRemoteRemove(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtRemoteRemoveResult(res)}, nil
	})
}

// extRemoteShow enseña una extensión del servidor sin instalarla.
func (c *cli) extRemoteShow(ctx context.Context, args []string) error {
	const name = "ext remote show"
	fs := c.newFlags(name)
	file := fs.String("file", "", "archivo de la extensión que se enseña (por defecto SKILL.md o el único que tenga)")
	f := addExtHub(fs, false)
	pos, err := parse(fs, args)
	if err == nil && len(pos) != 1 {
		err = errors.New("uso: copysse ext remote show TIPO:NOMBRE[@VERSIÓN] [--file RUTA]")
	}
	var tg app.HubTarget
	if err == nil {
		tg, err = f.target()
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, f.hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.RemoteShow(ctx, tg, pos[0], *file)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.ExtShow(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtShow(res)}, nil
	})
}

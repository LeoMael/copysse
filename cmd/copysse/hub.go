package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// chatFlags son las opciones de push y pull que eligen conversaciones.
type chatFlags struct {
	hub     *hubFlags
	tg      *targetFlags
	project string
	all     bool
	dryRun  bool
	team    string
	share   bool // --account sin valor o --share-account: llevar la cuenta (§13)
	ttl     time.Duration
	keep    bool
	mode    string
	deliv   string
	noPass  bool
}

func (c *cli) chatFlags(name string, push bool) (*flag.FlagSet, *chatFlags) {
	fs := c.newFlags(name)
	f := &chatFlags{hub: addHubFlags(fs, true), tg: addTargetOptional(fs, `cuenta local ("default" = la principal)`)}
	fs.StringVar(&f.project, "project", ".", "carpeta del proyecto")
	fs.BoolVar(&f.all, "all", false, "todos los proyectos")
	fs.BoolVar(&f.dryRun, "dry-run", false, "mostrar lo que se haría sin cambiar nada")
	fs.StringVar(&f.team, "team", "", "grupo en lugar de tu espacio personal (nunca con --account)")
	fs.BoolVar(&f.share, "share-account", false, "llevar la sesión de la cuenta (lo mismo que --account sin valor)")
	if push {
		fs.DurationVar(&f.ttl, "ttl", domain.DefaultDeliveryTTL, "con --account: caducidad de la entrega (1h–168h)")
		fs.BoolVar(&f.keep, "keep", false, "con --account: no borrarla al instalarla (peligro: --accept keep_delivery)")
		fs.BoolVar(&f.noPass, "no-delivery-passphrase", false, "con --account: sin frase de entrega (peligro: --accept "+
			"account_share,no_delivery_passphrase)")
		fs.StringVar(&f.mode, "mode", "", "con --account: token (llave de acceso, recomendada) o creds (Copiar mi sesión)")
	} else {
		fs.StringVar(&f.deliv, "delivery", "", "con --account: id de la entrega (por defecto la más reciente; si hay alguna sin frase, hay que decirlo)")
		fs.BoolVar(&f.noPass, "no-delivery-passphrase", false, "con --account y --delivery: aceptar una entrega sin frase "+
			"(peligro: --accept account_share,unverified_delivery)")
	}
	return fs, f
}

// noPassConflict: una frase que se ignoraría en silencio.
func (f *chatFlags) noPassConflict() error {
	if f.noPass && f.hub.passStdin {
		return errors.New("--no-delivery-passphrase y --passphrase-stdin no van juntos: o hay frase o no")
	}
	return nil
}

// shareAccountArgs: `--account` sin valor (al final o antes de otra opción)
// es `--share-account` (§13); `--account NOMBRE` sigue eligiendo la cuenta.
func shareAccountArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i, a := range args {
		if (a == "--account" || a == "-account") && (i == len(args)-1 || strings.HasPrefix(args[i+1], "-")) {
			a = "--share-account"
		}
		out = append(out, a)
	}
	return out
}

func (c *cli) cmdPush(ctx context.Context, args []string) error {
	fs, f := c.chatFlags("push", true)
	memory := fs.Bool("with-memory", false, "incluir la memoria del proyecto (a un grupo: --accept team_memory)")
	ids, err := parse(fs, shareAccountArgs(args))
	if err != nil {
		return c.optionErr("push", args, err)
	}
	tg, err := f.tg.target()
	if err != nil {
		return c.optionErr("push", args, err)
	}
	if f.share {
		if err := f.noPassConflict(); err != nil {
			return c.optionErr("push", args, err)
		}
		return c.pushAccount(ctx, f, tg)
	}
	if f.noPass {
		return c.optionErr("push", args, errors.New("--no-delivery-passphrase solo va con --account"))
	}
	req := app.PushRequest{Hub: app.HubTarget{Server: f.hub.server, Space: f.team}, Local: tg, IDs: ids, All: f.all,
		ProjectDir: f.project, WithMemory: *memory, DryRun: f.dryRun}
	return c.hubRun(ctx, "push", f.hub, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.hub.Push(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.Push(res)
		return &hubOutput{data: data, warnings: ws, lines: present.PushResult(res)}, nil
	})
}

func (c *cli) pushAccount(ctx context.Context, f *chatFlags, tg app.Target) error {
	if tg.Tool == "" {
		tg.Tool = domain.DefaultTool
	}
	req := app.AccountPushRequest{Hub: app.HubTarget{Server: f.hub.server}, Local: tg, Mode: domain.AuthMode(f.mode),
		TTL: f.ttl, Keep: f.keep, Team: f.team, NoPassphrase: f.noPass}
	return c.hubRun(ctx, "push", f.hub, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.hub.PushAccount(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.AccountPush(res), warnings: jsonv1.Warnings(res.Preview.Warnings),
			lines: present.AccountPushResult(res)}, nil
	})
}

func (c *cli) cmdPull(ctx context.Context, args []string) error {
	fs, f := c.chatFlags("pull", false)
	list := fs.Bool("list", false, "solo listar (no baja nada)")
	remote := fs.Bool("remote", false, "con --list: solo lo que está en el servidor")
	local := fs.Bool("local", false, "con --list: solo lo que falta subir")
	from := fs.String("from", "", "solo las de este autor (nombre o nombre@equipo)")
	cwd := fs.String("cwd", "", "carpeta de destino en este equipo")
	ids, err := parse(fs, shareAccountArgs(args))
	if err != nil {
		return c.optionErr("pull", args, err)
	}
	tg, err := f.tg.target()
	if err != nil {
		return c.optionErr("pull", args, err)
	}
	only, err := listOnly(*list, *remote, *local)
	if err != nil {
		return c.hubFail("pull", f.hub, err)
	}
	if f.share {
		if err := f.noPassConflict(); err != nil {
			return c.optionErr("pull", args, err)
		}
		return c.pullAccount(ctx, f, tg)
	}
	if f.noPass {
		return c.optionErr("pull", args, errors.New("--no-delivery-passphrase solo va con --account"))
	}
	req := app.PullRequest{Hub: app.HubTarget{Server: f.hub.server, Space: f.team}, Local: tg, IDs: ids, From: *from, All: f.all,
		ProjectDir: f.project, Cwd: *cwd, DryRun: f.dryRun, Only: only}
	return c.hubRun(ctx, "pull", f.hub, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		if *list {
			res, err := e.hub.List(ctx, req)
			if err != nil {
				return nil, err
			}
			return &hubOutput{data: jsonv1.List(res), lines: present.HubList(res)}, nil
		}
		res, err := e.hub.Pull(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.Pull(res)
		return &hubOutput{data: data, warnings: ws, lines: present.PullResult(res, e.shell)}, nil
	})
}

// listOnly es el filtro de `pull --list`: --remote y --local no van juntos
// ni sin --list.
func listOnly(list, remote, local bool) (app.ListOnly, error) {
	switch {
	case (remote || local) && !list:
		return app.ListAll, fmt.Errorf("%w: --remote y --local solo van con --list", app.ErrUsage)
	case remote && local:
		return app.ListAll, fmt.Errorf("%w: --remote y --local no van juntos: sin ninguno se lista todo", app.ErrUsage)
	case remote:
		return app.ListRemote, nil
	case local:
		return app.ListLocal, nil
	}
	return app.ListAll, nil
}

func (c *cli) pullAccount(ctx context.Context, f *chatFlags, tg app.Target) error {
	req := app.AccountPullRequest{Hub: app.HubTarget{Server: f.hub.server}, Local: tg, Delivery: f.deliv, Team: f.team,
		NoPassphrase: f.noPass}
	return c.hubRun(ctx, "pull", f.hub, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.hub.PullAccount(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.AccountPull(res), lines: present.AccountPullResult(res)}, nil
	})
}

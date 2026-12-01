package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/handoff"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// handoffActions son las acciones de `copysse handoff` (docs/SERVIDOR.md
// §7). Las de hereActions son las órdenes ocultas que ejecuta el
// copysse del servidor (handoff_server.go).
var handoffActions = map[string]func(*cli, context.Context, []string) error{
	"status": (*cli).cmdHandoffStatus,
	"back":   (*cli).cmdHandoffBack,
}

// cmdHandoff es `copysse handoff SERVIDOR [ID]` o una de sus acciones.
func (c *cli) cmdHandoff(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, handoffHelp)
		return nil
	}
	if act, ok := handoffActions[args[0]]; ok {
		return act(c, ctx, args[1:])
	}
	if act, ok := hereActions[args[0]]; ok {
		handoff.PrivateUmask()
		return act(c, ctx, args[1:])
	}
	return c.cmdHandoffStart(ctx, args)
}

// multiFlag es una opción que se puede repetir (--with-file).
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func (c *cli) cmdHandoffStart(ctx context.Context, args []string) error {
	fs := c.newFlags("handoff")
	req := app.HandoffRequest{}
	tg := addTargetOptional(fs, `cuenta de aquí ("default" = la principal)`)
	fs.StringVar(&req.ProjectDir, "project", ".", "carpeta del proyecto")
	fs.StringVar(&req.RemoteAccount, "remote-account", "", "cuenta en el servidor (por defecto la principal)")
	fs.StringVar(&req.Auth, "auth", "auto", "cuenta allí: auto, none o token (la llave de acceso)")
	fs.StringVar(&req.Snapshot, "snapshot", "", "git (por defecto en un repositorio) o rsync (el árbol entero)")
	fs.BoolVar(&req.History, "history", false, "con git, llevar también la historia de la rama (por defecto solo el estado de ahora)")
	var files multiFlag
	fs.Var(&files, "with-file", "llevar también este archivo ignorado (.env…; repetible; --accept with_file)")
	fs.BoolVar(&req.Replace, "replace", false, "reemplazar un traspaso de este proyecto que ya esté allí (--accept replace)")
	fs.BoolVar(&req.DryRun, "dry-run", false, "revisar y mostrar lo que se haría sin pasar nada")
	fs.BoolVar(&req.InstallCopysse, "install-copysse", false, "subir este copysse al servidor si falta, es más antiguo o no se puede saber")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil {
		return c.optionErr("handoff", args, err)
	}
	if len(pos) < 1 || len(pos) > 2 {
		return c.optionErr("handoff", args, errors.New("uso: copysse handoff SERVIDOR [ID] [opciones] (mira «copysse handoff help»)"))
	}
	req.Server, req.Files = pos[0], files
	if len(pos) == 2 {
		req.ID = pos[1]
	}
	if req.Local, err = tg.target(); err != nil {
		return c.optionErr("handoff", args, err)
	}
	return c.hubRun(ctx, "handoff", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.handoff.Start(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.Handoff(res)
		return &hubOutput{data: data, warnings: ws, lines: present.HandoffResult(res)}, nil
	})
}

func (c *cli) cmdHandoffStatus(ctx context.Context, args []string) error {
	fs := c.newFlags("handoff status")
	req := app.HandoffStatusRequest{}
	fs.StringVar(&req.ProjectDir, "project", "", "solo los de este proyecto")
	fs.BoolVar(&req.All, "all", false, "todos (lo mismo que sin --project)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil || len(pos) > 1 {
		return c.optionErr("handoff status", args, errors.Join(err, errIf(len(pos) > 1, "uso: copysse handoff status [SERVIDOR] [--project DIR | --all]")))
	}
	if len(pos) == 1 {
		req.Server = pos[0]
	}
	return c.hubRun(ctx, "handoff status", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		ls, err := e.handoff.Status(ctx, req)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.HandoffStatus(ls), lines: present.HandoffStatus(ls, time.Now())}, nil
	})
}

func (c *cli) cmdHandoffBack(ctx context.Context, args []string) error {
	fs := c.newFlags("handoff back")
	req := app.HandoffBackRequest{}
	fs.StringVar(&req.ID, "id", "", "el traspaso (por defecto el único del proyecto)")
	fs.StringVar(&req.ProjectDir, "project", ".", "carpeta del proyecto")
	fs.BoolVar(&req.Stop, "stop", false, "si el agente sigue en marcha, cerrarlo cuando lleve un rato sin actividad")
	fs.BoolVar(&req.KeepRemote, "keep-remote", false, "no limpiar el servidor (carpeta y conversación); el traspaso "+
		"sigue guardado aquí y otro «handoff back» lo trae y lo limpia")
	fs.BoolVar(&req.KeepAuth, "keep-auth", false, "dejar tu llave de acceso instalada en la cuenta del servidor "+
		"(--accept keep_auth)")
	hf := addHubFlags(fs, false)
	pos, err := parse(fs, args)
	if err != nil || len(pos) > 1 {
		return c.optionErr("handoff back", args, errors.Join(err, errIf(len(pos) > 1, "uso: copysse handoff back [SERVIDOR] [--id ID]")))
	}
	if len(pos) == 1 {
		req.Server = pos[0]
	}
	if req.ID != "" {
		req.ProjectDir = ""
	}
	return c.hubRun(ctx, "handoff back", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.handoff.Back(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.HandoffBack(res), warnings: jsonv1.Warnings(res.Warnings),
			lines: present.HandoffBackResult(res)}, nil
	})
}

// errIf es un error con msg si cond (nil si no).
func errIf(cond bool, msg string) error {
	if cond {
		return errors.New(msg)
	}
	return nil
}

var _ flag.Value = (*multiFlag)(nil)

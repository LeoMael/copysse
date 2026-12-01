package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// listFlags son las opciones que eligen conversaciones por lista.
type listFlags struct {
	tg          *targetFlags
	project     string
	all         bool
	allAccounts bool
	older       string
}

func addListFlags(fs *flag.FlagSet) *listFlags {
	f := &listFlags{tg: addTargetOptional(fs, accountHelp)}
	fs.StringVar(&f.project, "project", ".", "carpeta del proyecto")
	fs.BoolVar(&f.all, "all", false, "todas las sesiones de todos los proyectos")
	fs.BoolVar(&f.allAccounts, "all-accounts", false, "todas las cuentas (sin -t, de todas las herramientas)")
	fs.StringVar(&f.older, "older-than", "", "solo las que no se usan desde hace ese tiempo: 90d, 12w, 36h")
	return f
}

// request valida las opciones.
func (f *listFlags) request() (app.ChatListRequest, error) {
	req := app.ChatListRequest{All: f.all, AllAccounts: f.allAccounts}
	var err error
	if req.Target, err = f.tg.target(); err != nil {
		return req, err
	}
	if f.older != "" {
		if req.OlderThan, err = domain.ParseAge(f.older); err != nil {
			return req, err
		}
	}
	if !f.all {
		req.Cwd, err = sys.RealPath(f.project)
	}
	return req, err
}

func (c *cli) cmdSessionList(ctx context.Context, args []string) error {
	fs := c.newFlags("session list")
	lf := addListFlags(fs)
	open := fs.Bool("open", false, "solo las abiertas ahora")
	sort := fs.String("sort", string(app.SortUsed), "orden: used, size o created")
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil && len(pos) > 0 {
		err = errors.New("session list no lleva argumentos sueltos")
	}
	var req app.ChatListRequest
	if err == nil {
		req, err = lf.request()
	}
	if err != nil {
		return c.optionErr("session list", args, err)
	}
	req.Open, req.Sort = *open, app.ChatSort(*sort)
	return c.hubRun(ctx, "session list", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		list, err := e.chats.List(ctx, req)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.SessionList(list)
		var head present.Lines
		if !req.All {
			head = present.Lines{{Text: present.SessionsHeader(req.Cwd)}, {}}
		}
		return &hubOutput{data: data, warnings: ws, lines: append(head, present.ChatTable(list)...)}, nil
	})
}

// chatRef son las opciones de una orden sobre una conversación.
func (c *cli) chatRef(name string, args []string, more func(*flag.FlagSet)) (app.ChatRef, *hubFlags, error) {
	fs := c.newFlags(name)
	tf := addTargetOptional(fs, accountHelp)
	hf := addJSON(fs)
	if more != nil {
		more(fs)
	}
	pos, err := parse(fs, args)
	var ref app.ChatRef
	if err == nil {
		ref.ID, err = onePositional(pos, "uso: copysse "+name+" ID")
	}
	var tg app.Target
	if err == nil {
		tg, err = tf.target()
	}
	ref.Tool, ref.Account = tg.Tool, tg.Account
	return ref, hf, c.optionErr(name, args, err)
}

func (c *cli) cmdSessionInfo(ctx context.Context, args []string) error {
	ref, hf, err := c.chatRef("session info", args, nil)
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "session info", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		d, err := e.chats.Info(ctx, ref)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.SessionInfo(d)
		return &hubOutput{data: data, warnings: ws, lines: present.ChatInfo(d)}, nil
	})
}

func (c *cli) cmdSessionShow(ctx context.Context, args []string) error {
	var page app.TranscriptPage
	ref, hf, err := c.chatRef("session show", args, func(fs *flag.FlagSet) {
		fs.IntVar(&page.From, "from", 1, "primer mensaje (negativo: los últimos N)")
		fs.IntVar(&page.Limit, "limit", 0, fmt.Sprintf("cuántos mensajes (por defecto %d)", app.DefaultPage))
	})
	if err != nil {
		return err
	}
	return c.hubRun(ctx, "session show", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		t, err := e.chats.Show(ctx, ref, page)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.SessionShow(t)
		return &hubOutput{data: data, warnings: ws, lines: present.Transcript(t)}, nil
	})
}

func (c *cli) cmdSessionRm(ctx context.Context, args []string) error {
	fs := c.newFlags("session rm")
	tf := addTargetOptional(fs, accountHelp)
	dry := fs.Bool("dry-run", false, "mostrar lo que se movería sin mover nada")
	hf := addConfirmJSON(fs)
	ids, err := parse(fs, args)
	var tg app.Target
	if err == nil {
		tg, err = tf.target()
	}
	if err != nil {
		return c.optionErr("session rm", args, err)
	}
	req := app.TrashRequest{DryRun: *dry}
	for _, id := range ids {
		req.Refs = append(req.Refs, app.ChatRef{Tool: tg.Tool, Account: tg.Account, ID: id})
	}
	return c.trashRun(ctx, "session rm", hf, func(e *env, g *app.ConfirmGate) (*app.TrashResult, error) {
		return e.chats.Remove(ctx, req, g)
	})
}

func (c *cli) cmdSessionPrune(ctx context.Context, args []string) error {
	fs := c.newFlags("session prune")
	lf := addListFlags(fs)
	dry := fs.Bool("dry-run", false, "mostrar lo que se movería sin mover nada")
	hf := addConfirmJSON(fs)
	pos, err := parse(fs, args)
	switch {
	case err != nil:
	case len(pos) > 0:
		err = errors.New("session prune no lleva argumentos sueltos (para una conversación, session rm)")
	case lf.older == "":
		err = errors.New("falta --older-than (por ejemplo 90d)")
	}
	req := app.PruneRequest{DryRun: *dry}
	if err == nil {
		req.List, err = lf.request()
	}
	if err != nil {
		return c.optionErr("session prune", args, err)
	}
	return c.trashRun(ctx, "session prune", hf, func(e *env, g *app.ConfirmGate) (*app.TrashResult, error) {
		return e.chats.Prune(ctx, req, g)
	})
}

// trashRun ejecuta una orden que mueve conversaciones a la papelera.
func (c *cli) trashRun(ctx context.Context, name string, hf *hubFlags, run func(*env, *app.ConfirmGate) (*app.TrashResult, error)) error {
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := run(e, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.SessionTrash(res)
		return &hubOutput{data: data, warnings: ws, lines: present.TrashResult(res)}, nil
	})
}

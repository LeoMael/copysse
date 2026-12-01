package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdSessionTrash es `session trash list|restore|empty`.
func (c *cli) cmdSessionTrash(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return c.optionErr("session trash", args, errors.New("falta la acción: list, restore o empty"))
	}
	if isHelp(args[0]) {
		return c.showHelp(sessionUsage)
	}
	switch args[0] {
	case "list":
		return c.cmdTrashList(ctx, args[1:])
	case "restore":
		return c.cmdTrashRestore(ctx, args[1:])
	case "empty":
		return c.cmdTrashEmpty(ctx, args[1:])
	}
	return c.optionErr("session trash", args, fmt.Errorf("acción desconocida: session trash %s (list, restore o empty)", args[0]))
}

func (c *cli) cmdTrashList(ctx context.Context, args []string) error {
	const name = "session trash list"
	fs := c.newFlags(name)
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil && len(pos) > 0 {
		err = errors.New(name + " no lleva argumentos sueltos")
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		l, err := e.chats.Trash(ctx)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.TrashList(l)
		return &hubOutput{data: data, warnings: ws, lines: present.TrashList(l)}, nil
	})
}

func (c *cli) cmdTrashRestore(ctx context.Context, args []string) error {
	const name = "session trash restore"
	fs := c.newFlags(name)
	partial := fs.Bool("partial", false, "devolver lo que falta; lo que choca queda al lado, con otro nombre (nunca pisa nada)")
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	id := ""
	if err == nil {
		id, err = onePositional(pos, "uso: copysse "+name+" ID")
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		r, err := e.chats.Restore(ctx, app.RestoreRequest{Ref: id, Partial: *partial})
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.TrashRestore(r)
		return &hubOutput{data: data, warnings: ws, lines: present.TrashRestored(r)}, nil
	})
}

func (c *cli) cmdTrashEmpty(ctx context.Context, args []string) error {
	const name = "session trash empty"
	fs := c.newFlags(name)
	older := fs.String("older-than", "", "solo lo que lleva en la papelera al menos ese tiempo: 7d, 2w, 36h")
	dry := fs.Bool("dry-run", false, "mostrar lo que se borraría sin borrar nada")
	hf := addConfirmJSON(fs)
	pos, err := parse(fs, args)
	req := app.EmptyTrashRequest{DryRun: *dry}
	switch {
	case err != nil:
	case len(pos) > 0:
		err = errors.New(name + " no lleva argumentos sueltos")
	case *older != "":
		req.OlderThan, err = domain.ParseAge(*older)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		r, err := e.chats.EmptyTrash(ctx, req, g)
		if err != nil {
			return nil, err
		}
		data, ws := jsonv1.TrashEmpty(r)
		return &hubOutput{data: data, warnings: ws, lines: present.TrashEmptied(r)}, nil
	})
}

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// parseExtRefs convierte los TIPO:NOMBRE de una orden.
func parseExtRefs(args []string) ([]domain.ExtRef, error) {
	out := make([]domain.ExtRef, 0, len(args))
	for _, a := range args {
		kind, name, ok := strings.Cut(a, ":")
		if !ok || name == "" {
			return nil, fmt.Errorf("%q: la referencia es TIPO:NOMBRE (por ejemplo skill:%s)", a, strings.TrimSuffix(a, ":"))
		}
		k, err := parseKind(kind)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.ExtRef{Kind: k, Name: name})
	}
	return out, nil
}

// pickFlags son -t, --account y --scope: en qué cuenta se buscan.
type pickFlags struct {
	tf    *targetFlags
	scope string
}

func addPick(fs *flag.FlagSet) *pickFlags {
	p := &pickFlags{tf: addTarget(fs, accountHelp)}
	fs.StringVar(&p.scope, "scope", "", "account (de la cuenta) o machine (del equipo), si está en las dos")
	return p
}

func (p *pickFlags) pick(refs []string) (app.ExtPick, error) {
	var out app.ExtPick
	var err error
	if out.Target, err = p.tf.target(); err != nil {
		return out, err
	}
	out.Scope = domain.ExtScope(p.scope)
	if out.Scope != "" && out.Scope != domain.ScopeAccount && out.Scope != domain.ScopeMachine {
		return out, fmt.Errorf("--scope %q: se espera account o machine", p.scope)
	}
	out.Refs, err = parseExtRefs(refs)
	return out, err
}

// cmdExtShow enseña una extensión: sus datos, sus archivos y el contenido
// del principal o del pedido.
func (c *cli) cmdExtShow(ctx context.Context, args []string) error {
	fs := c.newFlags("ext show")
	req := app.ExtShowRequest{}
	fs.StringVar(&req.File, "file", "", "archivo de la extensión que se enseña (por defecto SKILL.md o el único que tenga)")
	project := fs.String("project", "", "carpeta de un proyecto cuyas extensiones también se miran")
	pf := addPick(fs)
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil && len(pos) != 1 {
		err = errors.New("uso: copysse ext show TIPO:NOMBRE [--file RUTA]")
	}
	if err == nil {
		req.Pick, err = pf.pick(pos)
	}
	if err == nil && *project != "" {
		req.Pick.Project, err = sys.RealPath(*project)
	}
	if err != nil {
		return c.optionErr("ext show", args, err)
	}
	return c.hubRun(ctx, "ext show", hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.Show(ctx, req)
		if err != nil {
			return nil, extFailure(err, req.Pick.Target)
		}
		data, ws := jsonv1.ExtShow(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtShow(res)}, nil
	})
}

// cmdExtRm mueve extensiones a la papelera.
func (c *cli) cmdExtRm(ctx context.Context, args []string) error {
	fs := c.newFlags("ext rm")
	req := app.ExtRemoveRequest{}
	fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se movería sin tocar nada")
	pf := addPick(fs)
	hf := addConfirmJSON(fs)
	pos, err := parse(fs, args)
	if err == nil && len(pos) == 0 {
		err = errors.New("uso: copysse ext rm TIPO:NOMBRE...")
	}
	if err == nil {
		req.Pick, err = pf.pick(pos)
	}
	if err != nil {
		return c.optionErr("ext rm", args, err)
	}
	return c.hubRun(ctx, "ext rm", hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.Remove(ctx, req, g)
		if err != nil {
			return nil, extFailure(err, req.Pick.Target)
		}
		data, ws := jsonv1.ExtRemove(res)
		return &hubOutput{data: data, warnings: ws, lines: present.ExtRemoveResult(res)}, nil
	})
}

// cmdExtTrash es ext trash list|restore|empty.
func (c *cli) cmdExtTrash(ctx context.Context, args []string) error {
	switch {
	case len(args) == 0:
		return c.optionErr("ext trash", args, errors.New("falta la acción: list, restore o empty"))
	case isHelp(args[0]):
		fmt.Fprint(c.out, extUsageText())
		return nil
	case args[0] == "list" || args[0] == "ls":
		return c.extTrashList(ctx, args[1:])
	case args[0] == "restore":
		return c.extTrashRestore(ctx, args[1:])
	case args[0] == "empty":
		return c.extTrashEmpty(ctx, args[1:])
	}
	return c.optionErr("ext trash", args, fmt.Errorf("acción desconocida: ext trash %s (list, restore o empty)", args[0]))
}

func (c *cli) extTrashList(ctx context.Context, args []string) error {
	const name = "ext trash list"
	fs := c.newFlags(name)
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, name)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		ts, ws, err := e.skills.TrashList(ctx)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ExtTrashList(ts), warnings: jsonv1.Warnings(ws), lines: present.ExtTrashTable(ts, ws)}, nil
	})
}

func (c *cli) extTrashRestore(ctx context.Context, args []string) error {
	const name = "ext trash restore"
	fs := c.newFlags(name)
	hf := addJSON(fs)
	ids, err := parse(fs, args)
	if err == nil && len(ids) == 0 {
		err = errors.New("uso: copysse ext trash restore ID...")
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		ts, err := e.skills.TrashRestore(ctx, ids)
		if err != nil {
			if !hf.json {
				printLines(c.out, present.ExtRestoreResult(ts))
			}
			return nil, err
		}
		return &hubOutput{data: jsonv1.ExtRestored(ts), lines: present.ExtRestoreResult(ts)}, nil
	})
}

func (c *cli) extTrashEmpty(ctx context.Context, args []string) error {
	const name = "ext trash empty"
	fs := c.newFlags(name)
	req := app.ExtTrashEmptyRequest{}
	older := fs.String("older-than", "", "solo lo que lleva más tiempo en la papelera (por ejemplo 7d)")
	fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se borraría sin borrar nada")
	hf := addConfirmJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, name)
	}
	if err == nil && *older != "" {
		req.OlderThan, err = domain.ParseAge(*older)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, g *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.skills.TrashEmpty(ctx, req, g)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ExtTrashEmpty(res), lines: present.ExtTrashEmptyResult(res)}, nil
	})
}

// cmdExtFav es ext fav add|rm|ls.
func (c *cli) cmdExtFav(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, extUsageText())
		return nil
	}
	act := args[0]
	if act == "list" {
		act = "ls"
	}
	if act != "add" && act != "rm" && act != "ls" {
		return c.optionErr("ext fav", args, fmt.Errorf("acción desconocida: ext fav %s (add, rm o ls)", act))
	}
	name := "ext fav " + act
	fs := c.newFlags(name)
	hf := addJSON(fs)
	pos, err := parse(fs, args[1:])
	if err == nil && (act == "ls") != (len(pos) == 0) {
		err = errors.New("uso: copysse ext fav add|rm TIPO:NOMBRE... | ls")
	}
	var refs []domain.ExtRef
	if err == nil {
		refs, err = parseExtRefs(pos)
	}
	if err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		out, err := editFavorites(ctx, e.skills, act, refs)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.ExtFavorites(out), lines: present.ExtFavorites(out)}, nil
	})
}

func editFavorites(ctx context.Context, s *app.Skills, act string, refs []domain.ExtRef) ([]domain.ExtRef, error) {
	switch act {
	case "add":
		return s.FavoriteAdd(ctx, refs)
	case "rm":
		return s.FavoriteRemove(ctx, refs)
	}
	return s.FavoriteList(ctx)
}

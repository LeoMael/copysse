package main

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdExtList muestra el inventario de extensiones de una cuenta.
func (c *cli) cmdExtList(ctx context.Context, args []string) error {
	fs := c.newFlags("ext list")
	kinds := fs.String("kind", "", kindFlagHelp)
	project := fs.String("project", "", "carpeta de un proyecto cuyas extensiones (.claude/skills…) también se listan")
	allInfo := fs.Bool("all-info", false, "incluir lo que solo se muestra y no se copia (skills de plugins, de la nube…)")
	tf := addTarget(fs, accountHelp)
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, "ext list")
	}
	var tg app.Target
	if err == nil {
		tg, err = tf.target()
	}
	q := app.ExtQuery{IncludeInfoOnly: *allInfo}
	if err == nil {
		q.Kinds, err = parseKinds(*kinds)
	}
	if err == nil && *project != "" {
		q.Project, err = sys.RealPath(*project)
	}
	if err != nil {
		return c.optionErr("ext list", args, err)
	}
	return c.extList(ctx, hf, tg, q)
}

// extList lista la cuenta, como tabla o como JSON (con las favoritas).
func (c *cli) extList(ctx context.Context, hf *hubFlags, tg app.Target, q app.ExtQuery) error {
	x, err := c.extEnv(ctx, wireOpts{quiet: hf.json})
	if err != nil {
		return c.extFail("ext list", hf, err)
	}
	list, err := x.svc.List(ctx, tg, q)
	if err != nil {
		return c.extFail("ext list", hf, extFailure(err, tg))
	}
	if !hf.json {
		printLines(c.out, present.ExtTable(list))
		return nil
	}
	var favs []domain.ExtRef
	if x.skills != nil {
		if favs, err = x.skills.FavoriteList(ctx); err != nil {
			return c.extFail("ext list", hf, err)
		}
	}
	data, warns := jsonv1.ExtList(list, favs)
	return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: "ext list", Data: data, Warnings: warns})
}

package main

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
)

// cmdExtList muestra el inventario de extensiones de una cuenta.
func (c *cli) cmdExtList(ctx context.Context, args []string) error {
	fs := c.newFlags("ext list")
	kinds := fs.String("kind", "", kindFlagHelp)
	project := fs.String("project", "", "carpeta de un proyecto cuyas extensiones (.claude/skills…) también se listan")
	allInfo := fs.Bool("all-info", false, "incluir lo que solo se muestra y no se copia (skills de plugins, de la nube…)")
	tf := addTarget(fs, accountHelp)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := noPositional(pos, "ext list"); err != nil {
		return err
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	q := app.ExtQuery{IncludeInfoOnly: *allInfo}
	if q.Kinds, err = parseKinds(*kinds); err != nil {
		return err
	}
	if *project != "" {
		if q.Project, err = sys.RealPath(*project); err != nil {
			return err
		}
	}
	x, err := c.extEnv(ctx, wireOpts{})
	if err != nil {
		return err
	}
	list, err := x.svc.List(ctx, tg, q)
	if err != nil {
		return extFailure(err, tg)
	}
	printLines(c.out, present.ExtTable(list))
	return nil
}

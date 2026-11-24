package main

import (
	"context"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/present"
)

// cmdExtCopy pasa extensiones de una cuenta a otra (de la misma herramienta
// o de otra distinta).
func (c *cli) cmdExtCopy(ctx context.Context, args []string) error {
	fs := c.newFlags("ext copy")
	from := fs.String("from", "", "cuenta de origen: HERRAMIENTA[:CUENTA]")
	to := fs.String("to", "", "cuenta de destino: HERRAMIENTA[:CUENTA]")
	sel := addSelection(fs, true)
	inst := addInstall(fs)
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := noPositional(pos, "ext copy"); err != nil {
		return err
	}
	req := app.ExtTransferRequest{Install: inst.request(), DryRun: inst.dryRun}
	if req.From, err = parseEnd("--from", *from); err != nil {
		return err
	}
	if req.To, err = parseEnd("--to", *to); err != nil {
		return err
	}
	if req.Select, err = sel.selection(true); err != nil {
		return err
	}
	x, err := c.extEnv(ctx, wireOpts{})
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := x.svc.Transfer(ctx, req, conf)
	return c.finishInstall(ctx, conf, res, err, func(err error) error { return extFailure(err, req.From) })
}

// finishInstall muestra el resultado de instalar (copy e import) y traduce
// el error. Un fallo a mitad explica qué quedó hecho y dónde está el respaldo.
func (c *cli) finishInstall(ctx context.Context, conf *cliConfirmer, res *app.ExtTransferResult, err error, hint func(error) error) error {
	if err != nil {
		if res != nil {
			printLines(c.out, present.ExtInstallResult(res, err))
			return fmt.Errorf("la instalación no terminó: %w", err)
		}
		return c.extCanceled(conf, hint(err))
	}
	printLines(c.out, present.ExtInstallResult(res, nil))
	c.noteInterrupted(ctx, "la instalación")
	return nil
}

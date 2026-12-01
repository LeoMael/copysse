package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// cmdExtCopy pasa extensiones de una cuenta a otra (de la misma herramienta
// o de otra distinta).
func (c *cli) cmdExtCopy(ctx context.Context, args []string) error {
	fs := c.newFlags("ext copy")
	from := fs.String("from", "", "cuenta de origen: HERRAMIENTA[:CUENTA]")
	to := fs.String("to", "", "cuenta de destino: HERRAMIENTA[:CUENTA]")
	sel := addSelection(fs, true)
	inst := addInstall(fs)
	hf := addConfirmJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, extCopyCmd)
	}
	req := app.ExtTransferRequest{Install: inst.request(), DryRun: inst.dryRun}
	if err == nil {
		req.From, err = parseEnd("--from", *from)
	}
	if err == nil {
		req.To, err = parseEnd("--to", *to)
	}
	if err == nil {
		req.Select, err = sel.selection(true)
	}
	if err != nil {
		return c.optionErr(extCopyCmd, args, err)
	}
	x, err := c.extEnv(ctx, wireOpts{quiet: hf.json})
	if err != nil {
		return c.extFail(extCopyCmd, hf, err)
	}
	conf := c.confirmer(false)
	res, err := x.svc.Transfer(ctx, req, extConfirmer(hf, conf))
	return c.finishInstall(ctx, extCopyCmd, hf, conf, res, err, func(err error) error { return extFailure(err, req.From) })
}

// extCopyCmd es el nombre de ext copy en --json.
const extCopyCmd = "ext copy"

// extConfirmer son las reglas de las órdenes del servidor (código 3): -y solo
// acepta las confirmaciones normales. Las de peligro van con --accept o se
// contestan en una terminal de verdad; nunca las contesta una tubería.
func extConfirmer(hf *hubFlags, conf *cliConfirmer) app.Confirmer {
	if hf.json {
		return app.NewConfirmGate(hf.yes, hf.accepts(), nil)
	}
	g := app.NewConfirmGate(hf.yes, hf.accepts(), conf)
	if sys.IsTerminal(conf.input()) {
		g.AskDanger()
	}
	return g
}

// extFail es un fallo de una orden de ext: con --json, un sobre de error; un uso
// incorrecto, con su código.
func (c *cli) extFail(name string, hf *hubFlags, err error) error {
	if hf.json || errors.Is(err, app.ErrUsage) {
		return c.hubFail(name, hf, err)
	}
	return err
}

// finishInstall muestra el resultado de instalar (copy e import) y traduce
// el error. Un fallo a mitad explica qué quedó hecho y dónde está el respaldo.
func (c *cli) finishInstall(ctx context.Context, name string, hf *hubFlags, conf *cliConfirmer, res *app.ExtTransferResult, err error,
	hint func(error) error) error {
	switch {
	case err != nil && hf.json:
		return c.hubFail(name, hf, hint(err))
	case err != nil && res != nil:
		printLines(c.out, present.ExtInstallResult(res, err))
		return fmt.Errorf("la instalación no terminó: %w", err)
	case err != nil:
		return c.extStopped(name, hf, conf, hint(err))
	case hf.json:
		data, warns := jsonv1.ExtInstall(res)
		return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: name, Data: data, Warnings: warns})
	}
	printLines(c.out, present.ExtInstallResult(res, nil))
	c.noteInterrupted(ctx, "la instalación")
	return nil
}

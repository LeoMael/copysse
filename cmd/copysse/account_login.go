package main

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// addMany es `account add --count N`: las N siguientes cuentas numeradas
// con una sola confirmación.
func (c *cli) addMany(ctx context.Context, e *env, tool domain.ToolID, n int, conf *cliConfirmer) error {
	res, err := e.accounts.AddMany(ctx, tool, n, conf)
	printLines(c.out, present.AddManyResult(res))
	if err != nil {
		return conf.canceled(err)
	}
	if f := res.Failed(); f > 0 {
		return errors.New("no se pudieron crear todas las cuentas")
	}
	c.noteInterrupted(ctx, "la creación de las cuentas")
	return nil
}

// cmdAccountLogin es `account login [NOMBRE]`: inicia la sesión normal de
// la herramienta en la cuenta (sin llave), mostrando la URL y pidiendo el
// código como `auth token setup --auto`.
func (c *cli) cmdAccountLogin(ctx context.Context, args []string) error {
	fs := c.newFlags("account login")
	tf := addTarget(fs, "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return errors.New("indica una sola cuenta: copysse account login [NOMBRE]")
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		tg.Account = pos[0]
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	acc, err := e.resolver.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return err
	}
	if !e.prompt.IsTerminal() {
		return errors.New("account login necesita una terminal interactiva")
	}
	printLines(c.out, present.AccountLoginIntro(acc))
	res, err := e.accounts.Login(ctx, tg, &cliTokenUI{out: c.out, prompt: e.prompt})
	printLines(c.out, present.AccountLoginResult(res))
	if errors.Is(err, app.ErrFallback) {
		printLines(c.out, present.LoginFallback(acc))
	}
	return err
}

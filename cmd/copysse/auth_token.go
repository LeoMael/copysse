package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// tokenFlags lee -t/--tool y --account de auth token setup/install.
func (c *cli) tokenFlags(name string, args []string) (*targetFlags, error) {
	fs := c.newFlags(name)
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	_, err := parse(fs, args)
	return tf, err
}

func (c *cli) cmdAuthTokenSetup(ctx context.Context, args []string) error {
	fs := c.newFlags("auth token setup")
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	auto := fs.Bool("auto", false, "EXPERIMENTAL: copysse ejecuta el generador sin mostrarlo y guarda la llave sin que la veas")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	ts, err := e.auth.TokenTarget(ctx, tg)
	if err != nil {
		return err
	}
	if !e.prompt.IsTerminal() {
		return errors.New("auth token setup necesita una terminal interactiva; si ya tienes el token, usa copysse auth token install")
	}
	if *auto {
		return c.autoTokenSetup(ctx, e, tg, ts)
	}
	printLines(c.out, present.TokenSetupIntro(ts))
	if err := e.auth.GenerateToken(ctx, tg); err != nil {
		return err
	}
	fmt.Fprintln(c.out)
	token, err := e.prompt.ReadHidden("Pega aquí el token que mostró la herramienta (no se verá al escribir): ")
	if err != nil {
		return err
	}
	if err := c.installToken(ctx, e, tg, token); err != nil {
		return err
	}
	fmt.Fprintln(c.out, "\nConsejo: el token quedó a la vista en la terminal; bórrala (clear) o cierra la pestaña.")
	printLines(c.out, present.TokenNextSteps(ts.Account, false))
	return nil
}

func (c *cli) cmdAuthTokenInstall(ctx context.Context, args []string) error {
	tf, err := c.tokenFlags("auth token install", args)
	if err != nil {
		return err
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	// La cuenta se comprueba antes de pedir el token.
	acc, err := e.resolver.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return err
	}
	if e.prompt.IsTerminal() {
		printLines(c.out, present.TokenInstallIntro(acc))
	}
	token, err := e.prompt.ReadHidden("Pega el token (no se verá al escribir): ")
	if err != nil {
		return err
	}
	if err := c.installToken(ctx, e, tg, token); err != nil {
		return err
	}
	printLines(c.out, present.TokenNextSteps(acc, false))
	return nil
}

// installToken guarda el token, muestra el resultado (también si la
// herramienta lo rechaza: quedó guardado) y devuelve el error.
func (c *cli) installToken(ctx context.Context, e *env, tg app.Target, token string) error {
	res, err := e.auth.InstallToken(ctx, tg, token)
	printLines(c.out, present.AuthInstallResult(res))
	if err == nil {
		c.offerUserEnv(ctx, e, tg, res)
	}
	return err
}

// offerUserEnv pregunta, en una terminal y si conviene (la principal en
// Windows), si usar la llave en todo el sistema. Un "no" no es un fallo.
func (c *cli) offerUserEnv(ctx context.Context, e *env, tg app.Target, res *app.AuthInstallResult) {
	if res == nil || !res.UserEnvOffer || !e.prompt.IsTerminal() {
		return
	}
	r, err := e.auth.TokenUserEnv(ctx, tg, c.confirmer(false))
	if err != nil {
		return
	}
	printLines(c.out, present.UserEnvResult(r))
}

// installNextSteps son los siguientes pasos tras recibir un secreto.
func installNextSteps(res *app.AuthInstallResult) present.Lines {
	if res == nil || res.Result == nil || res.Result.Mode != domain.AuthToken {
		return nil
	}
	return present.TokenNextSteps(res.Preview.Account, true)
}

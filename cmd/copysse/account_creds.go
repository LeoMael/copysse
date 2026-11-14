package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

func (c *cli) cmdAccountCreds(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("falta la acción: account creds list, switch o logout")
	}
	switch args[0] {
	case "list", "ls":
		return c.credsRun(ctx, args[1:], "account creds list", 0, (*cli).credsList)
	case "switch", "use":
		return c.credsRun(ctx, args[1:], "account creds switch", 2, (*cli).credsSwitch)
	case "logout":
		return c.credsRun(ctx, args[1:], "account creds logout", 2, (*cli).credsLogout)
	}
	return fmt.Errorf("acción desconocida: account creds %s", args[0])
}

// credsAction ejecuta una acción sobre las credenciales nativas.
type credsAction func(c *cli, ctx context.Context, e *env, tg app.Target, pos []string, conf *cliConfirmer) error

// credsRun lee las opciones comunes (-t, --account, -y) y ejecuta act con
// exactamente nargs argumentos (PROVEEDOR CREDENCIAL).
func (c *cli) credsRun(ctx context.Context, args []string, name string, nargs int, act credsAction) error {
	fs := c.newFlags(name)
	tf := addTargetOptional(fs, accountHelp)
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != nargs {
		return fmt.Errorf("uso: copysse %s%s [-t HERRAMIENTA] [--account A]", name, map[int]string{2: " PROVEEDOR CREDENCIAL"}[nargs])
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	if tg.Tool == "" {
		if tg.Tool, err = credentialTool(e); err != nil {
			return err
		}
	}
	conf := c.confirmer(*yes)
	return conf.canceled(act(c, ctx, e, tg, pos, conf))
}

// credentialTool es la primera herramienta con credenciales nativas.
func credentialTool(e *env) (domain.ToolID, error) {
	ts := e.tools.WithCredentials()
	if len(ts) == 0 {
		return "", errors.New("ninguna herramienta tiene credenciales nativas")
	}
	return ts[0].ID(), nil
}

func (c *cli) credsList(ctx context.Context, e *env, tg app.Target, _ []string, _ *cliConfirmer) error {
	l, err := e.creds.List(ctx, tg)
	if err != nil {
		return err
	}
	printLines(c.out, present.CredentialsTable(l))
	return nil
}

func (c *cli) credsSwitch(ctx context.Context, e *env, tg app.Target, pos []string, _ *cliConfirmer) error {
	if err := e.creds.Switch(ctx, tg, pos[0], pos[1]); err != nil {
		return err
	}
	printLines(c.out, present.CredentialDone("Activada", pos[0], pos[1]))
	return nil
}

func (c *cli) credsLogout(ctx context.Context, e *env, tg app.Target, pos []string, conf *cliConfirmer) error {
	if err := e.creds.Logout(ctx, tg, pos[0], pos[1], conf); err != nil {
		return err
	}
	printLines(c.out, present.CredentialDone("Sesión cerrada en", pos[0], pos[1]))
	return nil
}

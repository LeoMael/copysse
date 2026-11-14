package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

func (c *cli) cmdAccount(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("falta la acción: add, list, remove, use o creds")
	}
	switch args[0] {
	case "add":
		return c.cmdAccountAdd(ctx, args[1:])
	case "list", "ls":
		return c.cmdAccountList(ctx, args[1:])
	case "remove", "rm":
		return c.cmdAccountRemove(ctx, args[1:])
	case "use":
		return c.cmdAccountUse(ctx, args[1:])
	case "creds":
		return c.cmdAccountCreds(ctx, args[1:])
	}
	return fmt.Errorf("acción desconocida: account %s", args[0])
}

// parseCopy interpreta --copy: "" = lo que la herramienta copia por
// defecto; "none" o "nada" = nada; si no, la lista separada por comas (la
// valida el AccountProvisioner de la herramienta).
func parseCopy(s string, req *app.AddAccountRequest) {
	s = strings.TrimSpace(s)
	switch s {
	case "":
		req.CopyDefaults = true
		return
	case "none", "nada":
		return
	}
	for _, k := range strings.Split(s, ",") {
		if k = strings.TrimSpace(k); k != "" {
			req.Copy = append(req.Copy, k)
		}
	}
}

func (c *cli) addFlags(args []string) (app.AddAccountRequest, bool, error) {
	fs := c.newFlags("account add")
	tf := addTarget(fs, "")
	req := app.AddAccountRequest{}
	fs.StringVar(&req.Command, "command", "", "nombre de la función de shell (por defecto <herramienta>-NOMBRE; sin NOMBRE, <herramienta>N)")
	copyList := fs.String("copy", "", copyHelp())
	fs.StringVar(&req.From, "from", domain.DefaultAccount, "cuenta de la que copiar la configuración")
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return req, false, err
	}
	switch len(pos) {
	case 0: // la siguiente de la numeración (2, 3…: claude2, claude3…)
	case 1:
		req.Name = pos[0]
	default:
		return req, false, errors.New("indica como mucho un nombre de cuenta: copysse account add [NOMBRE]")
	}
	parseCopy(*copyList, &req)
	tg, err := tf.target()
	req.Tool = tg.Tool
	return req, *yes, err
}

// cmdAccountAdd crea una cuenta. Ctrl-C en la confirmación cancela sin
// crear nada; una vez confirmada, la app termina la copia (o la deshace) y
// nunca deja carpetas de staging ni una cuenta a medias.
func (c *cli) cmdAccountAdd(ctx context.Context, args []string) error {
	req, yes, err := c.addFlags(args)
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	conf := c.confirmer(yes)
	res, err := e.accounts.Add(ctx, req, conf)
	if err != nil {
		printLines(c.out, present.AddAccountFailure(res))
		return conf.canceled(err)
	}
	printLines(c.out, present.AddAccountResult(res))
	c.noteInterrupted(ctx, "la creación de la cuenta")
	return nil
}

func (c *cli) cmdAccountList(ctx context.Context, args []string) error {
	fs := c.newFlags("account list")
	tf := addTargetOptional(fs, "")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	rows, err := e.overview.Overview(ctx, tg.Tool)
	if err != nil {
		return err
	}
	printLines(c.out, present.AccountsOverview(rows))
	return nil
}

func (c *cli) cmdAccountRemove(ctx context.Context, args []string) error {
	fs := c.newFlags("account remove")
	tf := addTarget(fs, "")
	logout := fs.Bool("logout", false, "cerrar la sesión de la herramienta en esa cuenta antes de quitarla")
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	name, err := onePositional(pos, "indica el nombre de la cuenta: copysse account remove NOMBRE")
	if err != nil {
		return err
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := e.accounts.Remove(ctx, app.RemoveAccountRequest{Tool: tg.Tool, Name: name, Logout: *logout}, conf)
	printLines(c.out, present.RemoveAccountResult(res))
	return conf.canceled(err)
}

func (c *cli) cmdAccountUse(ctx context.Context, args []string) error {
	fs := c.newFlags("account use")
	tf := addTarget(fs, "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return errors.New("indica una sola cuenta: copysse account use [NOMBRE]")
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
	res, err := e.accounts.Use(ctx, tg, e.shell, len(pos) == 1)
	printLines(c.out, present.UseHint(res))
	return err
}

package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

func (c *cli) cmdAccount(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("falta la acción: add, login, list, usage, remove, use o creds (mira «copysse account help»)")
	}
	if isHelp(args[0]) {
		return c.showHelp(accountUsage)
	}
	switch args[0] {
	case "add":
		return c.cmdAccountAdd(ctx, args[1:])
	case "login":
		return c.cmdAccountLogin(ctx, args[1:])
	case "list", "ls":
		return c.cmdAccountList(ctx, args[1:])
	case "usage":
		return c.cmdAccountUsage(ctx, args[1:])
	case "remove", "rm":
		return c.cmdAccountRemove(ctx, args[1:])
	case "use":
		return c.cmdAccountUse(ctx, args[1:])
	case "creds":
		return c.cmdAccountCreds(ctx, args[1:])
	}
	return fmt.Errorf("acción desconocida: account %s (mira «copysse account help»)", args[0])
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

// addFlags lee las opciones de account add; count es --count (0 = una
// cuenta).
func (c *cli) addFlags(args []string) (req app.AddAccountRequest, yes bool, count int, err error) {
	fs := c.newFlags("account add")
	n := fs.Int("count", 0, "crear las N cuentas siguientes de la numeración (con la configuración por defecto)")
	tf := addTarget(fs, "")
	fs.StringVar(&req.Command, "command", "", "nombre de la función de shell (por defecto <herramienta>-NOMBRE; sin NOMBRE, <herramienta>N)")
	copyList := fs.String("copy", "", copyHelp())
	fs.StringVar(&req.From, "from", domain.DefaultAccount, "cuenta de la que copiar la configuración")
	y := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return req, false, 0, err
	}
	switch {
	case len(pos) > 1:
		return req, false, 0, errors.New("indica como mucho un nombre de cuenta: copysse account add [NOMBRE]")
	case *n != 0 && (len(pos) > 0 || req.Command != ""):
		return req, false, 0, errors.New("--count crea cuentas numeradas: no admite NOMBRE ni --command")
	case len(pos) == 1:
		req.Name = pos[0]
	}
	parseCopy(*copyList, &req)
	tg, err := tf.target()
	req.Tool = tg.Tool
	return req, *y, *n, err
}

// cmdAccountAdd crea una cuenta. Ctrl-C en la confirmación cancela sin
// crear nada; una vez confirmada, la app termina la copia (o la deshace) y
// nunca deja carpetas de staging ni una cuenta a medias.
func (c *cli) cmdAccountAdd(ctx context.Context, args []string) error {
	req, yes, count, err := c.addFlags(args)
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	conf := c.confirmer(yes)
	if count != 0 {
		return c.addMany(ctx, e, req.Tool, count, conf)
	}
	res, err := e.accounts.Add(ctx, req, conf)
	if err != nil {
		printLines(c.out, present.AddAccountFailure(res))
		return conf.canceled(err)
	}
	printLines(c.out, present.AddAccountResult(res))
	c.noteInterrupted(ctx, "la creación de la cuenta")
	return nil
}

// accountListCmd es el nombre de account list en --json.
const accountListCmd = "account ls"

func (c *cli) cmdAccountList(ctx context.Context, args []string) error {
	fs := c.newFlags("account list")
	tf := addTargetOptional(fs, "")
	hf := addJSON(fs)
	if _, err := parse(fs, args); err != nil {
		return c.optionErr(accountListCmd, args, err)
	}
	tg, err := tf.target()
	if err != nil {
		return c.optionErr(accountListCmd, args, err)
	}
	return c.hubRun(ctx, accountListCmd, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		rows, err := e.overview.Overview(ctx, tg.Tool)
		if err != nil {
			return nil, err
		}
		return &hubOutput{data: jsonv1.AccountList(rows), lines: present.AccountsOverview(rows)}, nil
	})
}

// accountUsageCmd es el nombre de account usage en --json.
const accountUsageCmd = "account usage"

// cmdAccountUsage enseña los límites de uso de cada cuenta: lo que cada
// herramienta dejó en disco o, con --live, lo que digan sus servidores ahora.
func (c *cli) cmdAccountUsage(ctx context.Context, args []string) error {
	fs := c.newFlags("account usage")
	tf := addTargetOptional(fs, "")
	live := fs.Bool("live", false, "preguntar en vivo lo que queda de verdad (Claude, Codex, Antigravity) en vez de lo último apuntado; usa la sesión de cada cuenta, sin gastar turnos")
	hf := addJSON(fs)
	if _, err := parse(fs, args); err != nil {
		return c.optionErr(accountUsageCmd, args, err)
	}
	tg, err := tf.target()
	if err != nil {
		return c.optionErr(accountUsageCmd, args, err)
	}
	return c.hubRun(ctx, accountUsageCmd, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		rows, err := e.overview.Usage(ctx, tg.Tool)
		if err != nil {
			return nil, err
		}
		if *live {
			e.overview.ProbeRows(ctx, rows)
		}
		now := time.Now()
		return &hubOutput{data: jsonv1.AccountUsageList(rows, now), lines: present.AccountsUsage(rows, now)}, nil
	})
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

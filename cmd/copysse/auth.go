package main

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/present"
)

const authUsage = `copysse auth — llevar el inicio de sesión de {{AUTHTOOLS}} a otro equipo

Uso:
  copysse auth token setup   [--account A] [--auto]
                                             genera un token de larga duración con la herramienta y lo guarda
                                             (--auto, EXPERIMENTAL: sin ver la salida de la herramienta; abre
                                             el navegador, pide el código si hace falta y guarda la llave oculta)
  copysse auth token install [--account A]   guarda un token ya generado (se pega oculto o llega por stdin)
  copysse auth export [--mode creds|token] [--account A] [-o ARCHIVO] [-y]
                                             archivo cifrado con frase de paso (age). Por defecto
                                             --mode creds: Copiar mi sesión, sin navegador;
                                             --mode token: la llave de acceso, solo si la pides
  copysse auth import ARCHIVO|- [--account A] [-y]
                                             sin --account: la cuenta de origen, si existe aquí.
                                             Si ya tiene sesión, elige: reemplazar cualquiera de las cuentas,
                                             agregar una nueva (HERRAMIENTA2…) o cancelar (-y: la recomendada)
  copysse auth send HOST [--mode creds|token] [--account A] [--remote-account B]
                         [--remote-bin copysse] [-y]
                                             por ssh; el secreto viaja por stdin, nunca en argv
                                             (por defecto también --mode creds: Copiar mi sesión)
  copysse auth status [--account A | --all] [--live]
                                             --live: además, lo comprueba de verdad contra el servidor
                                             (envía un mensaje corto: gasta un poco de tu cuota)
  copysse auth forget [--account A] [-y]     borra el token guardado
  copysse auth revoke-help [--account A]     cómo cerrar sesión y qué no se puede revocar

Todas aceptan -t/--tool {{AUTHTOOLS}} (al importar, la herramienta
sale del archivo). {{CREDSONLY}}
{{MODES}}`

// authCommands son las acciones de `copysse auth`.
var authCommands = map[string]command{
	"token":   (*cli).cmdAuthToken,
	"setup":   (*cli).cmdAuthTokenSetup, // atajo documentado en el diseño (copysse auth setup)
	"export":  (*cli).cmdAuthExport,
	"import":  (*cli).cmdAuthImport,
	"send":    (*cli).cmdAuthSend,
	"receive": (*cli).cmdAuthReceive,
	"status":  (*cli).cmdAuthStatus,
	"forget":  (*cli).cmdAuthForget,
	// revoke-help: la guía la da cada herramienta (app.RevokeGuider).
	"revoke-help": (*cli).cmdAuthRevokeHelp,
}

// cmdAuth implementa "copysse auth ...".
func (c *cli) cmdAuth(ctx context.Context, args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		fmt.Fprint(c.out, authUsageText())
		return nil
	}
	cmd, ok := authCommands[args[0]]
	if !ok {
		return fmt.Errorf("acción desconocida: auth %s (mira `copysse auth help`)", args[0])
	}
	return cmd(c, ctx, args[1:])
}

func (c *cli) cmdAuthToken(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("falta la acción: auth token setup o auth token install")
	}
	switch args[0] {
	case "setup":
		return c.cmdAuthTokenSetup(ctx, args[1:])
	case "install":
		return c.cmdAuthTokenInstall(ctx, args[1:])
	}
	return fmt.Errorf("acción desconocida: auth token %s", args[0])
}

func (c *cli) cmdAuthStatus(ctx context.Context, args []string) error {
	fs := c.newFlags("auth status")
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	all := fs.Bool("all", false, "todas las cuentas de la herramienta")
	live := fs.Bool("live", false, "comprobar también contra el servidor (gasta un poco de tu cuota)")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if *all && tf.account != "" {
		return errors.New("usa --account o --all, no ambos")
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	rows, err := e.auth.Status(ctx, tg, *all)
	if err != nil {
		return err
	}
	printLines(c.out, present.AuthStatusTable(rows))
	if *live {
		return c.liveCheck(ctx, e, rows)
	}
	return nil
}

// liveCheck comprueba contra el servidor cada cuenta de rows (solo con
// --live: gasta un poco de cuota).
func (c *cli) liveCheck(ctx context.Context, e *env, rows []app.AccountAuth) error {
	var errs []error
	for _, r := range rows {
		fmt.Fprintln(c.out)
		printLines(c.out, present.LiveCheckIntro(r.Account))
		res, err := e.auth.ProbeLive(ctx, app.Target{Tool: r.Account.Tool, Account: r.Account.Name})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		printLines(c.out, present.LiveCheck(res))
		if res.Probe.Outcome != app.LiveOK {
			errs = append(errs, fmt.Errorf("la sesión de %s no se pudo confirmar", r.Account.Name))
		}
	}
	return errors.Join(errs...)
}

func (c *cli) cmdAuthForget(ctx context.Context, args []string) error {
	fs := c.newFlags("auth forget")
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	yes := addYes(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := e.auth.Forget(ctx, tg, conf)
	if err != nil && res == nil {
		return conf.canceled(err)
	}
	printLines(c.out, present.ForgetResult(res))
	return err
}

// authTarget lee -t/--tool y --account y construye el grafo.
func (c *cli) authTarget(ctx context.Context, tf *targetFlags) (app.Target, *env, error) {
	tg, err := tf.target()
	if err != nil {
		return tg, nil, err
	}
	e, err := c.wire(ctx, wireOpts{})
	return tg, e, err
}

// cmdAuthRevokeHelp muestra cómo cerrar sesión y revocar en la herramienta
// de -t (por defecto domain.DefaultTool).
func (c *cli) cmdAuthRevokeHelp(ctx context.Context, args []string) error {
	fs := c.newFlags("auth revoke-help")
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	guide, err := e.auth.RevokeGuide(ctx, tg)
	if err != nil {
		return err
	}
	fmt.Fprint(c.out, guide)
	return nil
}

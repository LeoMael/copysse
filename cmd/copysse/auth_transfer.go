package main

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
)

// modeFlagHelp es la ayuda de --mode en `auth export` y `auth send`: por
// defecto creds (Copiar mi sesión, sin navegador; lo admiten todas las
// herramientas con inicio de sesión) y token solo si se pide.
const modeFlagHelp = "creds = Copiar mi sesión (sin navegador) o token = llave de acceso (solo si la pides)"

func (c *cli) cmdAuthExport(ctx context.Context, args []string) error {
	fs := c.newFlags("auth export")
	mode := fs.String("mode", string(domain.AuthCreds), modeFlagHelp)
	tf := addTarget(fs, "cuenta (por defecto la principal)")
	output := fs.String("o", "", "archivo de salida (por defecto cuenta-<herramienta>-<cuenta>-<fecha>.copysse-auth)")
	yes := addYes(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := e.auth.Export(ctx, tg, domain.AuthMode(*mode), *output, conf)
	if err != nil {
		return conf.canceled(err)
	}
	printLines(c.out, present.AuthExportResult(res))
	return nil
}

func (c *cli) cmdAuthSend(ctx context.Context, args []string) error {
	fs := c.newFlags("auth send")
	mode := fs.String("mode", string(domain.AuthCreds), modeFlagHelp)
	tf := addTarget(fs, "cuenta de este equipo (por defecto la principal)")
	r := app.Remote{}
	fs.StringVar(&r.Account, "remote-account", "", "cuenta en el equipo remoto (por defecto la misma)")
	fs.StringVar(&r.Bin, "remote-bin", "copysse", "ruta de copysse en el equipo remoto")
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if r.Host, err = onePositional(pos, "indica el equipo de destino: copysse auth send HOST"); err != nil {
		return err
	}
	if r.Bin == "" {
		return errors.New("--remote-bin no puede estar vacío")
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := e.auth.Send(ctx, tg, domain.AuthMode(*mode), r, conf)
	if err != nil {
		return conf.canceled(err)
	}
	printLines(c.out, present.AuthExportResult(res))
	return nil
}

func (c *cli) cmdAuthImport(ctx context.Context, args []string) error {
	fs := c.newFlags("auth import")
	tf := addTargetOptional(fs, "cuenta de destino (por defecto la de origen si existe aquí)")
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	file, err := onePositional(pos, "indica un archivo .copysse-auth (o - para leerlo de stdin)")
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	if file == "-" && !*yes {
		// stdin ya trae el archivo: la confirmación se lee de la terminal.
		tty, err := secret.OpenTTY()
		if err != nil {
			return err
		}
		defer tty.Close()
		conf.in = tty
	}
	tg, e, err := c.authTarget(ctx, tf)
	if err != nil {
		return err
	}
	res, err := e.auth.Import(ctx, file, tg, conf)
	printLines(c.out, present.AuthInstallResult(res))
	if err != nil {
		return conf.canceled(err)
	}
	printLines(c.out, installNextSteps(res))
	if file != "-" {
		c.offerDelete(ctx, e, file)
	}
	return nil
}

// offerDelete ofrece borrar el archivo importado (solo con terminal; -y no
// lo acepta por ti).
func (c *cli) offerDelete(ctx context.Context, e *env, file string) {
	if !e.prompt.IsTerminal() {
		printLines(c.out, present.RemindDelete(file, false))
		return
	}
	deleted, err := e.auth.RemoveFile(ctx, file, &cliConfirmer{out: c.out, in: c.promptIn})
	if err != nil {
		printLines(c.out, present.Lines{present.ErrorLine(err)})
	}
	printLines(c.out, present.RemindDelete(file, deleted))
}

// cmdAuthReceive es el extremo remoto de `auth send`: lee la carga de stdin y
// la instala sin preguntar (quien la envió ya confirmó). La herramienta sale
// de la carga. No sale en la ayuda.
func (c *cli) cmdAuthReceive(ctx context.Context, args []string) error {
	fs := c.newFlags("auth receive")
	account := fs.String("account", "", "cuenta de destino (por defecto la de origen si existe aquí)")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	res, err := e.auth.Receive(ctx, app.Target{Account: *account})
	printLines(c.out, present.AuthPreview(receivedPreview(res)))
	printLines(c.out, present.AuthInstallResult(res))
	if err != nil {
		return err
	}
	printLines(c.out, installNextSteps(res))
	return nil
}

// receivedPreview es lo recibido (sin confirmación, pero se muestra igual).
func receivedPreview(res *app.AuthInstallResult) *app.AuthPreview {
	if res == nil {
		return nil
	}
	return res.Preview
}

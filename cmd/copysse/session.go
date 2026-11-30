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

func (c *cli) cmdSession(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("falta la acción: list, export o import (mira «copysse session help»)")
	}
	if isHelp(args[0]) {
		return c.showHelp(sessionUsage)
	}
	switch args[0] {
	case "list":
		return c.cmdSessionList(ctx, args[1:])
	case "export":
		return c.cmdSessionExport(ctx, args[1:])
	case "import":
		return c.cmdSessionImport(ctx, args[1:])
	}
	return fmt.Errorf("acción desconocida: session %s (mira «copysse session help»)", args[0])
}

func (c *cli) cmdSessionList(ctx context.Context, args []string) error {
	fs := c.newFlags("session list")
	project := fs.String("project", ".", "carpeta del proyecto")
	all := fs.Bool("all", false, "todas las sesiones de todos los proyectos")
	tf := addTarget(fs, accountHelp)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	q := app.SessionQuery{All: *all}
	if !*all {
		if q.Cwd, err = sys.RealPath(*project); err != nil {
			return err
		}
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	list, err := e.sessions.ListSessions(ctx, tg, q)
	if err != nil {
		return err
	}
	if !*all {
		printLines(c.out, present.Lines{{Text: present.SessionsHeader(q.Cwd)}, {}})
	}
	printLines(c.out, present.SessionsTable(list))
	return nil
}

// exportFlags son las opciones de session export.
func (c *cli) exportFlags(args []string) (req app.ExportRequest, tg app.Target, hf *hubFlags, err error) {
	fs := c.newFlags("session export")
	fs.StringVar(&req.ProjectCwd, "project", ".", "carpeta del proyecto")
	fs.BoolVar(&req.Latest, "latest", false, "exportar la sesión más reciente del proyecto")
	fs.StringVar(&req.Output, "o", "", "archivo de salida (por defecto conversaciones-<proyecto>-<fecha>.copysse)")
	fs.BoolVar(&req.WithMemory, "with-memory", false, "incluir la memoria del proyecto")
	fs.BoolVar(&req.WithCheckpoints, "with-checkpoints", false, "incluir los checkpoints de /rewind")
	fs.BoolVar(&req.Share, "share", false, "el archivo es para otra persona: tapa lo que reconoce de tus instrucciones, la memoria y los "+
		"datos de tu cuenta, y cuenta los posibles secretos; lo que escribas, pegues o salga de comandos viaja tal cual")
	tf := addTarget(fs, accountHelp)
	hf = addConfirmJSON(fs)
	if req.IDs, err = parse(fs, args); err == nil {
		tg, err = tf.target()
	}
	return req, tg, hf, c.optionErr(exportCmd, args, err)
}

// exportCmd es el nombre de session export en --json.
const exportCmd = "session export"

func (c *cli) cmdSessionExport(ctx context.Context, args []string) error {
	req, tg, hf, err := c.exportFlags(args)
	if err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{quiet: hf.json})
	if err != nil {
		return c.hubFail(exportCmd, hf, err)
	}
	conf := c.confirmer(hf.yes)
	var ask app.Confirmer
	if !hf.json {
		ask = conf
	}
	res, err := e.sessions.ExportSessions(ctx, tg, req, app.NewConfirmGate(hf.yes, hf.accepts(), ask))
	switch {
	case err == nil && hf.json:
		data, warns := jsonv1.SessionExport(res)
		return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: exportCmd, Data: data, Warnings: warns})
	case err == nil:
		printLines(c.out, present.ExportResult(res))
		return nil
	case hf.json, errors.Is(err, app.ErrNeedsConfirmation):
		return c.hubFail(exportCmd, hf, err)
	}
	return conf.canceled(err)
}

// importFlags son las opciones de session import.
func (c *cli) importFlags(args []string) (string, *targetFlags, app.ImportRequest, bool, error) {
	fs := c.newFlags("session import")
	req := app.ImportRequest{}
	fs.StringVar(&req.DestCwd, "cwd", "", "carpeta del repo en este equipo (por defecto, la del paquete con tu $HOME)")
	fs.BoolVar(&req.WithMemory, "with-memory", false, "aplicar la memoria del proyecto que traiga el paquete")
	fs.BoolVar(&req.WithCheckpoints, "with-checkpoints", false, "aplicar los checkpoints de /rewind que traiga el paquete")
	fs.BoolVar(&req.NoRewrite, "no-rewrite", false, "no reescribir las rutas dentro de la sesión")
	fs.BoolVar(&req.Force, "force", false, "reemplazar sesiones que ya existan (con respaldo)")
	fs.BoolVar(&req.DryRun, "dry-run", false, "mostrar lo que se haría sin escribir nada")
	tf := addTargetOptional(fs, accountHelp)
	yes := addYes(fs)
	pos, err := parse(fs, args)
	if err != nil {
		return "", nil, req, false, err
	}
	path, err := onePositional(pos, "indica un archivo .copysse")
	return path, tf, req, *yes, err
}

// cmdSessionImport importa un paquete. Ctrl-C (o SIGTERM) mientras se
// descomprime o en una confirmación cancela ctx: la app para y, al volver,
// el defer borra la carpeta temporal con el contenido del paquete (main sale
// con 130). Durante la instalación la app no corta: la termina.
func (c *cli) cmdSessionImport(ctx context.Context, args []string) error {
	path, tf, req, yes, err := c.importFlags(args)
	if err != nil {
		return err
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	tmp, done, err := sys.TempWorkDir("copysse-import-")
	if err != nil {
		return err
	}
	defer func() { _ = done() }()
	e, err := c.wire(ctx, wireOpts{tempDir: tmp})
	if err != nil {
		return err
	}
	conf := c.confirmer(yes)
	res, err := e.sessions.ImportSessions(ctx, path, tg, req, conf)
	if err != nil {
		printLines(c.out, present.ImportFailure(res))
		return conf.canceled(err)
	}
	printLines(c.out, present.ImportResult(res, e.shell, nil))
	c.noteInterrupted(ctx, "la importación")
	return nil
}

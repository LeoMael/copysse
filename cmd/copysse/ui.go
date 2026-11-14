package main

import (
	"context"
	"errors"
	"os"

	"copysse/internal/infra/sys"
	"copysse/internal/present"
	"copysse/internal/ui"
)

// cmdUI abre la interfaz de terminal. Solo resuelve las opciones como el
// resto de comandos; todo lo demás lo hace internal/ui con los mismos casos
// de uso que la CLI.
func (c *cli) cmdUI(ctx context.Context, args []string) error {
	fs := c.newFlags("ui")
	project := fs.String("project", ".", "carpeta del proyecto")
	all := fs.Bool("all", false, "empezar mostrando las sesiones de todos los proyectos")
	tf := addTarget(fs, accountHelp)
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return errors.New("ui no admite argumentos sueltos")
	}
	tg, err := tf.target()
	if err != nil {
		return err
	}
	if !sys.IsTerminal(os.Stdin) || !sys.IsTerminal(os.Stdout) {
		return errors.New("copysse ui necesita una terminal interactiva (usa los subcomandos de la CLI en scripts)")
	}
	real, err := sys.RealPath(*project)
	if err != nil {
		return err
	}
	// Los avisos del registro romperían la pantalla: la TUI los muestra en
	// su pestaña de cuentas (doctor).
	e, err := c.wire(ctx, wireOpts{quiet: true})
	if err != nil {
		return err
	}
	// La TUI no valida la cuenta: un nombre mal escrito solo saldría dentro
	// de una pestaña.
	if _, err := e.resolver.Resolve(ctx, tg.Tool, tg.Account); err != nil {
		return err
	}
	d := ui.Deps{Sessions: e.sessions, Accounts: e.resolver, Credentials: e.creds, Auth: e.auth, Tools: e.tools,
		Doctor: func(ctx context.Context) present.Lines { return doctorLines(ctx, e) }}
	return ui.Run(ctx, d, ui.Options{Tool: tg.Tool, Account: tg.Account, Project: real, All: *all})
}

// doctorLines es el informe de doctor para la TUI (un fallo, como una línea).
func doctorLines(ctx context.Context, e *env) present.Lines {
	lines, _, err := e.runDoctor(ctx, "")
	if err != nil {
		return present.Lines{present.Check(present.KindError, err.Error())}
	}
	return lines
}

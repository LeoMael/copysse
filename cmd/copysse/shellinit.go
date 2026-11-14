package main

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

func (c *cli) cmdShellInit(ctx context.Context, args []string) error {
	fs := c.newFlags("shell-init")
	req := app.ShellInitRequest{}
	fs.BoolVar(&req.Install, "install", false, "añadir la línea que carga las funciones a tu ~/.zshrc, ~/.bashrc o perfil de PowerShell")
	fs.StringVar(&req.RC, "rc", "", "archivo de arranque del shell (por defecto según $SHELL)")
	_ = fs.String("shell", "", "ignorado: se generan siempre zsh, bash y PowerShell")
	yes := addYes(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{})
	if err != nil {
		return err
	}
	res, err := e.shellSetup.ShellInit(ctx, req)
	printLines(c.out, present.ShellInit(res))
	if err != nil || !req.Install {
		return err
	}
	conf := c.confirmer(*yes)
	applied, err := e.shellSetup.InstallRC(ctx, res.Plan, conf)
	if err != nil {
		return conf.canceled(err)
	}
	printLines(c.out, present.RCInstalled(res.Plan, applied))
	added, err := e.shellSetup.InstallPath(ctx, res.PathPlan, conf)
	if err != nil {
		return conf.canceled(err)
	}
	printLines(c.out, present.PathInstalled(res.PathPlan, added))
	return nil
}

func (c *cli) cmdDoctor(ctx context.Context, args []string) error {
	fs := c.newFlags("doctor")
	rc := fs.String("rc", "", "archivo de arranque del shell a revisar (por defecto según $SHELL)")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{quiet: true})
	if err != nil {
		return err
	}
	lines, fails, err := e.runDoctor(ctx, *rc)
	if err != nil {
		return err
	}
	printLines(c.out, lines)
	if fails > 0 {
		return errors.New(text.Pluralf(fails, "doctor encontró %d problema (✗)", "doctor encontró %d problemas (✗)"))
	}
	return nil
}

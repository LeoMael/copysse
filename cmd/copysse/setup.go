package main

import (
	"context"

	"copysse/internal/present"
)

// cmdSetup es `copysse setup [-y]`: muestra todo lo que el equipo necesita y
// lo hace con una sola confirmación (nada pide administrador).
func (c *cli) cmdSetup(ctx context.Context, args []string) error {
	fs := c.newFlags("setup")
	yes := addYes(fs)
	if _, err := parse(fs, args); err != nil {
		return err
	}
	e, err := c.wire(ctx, wireOpts{quiet: true})
	if err != nil {
		return err
	}
	conf := c.confirmer(*yes)
	res, err := e.setup.Apply(ctx, nil, conf)
	printLines(c.out, present.SetupResult(res))
	return conf.canceled(err)
}

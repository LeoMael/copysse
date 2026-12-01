package main

import (
	"context"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// cmdHandoffList es `handoff list`: los traspasos y los agentes abiertos en
// este servidor.
func (c *cli) cmdHandoffList(ctx context.Context, args []string) error {
	fs, hub := c.serveFlags("list")
	if _, err := parse(fs, args); err != nil {
		return usageErr(err)
	}
	return c.serve(ctx, "list", func(e *env) (any, error) {
		return e.handoffServer.List(ctx, *hub)
	})
}

// cmdHandoffStopProc es `handoff stop-proc`: pide a un agente de este servidor
// que termine, si sigue siendo el que vio el otro equipo.
func (c *cli) cmdHandoffStopProc(ctx context.Context, args []string) error {
	fs, hub := c.serveFlags("stop-proc")
	var p domain.RemoteProc
	var tool string
	var started int64
	fs.StringVar(&tool, "tool", "", "herramienta")
	fs.IntVar(&p.PID, "pid", 0, "proceso")
	fs.Int64Var(&started, "started", 0, "cuándo empezó (unix)")
	pos, err := parse(fs, args)
	if err == nil && (len(pos) != 0 || started <= 0) {
		err = app.ErrUsage
	}
	if err != nil {
		return usageErr(err)
	}
	p.Tool, p.Started = domain.ToolID(tool), time.Unix(started, 0).UTC()
	return c.serve(ctx, "stop-proc", func(e *env) (any, error) { return nil, e.handoffServer.StopProc(ctx, *hub, p) })
}

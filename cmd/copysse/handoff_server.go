package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present/jsonv1"
)

// hereActions son las órdenes ocultas de `copysse handoff` que ejecuta
// el copysse del servidor, por ssh, cuando lo llama el del otro equipo
// (docs/SERVIDOR.md §5): nunca preguntan y lo que escriben empieza por la
// marca domain.HandoffMark (lo de antes, un .bashrc ruidoso, se descarta).
var hereActions = map[string]func(*cli, context.Context, []string) error{
	"accept":  (*cli).cmdHandoffAccept,
	"inspect": (*cli).cmdHandoffInspect,
	"state":   (*cli).cmdHandoffState,
	"quit":    (*cli).cmdHandoffQuit,
	"clean":   (*cli).cmdHandoffClean,
	"pack":    (*cli).cmdHandoffPack,
	"run":     (*cli).cmdHandoffRun,
	// Lo que pregunta `server sessions` del otro equipo.
	"list":      (*cli).cmdHandoffList,
	"stop-proc": (*cli).cmdHandoffStopProc,
}

// serveFlags son las opciones comunes de las órdenes del servidor.
func (c *cli) serveFlags(name string) (*flag.FlagSet, *string) {
	fs := c.newFlags("handoff " + name)
	hub := fs.String("hub-dir", domain.DefaultHubDir, "carpeta del almacén")
	return fs, hub
}

// serve ejecuta una orden del servidor y escribe la marca y el sobre JSON.
func (c *cli) serve(ctx context.Context, name string, run func(*env) (any, error)) error {
	e, err := c.wire(ctx, wireOpts{quiet: true, batch: true})
	var data any
	if err == nil {
		data, err = run(e)
	}
	if _, werr := fmt.Fprintln(c.out, domain.HandoffMark); werr != nil {
		return werr
	}
	if err != nil {
		if eerr := jsonv1.Encode(c.out, jsonv1.Failure("handoff "+name, err)); eerr != nil {
			return eerr
		}
		return &codedError{code: jsonv1.ExitCode(err), err: err, printed: true}
	}
	return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: "handoff " + name, Data: data})
}

func (c *cli) cmdHandoffAccept(ctx context.Context, args []string) error {
	fs, hub := c.serveFlags("accept")
	if _, err := parse(fs, args); err != nil {
		return usageErr(err)
	}
	return c.serve(ctx, "accept", func(e *env) (any, error) { return e.handoffServer.Accept(ctx, *hub, c.stdin) })
}

func (c *cli) cmdHandoffInspect(ctx context.Context, args []string) error {
	fs, hub := c.serveFlags("inspect")
	req := app.HandoffInspectRequest{}
	var tool, runtimes string
	fs.StringVar(&tool, "tool", string(domain.DefaultTool), "herramienta")
	fs.StringVar(&req.Account, "account", domain.DefaultAccount, "cuenta")
	fs.StringVar(&req.Work, "work", "", "carpeta de trabajo")
	fs.StringVar(&req.Tmux, "tmux", "", "sesión tmux")
	fs.StringVar(&runtimes, "runtime", "", "entornos (node,go…)")
	if _, err := parse(fs, args); err != nil {
		return usageErr(err)
	}
	req.HubDir, req.Tool = *hub, domain.ToolID(tool)
	if runtimes != "" {
		req.Runtimes = strings.Split(runtimes, ",")
	}
	return c.serve(ctx, "inspect", func(e *env) (any, error) { return e.handoffServer.Inspect(ctx, req) })
}

func (c *cli) cmdHandoffState(ctx context.Context, args []string) error {
	fs, hub := c.serveFlags("state")
	ids, err := parse(fs, args)
	if err != nil {
		return usageErr(err)
	}
	return c.serve(ctx, "state", func(e *env) (any, error) {
		ls, err := e.handoffServer.States(ctx, *hub, ids)
		return map[string]any{"handoffs": ls}, err
	})
}

// oneID lee el id de una orden del servidor.
func (c *cli) oneID(name string, args []string, extra func(*flag.FlagSet)) (string, string, error) {
	fs, hub := c.serveFlags(name)
	if extra != nil {
		extra(fs)
	}
	pos, err := parse(fs, args)
	if err != nil {
		return "", "", err
	}
	id, err := onePositional(pos, "uso: copysse handoff "+name+" ID")
	if err == nil {
		err = domain.ValidHandoffID(id)
	}
	return id, *hub, err
}

func (c *cli) cmdHandoffQuit(ctx context.Context, args []string) error {
	id, hub, err := c.oneID("quit", args, nil)
	if err != nil {
		return usageErr(err)
	}
	return c.serve(ctx, "quit", func(e *env) (any, error) { return nil, e.handoffServer.Quit(ctx, hub, id) })
}

func (c *cli) cmdHandoffClean(ctx context.Context, args []string) error {
	keep := false
	id, hub, err := c.oneID("clean", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&keep, "keep-auth", false, "instalar en la cuenta la llave que llega por stdin")
	})
	if err != nil {
		return usageErr(err)
	}
	var auth io.Reader
	if keep {
		auth = c.stdin // la llave llega por stdin, nunca en argv
	}
	return c.serve(ctx, "clean", func(e *env) (any, error) { return e.handoffServer.Clean(ctx, hub, id, auth) })
}

// cmdHandoffPack escribe la vuelta (marca y tar) o, si falla antes de
// empezar, la marca y el sobre del error.
func (c *cli) cmdHandoffPack(ctx context.Context, args []string) error {
	id, hub, err := c.oneID("pack", args, nil)
	if err != nil {
		return usageErr(err)
	}
	e, err := c.wire(ctx, wireOpts{quiet: true, batch: true})
	if err == nil {
		w := &startedWriter{w: c.out}
		if err = e.handoffServer.Pack(ctx, hub, id, w); err == nil || w.started {
			return err
		}
	}
	return c.serve(ctx, "pack", func(*env) (any, error) { return nil, err })
}

// cmdHandoffRun es lo que ejecuta la sesión tmux: el agente en lugar de
// este proceso (solo vuelve si no se pudo).
func (c *cli) cmdHandoffRun(ctx context.Context, args []string) error {
	id, hub, err := c.oneID("run", args, nil)
	if err != nil {
		return usageErr(err)
	}
	e, err := c.wire(ctx, wireOpts{quiet: true, batch: true})
	if err != nil {
		return err
	}
	return e.handoffServer.Run(ctx, hub, id)
}

// startedWriter dice si ya se escribió algo (entonces un error ya no se
// puede mandar como sobre JSON).
type startedWriter struct {
	w       io.Writer
	started bool
}

func (s *startedWriter) Write(p []byte) (int, error) {
	s.started = s.started || len(p) > 0
	return s.w.Write(p)
}

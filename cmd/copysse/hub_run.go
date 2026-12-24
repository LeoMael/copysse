package main

import (
	"context"
	"errors"
	"flag"
	"strings"

	"copysse/internal/app"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// codedError lleva el código de salida de una orden del servidor
// (docs/SERVIDOR.md §7). printed: el error ya se mostró (JSON o líneas).
type codedError struct {
	code    int
	err     error
	printed bool
}

func (e *codedError) Error() string { return e.err.Error() }
func (e *codedError) Unwrap() error { return e.err }

// hubFlags son las opciones comunes de las órdenes del servidor.
type hubFlags struct {
	server    string
	json      bool
	yes       bool
	accept    string
	passStdin bool
}

func addHubFlags(fs *flag.FlagSet, withServer bool) *hubFlags {
	h := &hubFlags{}
	if withServer {
		fs.StringVar(&h.server, "server", "", "servidor (por defecto el único o el marcado por defecto)")
	}
	fs.BoolVar(&h.json, "json", false, "un solo objeto JSON en stdout; nunca pregunta (ssh con BatchMode)")
	fs.BoolVar(&h.yes, "y", false, "aceptar las confirmaciones normales")
	fs.StringVar(&h.accept, "accept", "", "aceptar confirmaciones por id (las de peligro solo así): id[,id]")
	fs.BoolVar(&h.passStdin, "passphrase-stdin", false, "leer las frases de paso de la entrada estándar (una por línea)")
	return h
}

func (h *hubFlags) accepts() []string {
	var out []string
	for _, a := range strings.Split(h.accept, ",") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// hubOutput es lo que da una orden del servidor: los datos para --json y
// las líneas para la terminal.
type hubOutput struct {
	data     any
	warnings []jsonv1.Warning
	lines    present.Lines
}

// hubRun construye el grafo para la orden, crea el ConfirmGate y muestra el
// resultado como JSON (un solo objeto) o como líneas, con su código.
func (c *cli) hubRun(ctx context.Context, name string, hf *hubFlags, run func(*env, *app.ConfirmGate) (*hubOutput, error)) error {
	e, err := c.wire(ctx, wireOpts{quiet: hf.json, batch: hf.json, stdin: hf.passStdin})
	if err != nil {
		return c.hubFail(name, hf, err)
	}
	var ask app.Confirmer
	if !hf.json {
		ask = c.confirmer(false)
	}
	gate := app.NewConfirmGate(hf.yes, hf.accepts(), ask)
	out, err := run(e, gate)
	if err != nil {
		return c.hubFail(name, hf, err)
	}
	if hf.server != "" {
		e.servers.Remember(ctx, hf.server)
	}
	if hf.json {
		env := jsonv1.Envelope{OK: true, Cmd: name, Data: out.data, Warnings: out.warnings, Chosen: jsonv1.ChosenOf(gate.Chosen())}
		return jsonv1.Encode(c.out, env)
	}
	printLines(c.out, out.lines)
	return nil
}

// hubFail muestra el fallo y devuelve su código.
func (c *cli) hubFail(name string, hf *hubFlags, err error) error {
	code := jsonv1.ExitCode(err)
	if hf.json {
		if eerr := jsonv1.Encode(c.out, jsonv1.Failure(name, err)); eerr != nil {
			return eerr
		}
		return &codedError{code: code, err: err, printed: true}
	}
	var nc *app.NeedsConfirmation
	if errors.As(err, &nc) {
		printLines(c.out, present.NeedsConfirmation(nc))
		return &codedError{code: code, err: err, printed: true}
	}
	var cf *app.CheckFailed
	if errors.As(err, &cf) {
		printLines(c.out, present.ServerChecks(&app.ServerCheckResult{Checks: cf.Checks}))
	}
	var hc *app.HandoffConflicts
	if errors.As(err, &hc) {
		printLines(c.out, present.HandoffBackResult(hc.Result))
	}
	return &codedError{code: code, err: err}
}

// usageErr es un error de opciones (código 2).
func usageErr(err error) error {
	if err == nil || errors.Is(err, flag.ErrHelp) {
		return err
	}
	return &codedError{code: jsonv1.ExitUsage, err: err}
}

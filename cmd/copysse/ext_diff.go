package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// diffFlags son las opciones de ext diff.
type diffFlags struct {
	tools    string
	accounts string
	all      bool
	allTools bool
}

// cmdExtDiff compara las extensiones de varias cuentas (y herramientas).
func (c *cli) cmdExtDiff(ctx context.Context, args []string) error {
	fs := c.newFlags("ext diff")
	var d diffFlags
	toolHelp := "herramientas separadas por comas: " + joinOr(toolStrings(helpRegistry().IDs())) + " (por defecto " + string(domain.DefaultTool) + ")"
	fs.StringVar(&d.tools, "t", "", toolHelp)
	fs.StringVar(&d.tools, "tool", "", toolHelp)
	fs.StringVar(&d.accounts, "accounts", "", "cuentas a comparar, separadas por comas: NOMBRE (de -t) o HERRAMIENTA:NOMBRE")
	fs.BoolVar(&d.all, "all", false, "todas las cuentas de cada herramienta")
	fs.BoolVar(&d.allTools, "all-tools", false, "todas las herramientas que tienen extensiones ("+toolIDs(helpRegistry().WithExtensions())+")")
	kinds := fs.String("kind", "", kindFlagHelp)
	hf := addJSON(fs)
	pos, err := parse(fs, args)
	if err == nil {
		err = noPositional(pos, extDiffCmd)
	}
	q := app.ExtQuery{}
	if err == nil {
		q.Kinds, err = parseKinds(*kinds)
	}
	if err != nil {
		return c.optionErr(extDiffCmd, args, err)
	}
	x, err := c.extEnv(ctx, wireOpts{quiet: hf.json})
	if err != nil {
		return c.extFail(extDiffCmd, hf, err)
	}
	targets, err := d.targets(ctx, x.accounts)
	if err != nil {
		return c.optionErr(extDiffCmd, args, err)
	}
	m, err := x.svc.Matrix(ctx, targets, q)
	if err != nil {
		return c.extFail(extDiffCmd, hf, extFailure(err, app.Target{}))
	}
	if hf.json {
		data, warns := jsonv1.ExtDiff(m)
		return jsonv1.Encode(c.out, jsonv1.Envelope{OK: true, Cmd: extDiffCmd, Data: data, Warnings: warns})
	}
	printLines(c.out, present.ExtMatrix(m))
	return nil
}

// extDiffCmd es el nombre de ext diff en --json.
const extDiffCmd = "ext diff"

// toolSet son las herramientas pedidas con -t o --all-tools; sin ninguna, la
// de por defecto.
func (d diffFlags) toolSet() ([]domain.ToolID, error) {
	if d.allTools {
		if d.tools != "" {
			return nil, errors.New("--all-tools y -t se excluyen: elige uno")
		}
		var ids []domain.ToolID
		for _, t := range helpRegistry().WithExtensions() {
			ids = append(ids, t.ID())
		}
		return ids, nil
	}
	if d.tools == "" {
		return []domain.ToolID{domain.DefaultTool}, nil
	}
	var ids []domain.ToolID
	for _, s := range splitList(d.tools) {
		id, err := parseTool(s)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// targets son las cuentas a comparar: las de --accounts, todas las de cada
// herramienta (--all, y también sin opciones con una sola herramienta) o la
// principal de cada una (varias herramientas sin --accounts ni --all).
func (d diffFlags) targets(ctx context.Context, lister accountLister) ([]app.Target, error) {
	tools, err := d.toolSet()
	if err != nil {
		return nil, err
	}
	switch {
	case d.all && d.accounts != "":
		return nil, errors.New("--all y --accounts se excluyen: elige uno")
	case d.all || d.accounts == "" && len(tools) == 1:
		return allAccounts(ctx, lister, tools)
	case d.accounts != "":
		return namedAccounts(splitList(d.accounts), tools)
	}
	out := make([]app.Target, len(tools))
	for i, t := range tools {
		out[i] = app.Target{Tool: t}
	}
	return out, nil
}

// allAccounts son todas las cuentas de cada herramienta.
func allAccounts(ctx context.Context, lister accountLister, tools []domain.ToolID) ([]app.Target, error) {
	var out []app.Target
	for _, t := range tools {
		accs, err := lister.ListAccounts(ctx, t)
		if err != nil {
			return nil, fmt.Errorf("cuentas de %s: %w", t, err)
		}
		for _, a := range accs {
			out = append(out, app.Target{Tool: t, Account: a.Name})
		}
	}
	return out, nil
}

// namedAccounts interpreta --accounts: HERRAMIENTA:CUENTA vale tal cual y un
// NOMBRE suelto necesita una sola herramienta.
func namedAccounts(names []string, tools []domain.ToolID) ([]app.Target, error) {
	var out []app.Target
	for _, n := range names {
		if strings.Contains(n, ":") {
			tg, err := parseEnd("--accounts", n)
			if err != nil {
				return nil, err
			}
			out = append(out, tg)
			continue
		}
		if len(tools) != 1 {
			return nil, fmt.Errorf("--accounts %q: con varias herramientas escribe HERRAMIENTA:CUENTA (por ejemplo claude:%s)", n, n)
		}
		out = append(out, app.Target{Tool: tools[0], Account: n})
	}
	if len(out) < 2 {
		return nil, errors.New("--accounts necesita al menos dos cuentas que comparar")
	}
	return out, nil
}

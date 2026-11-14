package main

import (
	"flag"
	"fmt"
	"io"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

func (c *cli) newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(c.flagOut)
	return fs
}

// parse admite opciones antes y después de los argumentos posicionales.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		if args[0] == "--" {
			return append(pos, args[1:]...), nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

// targetFlags son -t/--tool y --account, comunes a casi todos los comandos.
type targetFlags struct {
	tool    string
	account string
}

// addTarget declara -t/--tool (por defecto domain.DefaultTool) y --account.
func addTarget(fs *flag.FlagSet, accountHelp string) *targetFlags {
	return declareTarget(fs, domain.DefaultTool, accountHelp)
}

// addTargetOptional es addTarget sin herramienta por defecto: la dice el
// paquete o la carga, o son todas (account list).
func addTargetOptional(fs *flag.FlagSet, accountHelp string) *targetFlags {
	return declareTarget(fs, "", accountHelp)
}

func declareTarget(fs *flag.FlagSet, def domain.ToolID, accountHelp string) *targetFlags {
	t := &targetFlags{}
	help := "herramienta: " + joinOr(toolStrings(helpRegistry().IDs()))
	fs.StringVar(&t.tool, "t", string(def), help)
	fs.StringVar(&t.tool, "tool", string(def), help)
	fs.StringVar(&t.account, "account", "", accountHelp)
	return t
}

// target valida la herramienta contra el registro y devuelve el destino
// del caso de uso.
func (t *targetFlags) target() (app.Target, error) {
	if t.tool == "" {
		return app.Target{Account: t.account}, nil
	}
	id, err := parseTool(t.tool)
	if err != nil {
		return app.Target{}, err
	}
	return app.Target{Tool: id, Account: t.account}, nil
}

// addYes declara -y.
func addYes(fs *flag.FlagSet) *bool {
	return fs.Bool("y", false, "no preguntar")
}

// onePositional exige exactamente un argumento suelto.
func onePositional(pos []string, msg string) (string, error) {
	if len(pos) != 1 {
		return "", fmt.Errorf("%s", msg)
	}
	return pos[0], nil
}

// printLines escribe las líneas de present (ya saneadas).
func printLines(out io.Writer, lines present.Lines) {
	for _, l := range lines {
		fmt.Fprintln(out, l.Text)
	}
}

// accountHelp es la ayuda de --account.
const accountHelp = `cuenta registrada ("default" = la principal)`

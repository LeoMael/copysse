package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"copysse/internal/app"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
	"copysse/internal/present/jsonv1"
)

// codeOut es adónde va un código que hace de frase: a un archivo nuevo o, sin
// él, a la terminal. Nunca al JSON.
type codeOut struct {
	path string
	code string
}

// check, antes de tocar nada: con --json hace falta el archivo (flagName), y
// nunca se pisa uno.
func (o *codeOut) check(json bool, flagName string) error {
	if o.path == "" {
		if json {
			return fmt.Errorf("con --json el código no se enseña: di en qué archivo se guarda con %s RUTA", flagName)
		}
		return nil
	}
	if _, err := os.Lstat(o.path); err == nil {
		return fmt.Errorf("%s ya existe: elige otro archivo", o.path)
	}
	return nil
}

func (o *codeOut) save(code string) error {
	if o.code = code; o.path == "" {
		return nil
	}
	return secret.WriteNew(o.path, []byte(code+"\n"))
}

func (c *cli) cmdSpacePair(ctx context.Context, args []string) error {
	const name = "space pair"
	out := codeOut{}
	ws, hf, err := c.idFlags(name, args, func(fs *flag.FlagSet) {
		fs.StringVar(&out.path, "code-file", "", "guardar el código en ese archivo nuevo (0600) en vez de enseñarlo; obligatorio con --json")
	})
	if err != nil {
		return err
	}
	if err := out.check(hf.json, "--code-file"); err != nil {
		return c.optionErr(name, args, err)
	}
	return c.hubRun(ctx, name, hf, func(e *env, _ *app.ConfirmGate) (*hubOutput, error) {
		res, err := e.workspaces.Pair(ctx, app.WorkspacePairRequest{Server: hf.server, Name: ws})
		if err != nil {
			return nil, err
		}
		if err := out.save(res.Code); err != nil {
			return nil, fmt.Errorf("guardar el código (caduca solo; genera otro): %w", err)
		}
		return &hubOutput{data: jsonv1.WorkspacePair(res), lines: present.WorkspacePair(res, out.path, present.PlanOptions{})}, nil
	})
}

// recoveryFlags son --recovery-code y --recovery-file de `space new`.
type recoveryFlags struct {
	on  bool
	out codeOut
}

func (r *recoveryFlags) add(fs *flag.FlagSet) {
	fs.BoolVar(&r.on, "recovery-code", false, "generar un código de recuperación que hace de frase, en vez de pedirla")
	fs.StringVar(&r.out.path, "recovery-file", "", "guardar ese código en un archivo nuevo (0600) en vez de enseñarlo; obligatorio con --json")
}

func (r *recoveryFlags) check(hf *hubFlags, encrypted bool) error {
	switch {
	case !r.on && r.out.path != "":
		return errors.New("--recovery-file va con --recovery-code")
	case !r.on:
		return nil
	case !encrypted:
		return errors.New("--recovery-code va con --encrypted: sin cifrar no hay frase")
	case hf.passStdin:
		return errors.New("--recovery-code hace de frase: quita --passphrase-stdin")
	}
	return r.out.check(hf.json, "--recovery-file")
}

// sink es app.WorkspaceNewRequest.Recovery (nil sin --recovery-code).
func (r *recoveryFlags) sink() func(string) error {
	if !r.on {
		return nil
	}
	return r.out.save
}

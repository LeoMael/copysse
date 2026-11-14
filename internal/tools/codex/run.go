package codex

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/infra/sys"
)

// ErrNoCodex indica que no se encontró `codex` en el PATH.
var ErrNoCodex = errors.New("no encontré `codex` en el PATH: instala Codex CLI en este equipo")

// cmdResult es la salida de una ejecución de Codex.
type cmdResult struct {
	stdout, stderr string
	code           int
}

// run ejecuta Codex con t.Runner y CODEX_HOME=home ("" = el entorno tal
// cual). Un código de salida distinto de 0 no es error: queda en code.
func (t *Tool) run(ctx context.Context, home string, args ...string) (cmdResult, error) {
	c := sys.Cmd{Bin: t.bin(), Args: args, Timeout: t.timeout()}
	if home != "" {
		c.Env = []string{EnvVar + "=" + home}
	}
	out, err := t.Runner.Run(ctx, c)
	res := cmdResult{stdout: string(out.Stdout), stderr: string(out.Stderr), code: out.ExitCode}
	what := "codex"
	if len(args) > 0 {
		what += " " + args[0]
	}
	switch {
	case err == nil:
		return res, nil
	case errors.Is(err, sys.ErrNotInstalled):
		return res, ErrNoCodex
	case errors.Is(err, sys.ErrTimeout):
		return res, fmt.Errorf("`%s` tardó demasiado: %w", what, err)
	}
	return res, fmt.Errorf("`%s`: %w", what, err)
}

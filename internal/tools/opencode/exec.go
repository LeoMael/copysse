package opencode

// Ejecución de opencode sobre sys.Runner: argv sin shell, salida limitada y
// errores saneados.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// call es una ejecución de opencode.
type call struct {
	dir    string    // carpeta de trabajo ("" = la actual)
	stdin  io.Reader // nil = vacío: opencode nunca abre selectores
	stdout io.Writer // nil = se captura (limitado) y se devuelve
	args   []string
}

// run ejecuta opencode con c.Runner (argv, nunca a través de una shell) y
// devuelve stdout (si no se redirigió) y stderr, ambos limitados. Un código
// de salida distinto de 0 es un error.
func (c *Client) run(ctx context.Context, cl call) (out, errOut string, err error) {
	res, err := c.Runner.Run(ctx, sys.Cmd{Bin: c.bin(), Args: cl.args, Env: append([]string{"NO_COLOR=1"}, c.Env...),
		Dir: cl.dir, Stdin: cl.stdin, Stdout: cl.stdout, Timeout: c.timeout(), MaxOutput: maxOutput})
	out, errOut = string(res.Stdout), string(res.Stderr)
	if err != nil || res.ExitCode != 0 {
		return out, errOut, runError(err, res.ExitCode, c.timeout(), cl.args, errOut, out)
	}
	return out, errOut, nil
}

// output ejecuta opencode y devuelve solo stdout.
func (c *Client) output(ctx context.Context, dir string, args ...string) (string, error) {
	out, _, err := c.run(ctx, call{dir: dir, args: args})
	return out, err
}

// message ejecuta opencode y devuelve stdout y stderr juntos: `auth import` y
// `session import` informan por stderr; `auth switch/logout`, por stdout.
func (c *Client) message(ctx context.Context, stdin io.Reader, args ...string) (string, error) {
	out, errOut, err := c.run(ctx, call{stdin: stdin, args: args})
	return out + "\n" + errOut, err
}

// runError traduce el fallo de una ejecución a un error en español: no
// instalado, sin respuesta a tiempo, cancelado o el mensaje (saneado) de
// opencode, que sale de stderr y, solo si está vacío, de stdout.
func runError(err error, code int, timeout time.Duration, args []string, errOut, out string) error {
	what := strings.Join(safeArgs(args), " ")
	switch {
	case errors.Is(err, sys.ErrNotInstalled):
		return ErrNotFound
	case errors.Is(err, sys.ErrTimeout):
		return fmt.Errorf("opencode %s: no respondió en %s", what, timeout)
	case err != nil:
		return fmt.Errorf("opencode %s: %w", what, err)
	}
	msg := Clean(errOut)
	if msg == "" {
		msg = Clean(out)
	}
	if msg == "" {
		msg = fmt.Sprintf("terminó con código %d", code)
	}
	return fmt.Errorf("opencode %s: %s", what, msg)
}

// safeArgs resume argv para un mensaje de error: los tres primeros
// argumentos (subcomando y poco más), sin --standalone.
func safeArgs(args []string) []string {
	var r []string
	for _, a := range args {
		if a == "--standalone" {
			continue
		}
		r = append(r, text.Sanitize(a))
		if len(r) == 3 {
			break
		}
	}
	return r
}

// capWriter acumula hasta max bytes; si se pasa, falla y lo recuerda.
type capWriter struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (w *capWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		w.over = true
		return 0, errTooBig
	}
	return w.buf.Write(p)
}

// errTooBig indica que una salida de opencode supera el límite aceptado.
var errTooBig = errors.New("la salida de opencode es demasiado grande")

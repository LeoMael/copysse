package sys

// Runner: la única forma de ejecutar otros programas desde los adaptadores.
// Siempre por argv (nunca a través de una shell), con límite de tiempo, la
// salida capturada con tope y errores en español que no repiten argv ni el
// entorno (pueden llevar secretos).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/infra/text"
)

// Valores por defecto de Runner.
const (
	DefaultTimeout   = 2 * time.Minute
	DefaultMaxOutput = 32 << 20 // stdout capturado
	maxStderr        = 64 << 10 // stderr capturado (para mensajes de error)
	waitDelay        = 5 * time.Second
)

// Errores de Run. Se comprueban con errors.Is.
var (
	ErrTimeout        = errors.New("no respondió a tiempo")
	ErrOutputTooLarge = errors.New("la salida es demasiado grande")
)

// Cmd es una ejecución.
type Cmd struct {
	Bin  string
	Args []string
	// Env son variables KEY=VALUE que se fijan sobre el entorno heredado
	// (reemplazan a la heredada del mismo nombre).
	Env []string
	// Unset son variables heredadas que no se pasan.
	Unset []string
	// Dir es la carpeta de trabajo ("" = la actual).
	Dir string
	// Stdin nil = entrada vacía.
	Stdin io.Reader
	// Stdout, si no es nil, recibe la salida en vez de Output.Stdout (sin
	// el tope de Runner: lo pone quien escribe).
	Stdout io.Writer
	// Stderr, si no es nil, recibe los errores en vez de Output.Stderr.
	Stderr io.Writer
	// Timeout de esta ejecución (0 = Runner.Timeout).
	Timeout time.Duration
	// MaxOutput limita Output.Stdout (0 = Runner.MaxOutput).
	MaxOutput int
	// KeepChildren: al cancelar Run o vencer el tiempo se detiene solo el
	// programa y no lo que él lanzó (ssh: la conexión maestra que deja detrás
	// la usan otras órdenes).
	KeepChildren bool
}

// Output es lo que dejó una ejecución. Un código de salida distinto de 0 no
// es un error de Run: queda en ExitCode.
type Output struct {
	Stdout, Stderr []byte
	ExitCode       int
}

// Runner ejecuta programas. El valor cero sirve: DefaultTimeout,
// DefaultMaxOutput y el entorno del proceso.
type Runner struct {
	// Timeout por ejecución (0 = DefaultTimeout).
	Timeout time.Duration
	// MaxOutput limita stdout capturado (0 = DefaultMaxOutput). Si se pasa,
	// el programa se detiene y Run devuelve ErrOutputTooLarge.
	MaxOutput int
	// Unset son variables que nunca se heredan (además de Cmd.Unset).
	Unset []string
	// Environ da el entorno heredado (nil = os.Environ).
	Environ func() []string
}

// Run ejecuta c y espera a que termine. Error = no se pudo ejecutar
// (sys.ErrNotInstalled), no respondió a tiempo (ErrTimeout), se canceló
// ctx o la salida superó el tope; en esos tres casos se detiene el programa
// con todos sus descendientes (salvo KeepChildren).
func (r Runner) Run(ctx context.Context, c Cmd) (Output, error) {
	timeout := r.timeout(c)
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := r.command(rctx, c)
	stdout := &capBuffer{max: r.maxOutput(c), onOver: cancel}
	stderr := &capBuffer{max: maxStderr}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if c.Stdout != nil {
		cmd.Stdout = c.Stdout
	}
	if c.Stderr != nil {
		cmd.Stderr = c.Stderr
	}
	err := runTree(cmd, c.KeepChildren)
	out := Output{Stdout: stdout.buf, Stderr: stderr.buf}
	if err == nil {
		return out, nil
	}
	name := binName(c.Bin)
	var ee *exec.ExitError
	switch {
	case stdout.over:
		return out, fmt.Errorf("%s: %w", name, ErrOutputTooLarge)
	case ctx.Err() != nil:
		return out, fmt.Errorf("%s: %w", name, ctx.Err())
	case rctx.Err() != nil:
		return out, fmt.Errorf("%s: %w (%s)", name, ErrTimeout, timeout)
	case errors.As(err, &ee):
		out.ExitCode = ee.ExitCode()
		return out, nil
	}
	return out, startError(name, err)
}

// runTree es cmd.Run; al cancelar su contexto detiene también a sus
// descendientes, salvo keep.
func runTree(cmd *exec.Cmd, keep bool) error {
	defer track()()
	if keep {
		return cmd.Run()
	}
	tree := newProcTree()
	defer tree.close()
	cmd.Cancel = tree.kill
	if err := cmd.Start(); err != nil {
		return err
	}
	tree.attach(cmd.Process)
	return cmd.Wait()
}

// command es el exec.Cmd no interactivo de c (Run): sin ventana de
// consola en Windows (HideConsole).
func (r Runner) command(ctx context.Context, c Cmd) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.Bin, c.Args...)
	cmd.Dir, cmd.Env, cmd.Stdin, cmd.WaitDelay = c.Dir, r.env(c), c.Stdin, waitDelay
	HideConsole(cmd)
	return cmd
}

// RunInteractive ejecuta c con la terminal del usuario (stdin, stdout y
// stderr heredados; c.Stdin, c.Stdout y los límites de tiempo no se usan),
// p. ej. el generador de tokens de una herramienta. Un código de salida
// distinto de 0 es un error.
func (r Runner) RunInteractive(ctx context.Context, c Cmd) error {
	name := binName(c.Bin)
	if _, err := exec.LookPath(c.Bin); err != nil {
		return fmt.Errorf("%s: %w", name, ErrNotInstalled)
	}
	cmd := exec.CommandContext(ctx, c.Bin, c.Args...)
	cmd.Dir, cmd.Env, cmd.WaitDelay = c.Dir, r.env(c), waitDelay
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return fmt.Errorf("%s: %w", name, ctx.Err())
	case errors.As(err, &ee):
		return fmt.Errorf("%s terminó con código %d", name, ee.ExitCode())
	}
	return startError(name, err)
}

// Env es el entorno que recibiría c: el heredado sin Runner.Unset, sin
// c.Unset y sin las variables que fija c.Env, más c.Env.
func (r Runner) Env(c Cmd) []string { return r.env(c) }

func (r Runner) env(c Cmd) []string {
	base := os.Environ
	if r.Environ != nil {
		base = r.Environ
	}
	drop := append(append([]string{}, r.Unset...), c.Unset...)
	for _, kv := range c.Env {
		k, _, _ := strings.Cut(kv, "=")
		drop = append(drop, k)
	}
	var env []string
	for _, kv := range base() {
		k, _, _ := strings.Cut(kv, "=")
		if !hasFold(drop, k) {
			env = append(env, kv)
		}
	}
	return append(env, c.Env...)
}

func hasFold(list []string, k string) bool {
	for _, s := range list {
		if strings.EqualFold(s, k) {
			return true
		}
	}
	return false
}

func (r Runner) timeout(c Cmd) time.Duration {
	switch {
	case c.Timeout > 0:
		return c.Timeout
	case r.Timeout > 0:
		return r.Timeout
	}
	return DefaultTimeout
}

func (r Runner) maxOutput(c Cmd) int {
	switch {
	case c.MaxOutput > 0:
		return c.MaxOutput
	case r.MaxOutput > 0:
		return r.MaxOutput
	}
	return DefaultMaxOutput
}

// startError traduce un fallo al arrancar: no instalado o el motivo saneado.
func startError(name string, err error) error {
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: %w", name, ErrNotInstalled)
	}
	return fmt.Errorf("no se pudo ejecutar %s: %w", name, sanitizedError{err})
}

// sanitizedError muestra err sin caracteres de control y conserva la causa.
type sanitizedError struct{ err error }

func (e sanitizedError) Error() string { return text.Sanitize(e.err.Error()) }
func (e sanitizedError) Unwrap() error { return e.err }

// binName es el nombre del ejecutable para los mensajes (sin la carpeta).
func binName(bin string) string { return text.Sanitize(filepath.Base(bin)) }

// capBuffer guarda como mucho max bytes. Si se pasa, descarta el resto,
// lo recuerda y llama a onOver (detener el programa) en vez de fallar la
// escritura, para que el programa no se quede bloqueado en la tubería.
type capBuffer struct {
	buf    []byte
	max    int
	over   bool
	onOver func()
}

func (b *capBuffer) Write(p []byte) (int, error) {
	room := b.max - len(b.buf)
	if len(p) <= room {
		b.buf = append(b.buf, p...)
		return len(p), nil
	}
	if room > 0 {
		b.buf = append(b.buf, p[:room]...)
	}
	if b.onOver != nil && !b.over {
		b.onOver()
	}
	b.over = b.onOver != nil
	return len(p), nil
}

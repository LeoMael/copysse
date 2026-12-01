package sys

// RunPTY: ejecutar un programa interactivo en una pseudoterminal propia
// (pty en Unix, ConPTY en Windows) para leer lo que muestra y contestarle,
// sin la terminal del usuario.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"github.com/aymanbagabas/go-pty"

	"copysse/internal/infra/text"
)

// Tamaño de la pseudoterminal: ancha, para que la herramienta no parta las
// líneas largas (una URL, un token). Quien llama puede fijar COLUMNS y
// LINES con estos valores.
const (
	PTYCols = 512
	PTYRows = 50
)

// Límites de RunPTY.
const (
	DefaultPTYMaxOutput = 64 << 20        // salida total leída
	ptyDoneGrace        = 5 * time.Second // tras ErrPTYDone, cuánto se espera a que termine solo
	ptyDrainGrace       = time.Second     // tras terminar, cuánto se espera a leer lo que quede
	ptyReadBuf          = 32 << 10
)

var (
	// ErrPTYDone lo devuelve un PTYHandler cuando ya tiene lo que quería:
	// RunPTY deja de pasarle salida, da al programa ptyDoneGrace para
	// terminar (si no, lo detiene con sus hijos) y devuelve nil.
	ErrPTYDone = errors.New("pty: terminado por quien lo ejecuta")
	// ErrPTYUnavailable: no se pudo crear la pseudoterminal.
	ErrPTYUnavailable = errors.New("no se pudo abrir una pseudoterminal")
)

// PTYHandler recibe cada trozo de salida ya limpio (text.TermCleaner: sin
// secuencias de escape ni controles, con \n como fin de línea) y puede
// escribir en la terminal del programa con in (también desde otra
// goroutine mientras RunPTY no haya vuelto). Se llama siempre desde la misma
// goroutine, en orden. Un error distinto de ErrPTYDone detiene el programa y
// RunPTY lo devuelve.
type PTYHandler func(chunk string, in io.Writer) error

// RunPTY ejecuta c en una pseudoterminal de PTYCols×PTYRows y pasa su salida
// a h. De c se usan Bin, Args, Env, Unset, Dir, Timeout (0 = Runner.Timeout)
// y MaxOutput (0 = DefaultPTYMaxOutput, el total leído). Si se cancela ctx,
// vence el tiempo, se pasa la salida o h falla, se detiene el programa con
// todos sus descendientes. Un código de salida distinto de 0 es un error
// (salvo tras ErrPTYDone). Los errores no repiten argv, el entorno ni la
// salida.
func (r Runner) RunPTY(ctx context.Context, c Cmd, h PTYHandler) error {
	name := binName(c.Bin)
	path, err := exec.LookPath(c.Bin)
	if err != nil {
		return fmt.Errorf("%s: %w", name, ErrNotInstalled)
	}
	timeout := r.timeout(c)
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	p, err := pty.New()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPTYUnavailable, sanitizedError{err})
	}
	defer track()()
	run := &ptyRun{pty: p, h: h, max: c.MaxOutput, tree: newProcTree()}
	defer run.closePTY()
	_ = p.Resize(PTYCols, PTYRows)
	if run.max <= 0 {
		run.max = DefaultPTYMaxOutput
	}
	defer run.tree.close()
	// Sin HideConsole: en Windows ConPTY ya corre sin ventana (conhost sin
	// interfaz) y CREATE_NO_WINDOW le quitaría la pseudoterminal al programa.
	cmd := p.CommandContext(rctx, path, c.Args...)
	cmd.Dir, cmd.Env = c.Dir, r.env(c)
	cmd.Cancel = run.tree.kill
	if err := cmd.Start(); err != nil {
		return startError(name, err)
	}
	run.tree.attach(cmd.Process)
	releaseSlave(p)
	err = run.wait(rctx, cmd)
	switch {
	case err != nil:
		return fmt.Errorf("%s: %w", name, err)
	case ctx.Err() != nil:
		return fmt.Errorf("%s: %w", name, ctx.Err())
	case rctx.Err() != nil:
		return fmt.Errorf("%s: %w (%s)", name, ErrTimeout, timeout)
	}
	return nil
}

// releaseSlave cierra en este proceso el extremo del programa (Unix): así,
// cuando él y sus hijos terminan, leer da EOF tras lo último que escribieron.
func releaseSlave(p pty.Pty) {
	if u, ok := p.(pty.UnixPty); ok {
		_ = u.Slave().Close()
	}
}

// ptyRun es una ejecución de RunPTY en curso.
type ptyRun struct {
	pty  pty.Pty
	h    PTYHandler
	max  int
	tree *procTree
	mu   sync.Mutex // escrituras en la terminal
	once sync.Once  // cerrar la terminal (ConPTY no admite dos cierres)
}

func (r *ptyRun) closePTY() { r.once.Do(func() { _ = r.pty.Close() }) }

// Write escribe en la terminal del programa (lo usa el PTYHandler).
func (r *ptyRun) Write(b []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pty.Write(b)
}

// wait lee la salida hasta que el programa termina o hay que detenerlo, y
// devuelve el motivo del fallo (nil si terminó bien, tras ErrPTYDone o si
// se canceló rctx: eso lo traduce RunPTY).
func (r *ptyRun) wait(rctx context.Context, cmd *pty.Cmd) error {
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	done := make(chan struct{})
	read := make(chan error, 1)
	go func() { read <- r.read(done) }()
	select {
	case err := <-exited:
		r.drain(read)
		if rctx.Err() != nil {
			return nil
		}
		return exitError(err)
	case <-done:
		r.finish(exited, ptyDoneGrace)
		r.drain(read)
		return nil
	case err := <-read:
		if err == nil {
			// Fin de la salida: el programa está terminando.
			werr := <-exited
			if rctx.Err() != nil {
				return nil
			}
			return exitError(werr)
		}
		_ = r.tree.kill()
		<-exited
		return err
	}
}

// finish espera a que el programa termine solo durante grace y, si no, lo
// detiene con sus descendientes.
func (r *ptyRun) finish(exited <-chan error, grace time.Duration) {
	select {
	case <-exited:
	case <-time.After(grace):
		_ = r.tree.kill()
		<-exited
	}
}

// drain espera a que la lectura acabe (en Unix llega EOF; en Windows la
// ConPTY sigue abierta) y, si tarda, cierra la terminal para cortarla.
func (r *ptyRun) drain(read <-chan error) {
	select {
	case <-read:
	case <-time.After(ptyDrainGrace):
		r.closePTY()
		<-read
	}
}

// read pasa la salida limpia al handler hasta EOF. Si el handler devuelve
// ErrPTYDone, cierra done y sigue leyendo sin pasarle nada (para que el
// programa no se bloquee al escribir). Devuelve nil al terminar la salida,
// o el error del handler o ErrOutputTooLarge (y entonces deja de leer).
func (r *ptyRun) read(done chan<- struct{}) error {
	var cl text.TermCleaner
	buf := make([]byte, ptyReadBuf)
	total, finished := 0, false
	for {
		n, err := r.pty.Read(buf)
		if total += n; total > r.max {
			return ErrOutputTooLarge
		}
		if n > 0 && !finished {
			if herr := r.handle(cl.Clean(buf[:n])); errors.Is(herr, ErrPTYDone) {
				finished = true
				close(done)
			} else if herr != nil {
				return herr
			}
		}
		if err != nil {
			return nil
		}
	}
}

func (r *ptyRun) handle(chunk string) error {
	if chunk == "" {
		return nil
	}
	return r.h(chunk, r)
}

// exitError traduce el final del programa: nil, su código o el motivo.
func exitError(err error) error {
	var ee *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &ee):
		return fmt.Errorf("terminó con código %d", ee.ExitCode())
	}
	return sanitizedError{err}
}

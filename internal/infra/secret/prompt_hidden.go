package secret

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

// ErrInterrupted indica que el usuario canceló con Ctrl+C (o llegó SIGTERM)
// mientras escribía un secreto. La terminal ya está restaurada; la CLI lo
// traduce al código de salida 130.
var ErrInterrupted = errors.New("cancelado por el usuario")

// hiddenTerm es la parte de golang.org/x/term que usa Prompt (inyectable en
// las pruebas).
type hiddenTerm interface {
	IsTerminal(fd int) bool
	GetState(fd int) (*term.State, error)
	Restore(fd int, st *term.State) error
	ReadPassword(fd int) ([]byte, error)
}

// realTerm es hiddenTerm sobre golang.org/x/term.
type realTerm struct{}

func (realTerm) IsTerminal(fd int) bool               { return term.IsTerminal(fd) }
func (realTerm) GetState(fd int) (*term.State, error) { return term.GetState(fd) }
func (realTerm) Restore(fd int, st *term.State) error { return term.Restore(fd, st) }
func (realTerm) ReadPassword(fd int) ([]byte, error)  { return term.ReadPassword(fd) }

// notifySignals se suscribe a SIGINT y SIGTERM; stop cancela la suscripción.
func notifySignals() (<-chan os.Signal, func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	return ch, func() { signal.Stop(ch) }
}

func (p *Prompt) terminal() hiddenTerm {
	if p.term == nil {
		return realTerm{}
	}
	return p.term
}

func (p *Prompt) signals() (<-chan os.Signal, func()) {
	if p.notify == nil {
		return notifySignals()
	}
	return p.notify()
}

// readPassword lee sin eco de fd. Si llega SIGINT o SIGTERM mientras tanto,
// restaura el estado que tenía la terminal (term.ReadPassword quita el eco y
// solo lo devuelve al terminar la lectura, que no termina: sin esto la shell
// del usuario se quedaría sin eco) y devuelve ErrInterrupted. La lectura
// pendiente queda abandonada; la CLI termina enseguida. Lo mismo si se
// cancela ctx, pero devolviendo el error de ctx.
func (p *Prompt) readPassword(ctx context.Context, fd int) ([]byte, error) {
	t := p.terminal()
	st, err := t.GetState(fd)
	if err != nil {
		return nil, err
	}
	sig, stop := p.signals()
	defer stop()
	type result struct {
		b   []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		b, err := t.ReadPassword(fd)
		done <- result{b, err}
	}()
	select {
	case r := <-done:
		return r.b, r.err
	case <-sig:
		if err := t.Restore(fd, st); err != nil {
			return nil, errors.Join(ErrInterrupted, err)
		}
		return nil, ErrInterrupted
	case <-ctx.Done():
		if err := t.Restore(fd, st); err != nil {
			return nil, errors.Join(ctx.Err(), err)
		}
		return nil, ctx.Err()
	}
}

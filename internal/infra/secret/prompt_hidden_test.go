package secret

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/term"
)

// fakeTerm simula una terminal: ReadPassword espera a que se le dé una línea
// (o no vuelve nunca) y registra los Restore.
type fakeTerm struct {
	state    *term.State
	line     chan string
	restored chan *term.State
}

func newFakeTerm() *fakeTerm {
	return &fakeTerm{state: &term.State{}, line: make(chan string, 1), restored: make(chan *term.State, 1)}
}

func (f *fakeTerm) IsTerminal(int) bool                 { return true }
func (f *fakeTerm) GetState(int) (*term.State, error)   { return f.state, nil }
func (f *fakeTerm) Restore(_ int, st *term.State) error { f.restored <- st; return nil }
func (f *fakeTerm) ReadPassword(int) ([]byte, error)    { return []byte(<-f.line), nil }

// fakeSignals devuelve un notify inyectable y el canal por el que "llegan"
// las señales; stopped indica si se canceló la suscripción.
func fakeSignals() (func() (<-chan os.Signal, func()), chan os.Signal, *bool) {
	ch := make(chan os.Signal, 1)
	stopped := new(bool)
	return func() (<-chan os.Signal, func()) { return ch, func() { *stopped = true } }, ch, stopped
}

func TestReadHiddenInterruptRestoresTerminal(t *testing.T) {
	ft := newFakeTerm()
	notify, sig, stopped := fakeSignals()
	var out bytes.Buffer
	p := &Prompt{In: os.Stdin, Out: &out, term: ft, notify: notify}
	res := make(chan error, 1)
	go func() {
		_, err := p.ReadHidden("Frase de paso: ")
		res <- err
	}()
	sig <- os.Interrupt
	select {
	case err := <-res:
		if !errors.Is(err, ErrInterrupted) {
			t.Fatalf("err = %v, esperaba ErrInterrupted", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadHidden no volvió tras Ctrl+C")
	}
	select {
	case st := <-ft.restored:
		if st != ft.state {
			t.Fatal("no se restauró el estado guardado")
		}
	default:
		t.Fatal("no se restauró la terminal")
	}
	if !*stopped {
		t.Error("no se canceló la suscripción a señales")
	}
	if !strings.HasSuffix(out.String(), "\n") {
		t.Errorf("tras cancelar, la línea debe terminar: %q", out.String())
	}
	ft.line <- "" // suelta la lectura abandonada
}

func TestReadHiddenTerminalOK(t *testing.T) {
	ft := newFakeTerm()
	notify, _, stopped := fakeSignals()
	p := &Prompt{In: os.Stdin, Out: &bytes.Buffer{}, term: ft, notify: notify}
	ft.line <- "  secreto \n"
	got, err := p.ReadHidden("x: ")
	if err != nil || got != "secreto" {
		t.Fatalf("%q %v", got, err)
	}
	if len(ft.restored) != 0 {
		t.Error("sin interrupción no hace falta restaurar a mano")
	}
	if !*stopped {
		t.Error("no se canceló la suscripción a señales")
	}
}

// TestReadHiddenCtxCancel: si se cancela ctx (la herramienta ya no necesita
// el dato), se restaura la terminal y vuelve el error de ctx.
func TestReadHiddenCtxCancel(t *testing.T) {
	ft := newFakeTerm()
	notify, _, _ := fakeSignals()
	p := &Prompt{In: os.Stdin, Out: &bytes.Buffer{}, term: ft, notify: notify}
	ctx, cancel := context.WithCancel(context.Background())
	res := make(chan error, 1)
	go func() {
		_, err := p.ReadHiddenCtx(ctx, "Código: ")
		res <- err
	}()
	cancel()
	select {
	case err := <-res:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadHiddenCtx no volvió al cancelar")
	}
	select {
	case <-ft.restored:
	default:
		t.Fatal("no se restauró la terminal")
	}
	ft.line <- ""
}

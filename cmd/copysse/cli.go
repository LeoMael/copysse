package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"copysse/internal/infra/sys"
)

// cli es el proceso de copysse: sus entradas y salidas. main la construye
// con las del sistema; las pruebas, con las suyas. No hay estado global.
type cli struct {
	out    io.Writer // salida normal
	errOut io.Writer // errores y avisos
	// stdin es de donde leen `auth receive` y `auth import -` la carga.
	stdin io.Reader
	// promptIn es de donde se leen el token, las frases de paso y las
	// confirmaciones (nil = stdin).
	promptIn *os.File
	// promptOut recibe las preguntas ocultas (nil = stderr).
	promptOut io.Writer
	// flagOut es donde el paquete flag escribe la ayuda y los errores de opciones.
	flagOut io.Writer
	// notify da el contexto de un comando, que se cancela con Ctrl-C o SIGTERM.
	notify func(context.Context) (context.Context, context.CancelFunc)
	// extWire, si no es nil, da los casos de uso de `copysse ext` en lugar de
	// construir el grafo real (lo usan las pruebas con herramientas falsas).
	extWire func(context.Context) (*extEnv, error)
}

// newCLI es la CLI con la entrada estándar del proceso y las señales reales.
func newCLI(out, errOut io.Writer) *cli {
	return &cli{out: out, errOut: errOut, stdin: os.Stdin, flagOut: errOut, notify: notifySignals}
}

// notifySignals cancela el contexto con SIGINT, SIGTERM, SIGHUP (se cerró
// la terminal; con nohup, no) o SIGQUIT (Ctrl-\). Mientras el comando no termina, las
// señales siguientes también se capturan: un segundo Ctrl-C no corta una
// instalación a medias, y los defer borran las carpetas temporales (los
// paquetes en claro del servidor) antes de salir con 130. SIGPIPE (la salida
// se cerró, como con «| head») no corta nada: el comando acaba y limpia.
// Lo que deja un SIGKILL lo barre la siguiente ejecución
// (compose.SweepScratch).
func notifySignals(ctx context.Context) (context.Context, context.CancelFunc) {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	return signal.NotifyContext(ctx, sys.NotIgnored(os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)...)
}

// noteInterrupted avisa de que llegó Ctrl-C mientras se hacía what, que se
// terminó igualmente para no dejarlo a medias (la app protege esa fase).
func (c *cli) noteInterrupted(ctx context.Context, what string) {
	if ctx.Err() != nil {
		fmt.Fprintf(c.out, "  (recibí Ctrl-C durante %s; la terminé para no dejarla a medias)\n", what)
	}
}

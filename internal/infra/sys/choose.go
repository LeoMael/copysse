package sys

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ErrNoTerminal: había que elegir una opción y no hay terminal (ni -y).
var ErrNoTerminal = errors.New("no hay terminal para elegir")

// ErrNoChoice: no se eligió ninguna opción válida (o se cerró la entrada).
var ErrNoChoice = errors.New("no se eligió ninguna opción")

// maxChoiceTries es cuántas respuestas no válidas se aceptan antes de rendirse.
const maxChoiceTries = 3

// TerminalChooser pide por la terminal un número de opción: In nil =
// stdin; Out nil = stderr; AssumeYes (-y) elige la opción por defecto sin
// preguntar. Vuelve en cuanto se cancela ctx.
type TerminalChooser struct {
	In        *os.File
	Out       io.Writer
	AssumeYes bool
}

// Choose muestra prompt y lee un número entre 1 y n (Intro = def). Devuelve
// el índice elegido, empezando en 0. Sin terminal y sin AssumeYes devuelve
// ErrNoTerminal; tras varias respuestas no válidas o con la entrada
// cerrada, ErrNoChoice.
func (t TerminalChooser) Choose(ctx context.Context, prompt string, n, def int) (int, error) {
	if n < 1 || def < 1 || def > n {
		return 0, fmt.Errorf("elección mal formada (%d opciones, por defecto %d)", n, def)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if t.AssumeYes {
		return def - 1, nil
	}
	in, out := t.In, t.Out
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stderr
	}
	if !IsTerminal(in) {
		fmt.Fprintf(out, "%s (sin terminal: cancelo; usa -y para elegir la recomendada)\n", prompt)
		return 0, ErrNoTerminal
	}
	for range maxChoiceTries {
		i, again, err := askChoice(ctx, in, out, prompt, n, def)
		if !again {
			return i, err
		}
		fmt.Fprintf(out, "Escribe un número del 1 al %d.\n", n)
	}
	return 0, ErrNoChoice
}

// askChoice hace la pregunta una vez; again indica una respuesta no válida
// que se puede repetir. Ctrl+D no elige la opción por defecto.
func askChoice(ctx context.Context, in *os.File, out io.Writer, prompt string, n, def int) (i int, again bool, err error) {
	fmt.Fprintf(out, "%s ", prompt)
	line, eof, err := readLineCtx(ctx, in, out)
	switch {
	case err != nil:
		return 0, false, err
	case eof && strings.TrimSpace(line) == "":
		return 0, false, ErrNoChoice
	}
	if i, ok := parseChoice(line, n, def); ok {
		return i, false, nil
	}
	if eof {
		return 0, false, ErrNoChoice
	}
	return 0, true, nil
}

// parseChoice interpreta la respuesta: vacía = def; si no, un número de 1 a n.
func parseChoice(line string, n, def int) (int, bool) {
	s := strings.TrimSpace(line)
	if s == "" {
		return def - 1, true
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 || v > n {
		return 0, false
	}
	return v - 1, true
}

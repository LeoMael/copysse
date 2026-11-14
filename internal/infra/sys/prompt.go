package sys

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"copysse/internal/domain"
)

// Confirm pregunta sí/no por la terminal. Con assumeYes devuelve true sin
// preguntar. Si stdin no es una terminal y no hay assumeYes, responde que no.
func Confirm(out io.Writer, question string, assumeYes bool) bool {
	return ConfirmFrom(os.Stdin, out, question, assumeYes)
}

// ConfirmFrom es como Confirm pero lee la respuesta de in (por ejemplo
// /dev/tty cuando stdin ya trae datos, como en `copysse auth import -`).
func ConfirmFrom(in *os.File, out io.Writer, question string, assumeYes bool) bool {
	ok, _ := confirmCtx(context.Background(), in, out, question, assumeYes)
	return ok
}

// confirmCtx hace la pregunta y espera la respuesta o a que se cancele ctx
// (Ctrl+C): entonces devuelve ctx.Err() sin esperar a la línea. La lectura
// pendiente se abandona (el proceso va a terminar).
func confirmCtx(ctx context.Context, in *os.File, out io.Writer, question string, assumeYes bool) (bool, error) {
	if assumeYes {
		return true, nil
	}
	if in == nil {
		in = os.Stdin
	}
	// term.IsTerminal y no ModeCharDevice: /dev/null también es un
	// dispositivo de caracteres pero no una terminal.
	if !IsTerminal(in) {
		fmt.Fprintf(out, "%s [s/N] (sin terminal: no; usa -y)\n", question)
		return false, nil
	}
	fmt.Fprintf(out, "%s [s/N] ", question)
	line, _, err := readLineCtx(ctx, in, out)
	if err != nil {
		return false, err
	}
	return isYes(line), nil
}

// readLineCtx lee una línea de in o vuelve en cuanto se cancela ctx (con
// ctx.Err(); la lectura pendiente se abandona). eof indica que in se cerró
// (Ctrl+D) antes de un salto de línea.
func readLineCtx(ctx context.Context, in *os.File, out io.Writer) (line string, eof bool, err error) {
	type answer struct {
		line string
		err  error
	}
	ch := make(chan answer, 1)
	go func() {
		line, err := bufio.NewReader(in).ReadString('\n')
		ch <- answer{line, err}
	}()
	select {
	case <-ctx.Done():
		fmt.Fprintln(out)
		return "", false, ctx.Err()
	case a := <-ch:
		if a.err != nil {
			// Ctrl+D sin Intro: lo que venga después empieza en su propia línea.
			fmt.Fprintln(out)
		}
		return a.line, a.err != nil, nil
	}
}

func isYes(line string) bool {
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "s" || a == "si" || a == "sí" || a == "y" || a == "yes"
}

// TerminalConfirmer implementa app.Confirmer con la terminal: In nil =
// stdin; AssumeYes (-y) acepta todo sin preguntar. Confirm vuelve en cuanto
// se cancela ctx (con ctx.Err()), aunque no se haya contestado. No
// implementa app.Reviewer: la CLI lo envuelve para mostrar el plan con
// present.
type TerminalConfirmer struct {
	In        *os.File
	Out       io.Writer
	AssumeYes bool
}

// Confirm hace la pregunta c.Text.
func (t TerminalConfirmer) Confirm(ctx context.Context, c domain.Confirmation) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	out := t.Out
	if out == nil {
		out = os.Stderr
	}
	return confirmCtx(ctx, t.In, out, c.Text, t.AssumeYes)
}

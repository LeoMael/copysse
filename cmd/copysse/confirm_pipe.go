package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
)

// askPiped hace la pregunta cuando la entrada no es una terminal (una
// tubería o un archivo): lee de ella una línea, como `echo s | copysse ...`.
// Una respuesta distinta de sí es un «no» de verdad; si la entrada está
// cerrada o vacía no hay nadie que conteste, y eso es lo que marca noTTY
// («no hay terminal ni entrada»).
func (c *cliConfirmer) askPiped(ctx context.Context, in *os.File, question string) (bool, error) {
	fmt.Fprintf(c.out, "%s [s/N] ", question)
	line, got, err := readAnswer(ctx, in)
	if err != nil {
		fmt.Fprintln(c.out)
		return false, err
	}
	if !got {
		fmt.Fprintln(c.out, "(sin entrada: no; usa -y)")
		c.noTTY = "preguntar"
		return false, nil
	}
	fmt.Fprintln(c.out, strings.TrimSpace(line))
	return isYesAnswer(line), nil
}

// readAnswer lee una línea de in byte a byte (para no tragarse lo que venga
// después, como una frase de paso) o vuelve en cuanto se cancela ctx. got dice
// si llegó algo antes del final de la entrada.
func readAnswer(ctx context.Context, in io.Reader) (line string, got bool, err error) {
	type answer struct {
		line string
		got  bool
	}
	ch := make(chan answer, 1)
	go func() {
		var sb strings.Builder
		b := make([]byte, 1)
		for {
			n, rerr := in.Read(b)
			if n > 0 {
				if b[0] == '\n' {
					ch <- answer{sb.String(), true}
					return
				}
				sb.WriteByte(b[0])
			}
			if rerr != nil {
				ch <- answer{sb.String(), sb.Len() > 0}
				return
			}
		}
	}()
	select {
	case <-ctx.Done():
		return "", false, ctx.Err()
	case a := <-ch:
		return a.line, a.got, nil
	}
}

// isYesAnswer dice si la línea contesta que sí.
func isYesAnswer(line string) bool {
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "s", "si", "sí", "y", "yes":
		return true
	}
	return false
}

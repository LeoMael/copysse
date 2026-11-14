package secret

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"unicode/utf8"
)

// MinPassphrase es el largo mínimo (en caracteres) de una frase de paso nueva.
const MinPassphrase = 12

// Prompt pide secretos: sin eco si In es una terminal; si no, lee líneas de
// In (útil para `... | copysse auth token install`). El valor cero usa
// stdin y muestra las preguntas en stderr.
type Prompt struct {
	In  *os.File
	Out io.Writer

	// r conserva lo que quedó en el búfer entre lecturas sucesivas de una
	// entrada que no es terminal (por ejemplo, dos frases de paso por tubería).
	r    *bufio.Reader
	rsrc *os.File

	// term y notify se sustituyen en las pruebas (nil = los reales).
	term   hiddenTerm
	notify func() (<-chan os.Signal, func())
}

func (p *Prompt) in() *os.File {
	if p.In == nil {
		return os.Stdin
	}
	return p.In
}

func (p *Prompt) out() io.Writer {
	if p.Out == nil {
		return os.Stderr
	}
	return p.Out
}

// IsTerminal indica si la entrada es una terminal.
func (p *Prompt) IsTerminal() bool {
	return p.terminal().IsTerminal(int(p.in().Fd()))
}

// ReadHidden muestra prompt y lee una línea sin eco (sin espacios a los
// lados). Si la entrada no es una terminal, lee una línea de ella. Con
// Ctrl+C restaura la terminal y devuelve ErrInterrupted.
func (p *Prompt) ReadHidden(prompt string) (string, error) {
	return p.ReadHiddenCtx(context.Background(), prompt)
}

// ReadHiddenCtx es ReadHidden, pero en una terminal deja de esperar si se
// cancela ctx: restaura la terminal y devuelve el error de ctx (la lectura
// pendiente queda abandonada; quien llama termina enseguida). Sin terminal,
// ctx no corta la lectura.
func (p *Prompt) ReadHiddenCtx(ctx context.Context, prompt string) (string, error) {
	in := p.in()
	if p.IsTerminal() {
		fmt.Fprint(p.out(), prompt)
		b, err := p.readPassword(ctx, int(in.Fd()))
		fmt.Fprintln(p.out())
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	if p.r == nil || p.rsrc != in {
		p.r, p.rsrc = bufio.NewReader(in), in
	}
	line, err := p.r.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		if errors.Is(err, io.EOF) {
			return "", errors.New("no llegó nada por la entrada estándar")
		}
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// ReadNewPassphrase pide una frase de paso nueva dos veces y exige al menos
// MinPassphrase caracteres.
func (p *Prompt) ReadNewPassphrase() (string, error) {
	p1, err := p.ReadHidden(fmt.Sprintf("Frase de paso nueva (mínimo %d caracteres): ", MinPassphrase))
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(p1) < MinPassphrase {
		return "", fmt.Errorf("la frase de paso debe tener al menos %d caracteres", MinPassphrase)
	}
	p2, err := p.ReadHidden("Repítela: ")
	if err != nil {
		return "", err
	}
	if p1 != p2 {
		return "", errors.New("las frases de paso no coinciden")
	}
	return p1, nil
}

// OpenTTY abre la terminal de control (para pedir una frase de paso cuando
// stdin ya trae otra cosa, como en `copysse auth import -`).
func OpenTTY() (*os.File, error) {
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONIN$"
	}
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return nil, errors.New("no hay una terminal disponible para pedir la frase de paso")
	}
	return f, nil
}

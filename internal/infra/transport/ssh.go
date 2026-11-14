package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/infra/sys"
)

// SSH es el app.Transport por ssh. El valor cero usa el ssh del PATH y la
// entrada/salida estándar del proceso.
type SSH struct {
	// Bin es el cliente ssh ("" = "ssh").
	Bin string
	// Stdin es de donde Receive lee la carga (nil = os.Stdin).
	Stdin io.Reader
	// Stdout y Stderr reciben la salida del ssh (nil = os.Stdout y os.Stderr).
	Stdout, Stderr io.Writer
	// Runner ejecuta ssh (el valor cero sirve).
	Runner sys.Runner
}

// sendTimeout limita un envío (incluye escribir la contraseña de ssh).
const sendTimeout = 10 * time.Minute

var _ app.Transport = SSH{}

func (s SSH) bin() string {
	if s.Bin == "" {
		return "ssh"
	}
	return s.Bin
}

// Describe es la línea de comandos que ejecutará Send (sin el secreto).
func (s SSH) Describe(r app.Remote) string {
	return strings.Join(append([]string{s.bin()}, sshArgs(r)...), " ")
}

// sshArgs es el argv de ssh tras el binario: "--" delante del equipo, para
// que ssh nunca lo lea como una opción (app.Auth.Send ya lo valida; esto es
// defensa en profundidad), y después la orden remota ya citada. Con "--"
// delante, ssh no vuelve a buscar opciones tras el equipo, así que no hace
// falta otro.
func sshArgs(r app.Remote) []string {
	return append([]string{"--", r.Host}, remoteArgs(r)...)
}

// Send ejecuta `copysse auth receive` en r.Host por ssh y le pasa la carga
// por la entrada estándar. El destino ya viene validado por app.Auth.Send
// (equipo que no parece una opción de ssh, ruta no vacía y cuenta válida).
func (s SSH) Send(ctx context.Context, r app.Remote, p domain.SecretPayload) error {
	if err := p.Validate(); err != nil {
		return err
	}
	plain, err := secret.MarshalPayload(p)
	if err != nil {
		return fmt.Errorf("preparar la carga: %w", err)
	}
	out, err := s.Runner.Run(ctx, sys.Cmd{Bin: s.bin(), Args: sshArgs(r),
		Stdin: bytes.NewReader(append(plain, '\n')), Stdout: orDefault(s.Stdout, os.Stdout),
		Stderr: orDefault(s.Stderr, os.Stderr), Timeout: sendTimeout})
	switch {
	case err != nil:
		return fmt.Errorf("no se pudo ejecutar ssh: %w", err)
	case out.ExitCode != 0:
		return sendError(out.ExitCode, r)
	}
	return nil
}

func orDefault(w, def io.Writer) io.Writer {
	if w == nil {
		return def
	}
	return w
}

func sendError(code int, r app.Remote) error {
	return fmt.Errorf("el envío falló (ssh terminó con código %d). Mira el mensaje del otro equipo arriba: si la "+
		"cuenta %s no existe allí, créala o elige otra con --remote-account; si copysse no está en el PATH de "+
		"las sesiones ssh de %s, indica la ruta con --remote-bin (p. ej. ~/.local/bin/copysse)", code, r.Account, r.Host)
}

// Receive lee la carga de la entrada estándar (lo que manda Send) y la valida.
func (s SSH) Receive(ctx context.Context) (domain.SecretPayload, error) {
	if err := ctx.Err(); err != nil {
		return domain.SecretPayload{}, err
	}
	in := s.Stdin
	if in == nil {
		in = os.Stdin
	}
	data, err := io.ReadAll(io.LimitReader(in, secret.MaxPayload+1))
	if err != nil {
		return domain.SecretPayload{}, fmt.Errorf("leer la carga de la entrada estándar: %w", err)
	}
	return secret.ParsePayload(bytes.TrimSpace(data))
}

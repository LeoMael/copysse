package transport

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/remote"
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

// Describe es la línea de comandos que ejecutará Send (sin el secreto).
func (s SSH) Describe(r app.Remote) string {
	return s.remote().Describe(r.Host, remoteArgv(r))
}

// remote es el ssh de infra/remote (el único que cita y lanza ssh), sin
// opciones: la contraseña de ssh se puede escribir en la terminal.
func (s SSH) remote() remote.SSH {
	return remote.SSH{Bin: s.Bin, Runner: s.Runner, Stderr: orDefault(s.Stderr, os.Stderr), Timeout: sendTimeout}
}

// sshArgs es el argv de ssh tras el binario: "--" delante del equipo, para
// que ssh nunca lo lea como una opción (app.Auth.Send ya lo valida; esto es
// defensa en profundidad), y después la orden remota ya citada.
func sshArgs(r app.Remote) []string { return remote.SSH{}.Args(r.Host, remoteArgv(r)) }

// remoteArgv es la orden que se ejecuta en el otro equipo, sin citar.
func remoteArgv(r app.Remote) []string {
	return []string{r.Bin, "auth", "receive", "--account", r.Account}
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
	in := append(plain, '\n')
	defer clear(in)
	code, err := s.remote().Exec(ctx, domain.Server{Target: r.Host}, remoteArgv(r), bytes.NewReader(in),
		orDefault(s.Stdout, os.Stdout))
	if err != nil {
		return err
	}
	if code != 0 {
		return sendError(code, r)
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

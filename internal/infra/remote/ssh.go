// Package remote es el único sitio que lanza ssh (docs/SERVIDOR.md §6): el
// ssh del sistema con su known_hosts (nunca StrictHostKeyChecking=no), "--"
// delante del destino, los argumentos de la orden remota citados con Quote
// y los datos solo por stdin y stdout. Con Batch (--json) no pregunta nada.
package remote

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// DefaultTimeout limita una orden remota (subidas grandes incluidas).
const DefaultTimeout = 30 * time.Minute

// secretEnv son variables con secretos que ssh nunca hereda: con un
// SendEnv en su configuración llegarían al servidor.
var secretEnv = []string{"CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "OPENAI_API_KEY",
	"CODEX_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY", "GITHUB_TOKEN", "GH_TOKEN"}

// connectExit es el código con el que ssh dice que no pudo conectar.
const connectExit = 255

// SSH ejecuta órdenes en un servidor. El valor cero usa el ssh del PATH,
// sin opciones (como `auth send`).
type SSH struct {
	// Bin es el cliente ssh ("" = "ssh").
	Bin string
	// Runner ejecuta ssh (el valor cero sirve).
	Runner sys.Runner
	// Batch añade BatchMode=yes: si ssh tuviera que preguntar algo
	// (contraseña, huella nueva), falla con 255 en vez de esperar.
	Batch bool
	// NoPTY añade -T: los datos binarios por stdin nunca pasan por una pty.
	NoPTY bool
	// ControlDir, fuera de Windows, multiplexa las conexiones con un
	// socket por servidor en esa carpeta (0700); "" = sin multiplexar.
	ControlDir string
	// Stderr recibe los mensajes de ssh y del servidor; nil = se capturan
	// para explicar un fallo de conexión.
	Stderr io.Writer
	// Timeout por orden (0 = DefaultTimeout).
	Timeout time.Duration
}

var _ interface {
	Exec(context.Context, domain.Server, []string, io.Reader, io.Writer) (int, error)
} = SSH{}

func (s SSH) bin() string {
	if s.Bin == "" {
		return "ssh"
	}
	return s.Bin
}

// Args es el argv de ssh tras el binario: las opciones, "--" delante del
// destino (para que ssh nunca lo lea como una opción ni busque más opciones
// detrás) y la orden remota ya citada.
func (s SSH) Args(target string, argv []string) []string {
	return s.argsFor(domain.Server{Target: target}, argv)
}

// argsFor es Args con la llave propia del servidor, si la tiene (-i y
// IdentitiesOnly: ssh no prueba otras llaves).
func (s SSH) argsFor(srv domain.Server, argv []string) []string {
	out := s.options()
	if srv.Identity != "" {
		out = append(out, "-i", srv.Identity, "-o", "IdentitiesOnly=yes")
	}
	out = append(out, "--", srv.Target)
	return append(out, QuoteAll(argv)...)
}

func (s SSH) options() []string {
	var out []string
	if s.NoPTY {
		out = append(out, "-T")
	}
	if s.Batch {
		out = append(out, "-o", "BatchMode=yes")
	}
	if s.ControlDir != "" && runtime.GOOS != "windows" {
		out = append(out, "-o", "ControlMaster=auto", "-o", "ControlPersist=60",
			"-o", "ControlPath="+s.ControlDir+"/%C")
	}
	return out
}

// Describe es la línea de comandos que ejecutará Exec (nunca lleva datos).
func (s SSH) Describe(target string, argv []string) string {
	return strings.Join(append([]string{s.bin()}, s.Args(target, argv)...), " ")
}

// Exec ejecuta argv en el servidor con in como entrada y out como salida.
// Devuelve el código de salida de la orden remota; si ssh no pudo conectar
// (255), el error es app.ErrConnect con una pista en castellano.
func (s SSH) Exec(ctx context.Context, srv domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	if err := domain.ValidSSHTarget(srv.Target); err != nil {
		return 0, err
	}
	if err := domain.ValidIdentityPath(srv.Identity); err != nil {
		return 0, err
	}
	var errBuf bytes.Buffer
	stderr := s.Stderr
	if stderr == nil {
		stderr = &capped{buf: &errBuf, max: 16 << 10}
	}
	if in == nil {
		in = bytes.NewReader(nil)
	}
	res, err := s.Runner.Run(ctx, sys.Cmd{Bin: s.bin(), Args: s.argsFor(srv, argv), Stdin: in,
		Stdout: out, Stderr: stderr, Timeout: s.timeout(), Unset: secretEnv})
	if err != nil {
		return 0, fmt.Errorf("no se pudo ejecutar ssh: %w", err)
	}
	if res.ExitCode == connectExit {
		return res.ExitCode, connectError(srv.Target, errBuf.String(), s.Batch)
	}
	return res.ExitCode, nil
}

func (s SSH) timeout() time.Duration {
	if s.Timeout > 0 {
		return s.Timeout
	}
	return DefaultTimeout
}

// connectError explica un fallo de ssh sin repetir nada que no sea su
// propio mensaje (saneado).
func connectError(target, stderr string, batch bool) error {
	hint := "revisa el nombre del servidor y que ssh " + target + " funcione en una terminal"
	switch {
	case strings.Contains(stderr, "Host key verification failed"),
		strings.Contains(stderr, "REMOTE HOST IDENTIFICATION HAS CHANGED"):
		hint = "la huella del servidor no está en known_hosts o ha cambiado: conéctate una vez con «ssh " +
			target + "» y compruébala (copysse nunca la acepta por ti)"
	case strings.Contains(stderr, "Permission denied"):
		hint = "ssh no pudo autenticarse en " + target
		if batch {
			hint += " (con --json no se pide contraseña: usa una llave o ssh-agent)"
		}
	}
	if last := lastLine(stderr); last != "" {
		hint += " [ssh: " + text.Trunc(text.Sanitize(last), 160) + "]"
	}
	return fmt.Errorf("%w: %s", app.ErrConnect, hint)
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// capped guarda como mucho max bytes (el resto se descarta).
type capped struct {
	buf *bytes.Buffer
	max int
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.max - c.buf.Len(); room > 0 {
		if len(p) < room {
			room = len(p)
		}
		c.buf.Write(p[:room])
	}
	return len(p), nil
}

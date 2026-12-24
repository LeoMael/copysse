// Package remote es el único sitio que lanza ssh (docs/SERVIDOR.md §6): el
// ssh del sistema con su known_hosts (nunca StrictHostKeyChecking=no), "--"
// delante del destino, los argumentos de la orden remota citados con Quote
// y los datos solo por stdin y stdout. Con Batch (--json) no pregunta nada.
// Nunca reenvía nada (agente, X11, puertos, ni los de ~/.ssh/config), solo
// pasa a ssh las variables de envAllow y da por caído un servidor que no
// responde.
package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/askpass"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// DefaultTimeout limita una orden remota (subidas grandes incluidas).
const DefaultTimeout = 30 * time.Minute

// hardening va en cada ssh, delante de lo demás (las opciones de la línea
// de órdenes ganan a ~/.ssh/config): sin reenvío del agente ni de X11, sin
// ningún reenvío de puertos ni túnel (tampoco los de la configuración), sin
// LocalCommand, y un servidor que no contesta se da por caído (10 s para
// conectar; sin respuesta durante 3 × 15 s) en lugar de esperar sin fin.
var hardening = []string{"-a", "-x",
	"-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no", "-o", "ForwardX11=no", "-o", "Tunnel=no",
	"-o", "PermitLocalCommand=no",
	"-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3"}

// noMux: ni crea ni usa un socket de multiplexado (tampoco uno de
// ~/.ssh/config). Es lo de Exec: la conexión del administrador en
// `server setup` nunca deja una conexión maestra viva.
var noMux = []string{"-o", "ControlMaster=no", "-o", "ControlPath=none"}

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
	// ControlDir, fuera de Windows, multiplexa las conexiones de
	// ExecShared con un socket por servidor en esa carpeta (0700); "" =
	// sin multiplexar. Exec nunca multiplexa.
	ControlDir string
	// Stderr recibe los mensajes de ssh y del servidor; nil = se capturan
	// para explicar un fallo de conexión.
	Stderr io.Writer
	// Timeout por orden (0 = DefaultTimeout).
	Timeout time.Duration
	// Masters, si no es nil, apunta los servidores de ExecShared para poder
	// cerrar sus conexiones maestras (Masters.Stop).
	Masters *Masters
	// Offers, si no es nil, son las contraseñas ofrecidas (Offer): con una
	// para el servidor, ssh la pide por askpass en lugar de ir con BatchMode.
	Offers *Offers
	// Persist es lo que vive sin uso una conexión maestra (0 = 60 s).
	Persist time.Duration
}

var _ interface {
	Exec(context.Context, domain.Server, []string, io.Reader, io.Writer) (int, error)
	ExecShared(context.Context, domain.Server, []string, io.Reader, io.Writer) (int, error)
} = SSH{}

// multiplexes: ExecShared deja una conexión maestra.
func (s SSH) multiplexes() bool { return s.ControlDir != "" && runtime.GOOS != "windows" }

func (s SSH) bin() string {
	if s.Bin == "" {
		return "ssh"
	}
	return s.Bin
}

// Args es el argv de ssh tras el binario (el de Exec, sin multiplexar):
// las opciones, "--" delante del destino (para que ssh nunca lo lea como
// una opción ni busque más opciones detrás) y la orden remota ya citada.
func (s SSH) Args(target string, argv []string) []string {
	return s.argsFor(domain.Server{Target: target}, argv, false)
}

// argsFor es Args con la llave propia del servidor, si la tiene (-i y
// IdentitiesOnly: ssh no prueba otras llaves), y multiplexado si shared.
func (s SSH) argsFor(srv domain.Server, argv []string, shared bool) []string {
	out := append(s.options(shared, s.Offers.get(srv)), portArgs(srv)...)
	if srv.Identity != "" {
		out = append(out, "-i", srv.Identity, "-o", "IdentitiesOnly=yes")
	}
	out = append(out, "--", srv.Target)
	return append(out, QuoteAll(argv)...)
}

func (s SSH) options(shared bool, offer *askpass.Broker) []string {
	out := append([]string{}, hardening...)
	if s.NoPTY {
		out = append(out, "-T")
	}
	switch {
	case offer != nil:
		out = append(out, offerArgs(offer)...)
	case s.Batch:
		out = append(out, "-o", "BatchMode=yes")
	}
	if !shared || !s.multiplexes() {
		return append(out, noMux...)
	}
	return append(out, "-o", "ControlMaster=auto", "-o", "ControlPersist="+s.persist(),
		"-o", "ControlPath="+s.ControlDir+"/%C")
}

func (s SSH) persist() string {
	if s.Persist < time.Second {
		return "60"
	}
	return strconv.Itoa(int(s.Persist / time.Second))
}

// AttachArgv es la orden entera (con "ssh" delante) para que el usuario se
// enganche a una sesión interactiva del servidor: con terminal (-t), sin
// BatchMode (puede tener que preguntar), sin multiplexar y con el mismo
// endurecimiento que Exec, para que nada del servidor (el agente que corre
// allí) pueda usar el agente ssh ni otros reenvíos de este equipo aunque
// ~/.ssh/config los pida.
func AttachArgv(srv domain.Server, argv []string) []string {
	out := append(append([]string{"ssh"}, hardening...), "-t")
	out = append(append(out, noMux...), portArgs(srv)...)
	if srv.Identity != "" {
		out = append(out, "-i", srv.Identity, "-o", "IdentitiesOnly=yes")
	}
	return append(append(out, "--", srv.Target), QuoteAll(argv)...)
}

// Describe es la línea de comandos que ejecutará Exec (nunca lleva datos).
func (s SSH) Describe(target string, argv []string) string {
	return strings.Join(append([]string{s.bin()}, s.Args(target, argv)...), " ")
}

// Exec ejecuta argv en el servidor con in como entrada y out como salida,
// sin multiplexar. Devuelve el código de salida de la orden remota; si ssh
// no pudo conectar (255), el error es app.ErrConnect con una pista en
// castellano.
func (s SSH) Exec(ctx context.Context, srv domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	return s.exec(ctx, srv, argv, in, out, false)
}

// ExecShared es Exec multiplexado con ControlDir (las órdenes del almacén
// con el usuario dedicado: una conexión maestra sirve a las siguientes
// durante 60 s, siempre con las opciones de hardening).
func (s SSH) ExecShared(ctx context.Context, srv domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	return s.exec(ctx, srv, argv, in, out, true)
}

func (s SSH) exec(ctx context.Context, srv domain.Server, argv []string, in io.Reader, out io.Writer, shared bool) (int, error) {
	if err := domain.ValidSSHTarget(srv.Target); err != nil {
		return 0, err
	}
	if err := errors.Join(domain.ValidIdentityPath(srv.Identity), domain.ValidPort(srv.Port)); err != nil {
		return 0, err
	}
	var errBuf bytes.Buffer
	stderr := s.Stderr
	if stderr == nil {
		stderr = &capped{buf: &errBuf, max: 16 << 10}
	}
	if shared && s.multiplexes() {
		s.Masters.add(srv)
	}
	if in == nil {
		in = bytes.NewReader(nil)
	}
	offer := s.Offers.get(srv)
	var env []string
	if offer != nil {
		env = offer.Env()
	}
	res, err := withAllowedEnv(s.Runner).Run(ctx, sys.Cmd{Bin: s.bin(), Args: s.argsFor(srv, argv, shared), Env: env, Stdin: in,
		Stdout: out, Stderr: stderr, Timeout: s.timeout(), KeepChildren: true})
	if err != nil {
		return 0, fmt.Errorf("no se pudo ejecutar ssh: %w", err)
	}
	if res.ExitCode == connectExit {
		if err := authError(srv.Target, errBuf.String(), offer); err != nil {
			return res.ExitCode, err
		}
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

// passwordNeeded: el servidor pide una contraseña que no se dio.
func passwordNeeded(target string) error {
	base := fmt.Sprintf("%v de %s", app.ErrNeedsPassword, text.Sanitize(target))
	return app.WithSteps(fmt.Errorf("%w de %s: usa una llave, o conecta con --password-stdin", app.ErrNeedsPassword,
		text.Sanitize(target)), base)
}

// ExecKeyOnly es Exec con una conexión nueva en la que solo vale la llave del
// servidor: nunca la contraseña.
func (s SSH) ExecKeyOnly(ctx context.Context, srv domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	s.Batch, s.Offers = true, nil
	return s.exec(ctx, srv, argv, in, out, false)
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
	case strings.Contains(stderr, "Connection reset by"), strings.Contains(stderr, "Connection closed by"):
		hint = "el servidor cortó la conexión: si hubo intentos fallidos, puede que la limite un rato; espera un minuto y repite"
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

// Attach ejecuta con la terminal del usuario una orden de AttachArgv y espera
// a que salga de la sesión. Solo pasa a ssh las variables de envAllow.
func Attach(ctx context.Context, argv []string) error {
	if len(argv) < 2 || argv[0] != "ssh" {
		return fmt.Errorf("no es una orden de ssh")
	}
	return withAllowedEnv(sys.Runner{}).RunInteractive(ctx, sys.Cmd{Bin: argv[0], Args: argv[1:]})
}

package remote

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/askpass"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Offers son las contraseñas ofrecidas para las conexiones de ahora mismo,
// una por servidor. El valor cero sirve; se comparte con un puntero.
type Offers struct {
	// Self es el programa que hace de askpass ("" = este).
	Self string

	mu      sync.Mutex
	open    map[string]*askpass.Broker
	checked bool
	able    bool
}

var _ app.SSHPasswords = SSH{}

// serverKey distingue conexiones: dos puertos del mismo equipo son dos.
func serverKey(s domain.Server) string { return s.Target + "|" + strconv.Itoa(s.Port) }

func (o *Offers) get(s domain.Server) *askpass.Broker {
	if o == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.open[serverKey(s)]
}

func (o *Offers) set(s domain.Server, b *askpass.Broker) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.open == nil {
		o.open = map[string]*askpass.Broker{}
	}
	o.open[serverKey(s)] = b
}

func (o *Offers) drop(s domain.Server, b *askpass.Broker) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.open[serverKey(s)] == b {
		delete(o.open, serverKey(s))
	}
}

// Offer prepara la respuesta a lo que ssh pregunte al conectar con srv, hasta
// release (app.SSHPasswords).
func (s SSH) Offer(ctx context.Context, srv domain.Server, o app.SSHOffer) (func(), error) {
	if s.Offers == nil || !s.canAskpass(ctx) {
		return nil, app.ErrAskpassUnsupported
	}
	if err := srv.Validate(); err != nil {
		return nil, err
	}
	dest, ok := s.resolve(ctx, srv)
	if !ok {
		dest = plainDest(srv)
	}
	keys := dest.Identity
	if srv.Identity != "" {
		keys = []string{srv.Identity}
	}
	host := dest.HostName
	if dest.keyAlias != "" {
		host = dest.keyAlias
	}
	b, err := askpass.Listen(s.Offers.Self, askpass.Offer{User: dest.User, Host: host, Keys: keys,
		Password: o.Password, KeyPass: o.KeyPassphrase, HostKeys: o.HostKeys}, s.socketDirs()...)
	if err != nil {
		return nil, err
	}
	s.Offers.set(srv, b)
	return func() {
		s.Offers.drop(srv, b)
		b.Close()
	}, nil
}

// socketDirs son las carpetas donde puede ir el socket, por orden.
func (s SSH) socketDirs() []string {
	if s.ControlDir != "" {
		return []string{s.ControlDir, os.TempDir()}
	}
	dirs := []string{os.TempDir()}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		run := filepath.Join(d, "copysse", "run")
		if os.MkdirAll(run, 0o700) == nil {
			dirs = append([]string{run}, dirs...)
		}
	}
	return dirs
}

var sshVersionRe = regexp.MustCompile(`OpenSSH(?:_for_Windows)?_(\d+)\.(\d+)`)

// canAskpass: SSH_ASKPASS_REQUIRE existe desde OpenSSH 8.4. Se mira una vez.
func (s SSH) canAskpass(ctx context.Context) bool {
	o := s.Offers
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.checked {
		return o.able
	}
	out, err := withAllowedEnv(s.Runner).Run(ctx, sys.Cmd{Bin: s.bin(), Args: []string{"-V"}, Timeout: 5 * time.Second})
	if err != nil {
		return false
	}
	o.checked, o.able = true, askpassVersion(string(out.Stderr)+string(out.Stdout))
	return o.able
}

func askpassVersion(v string) bool {
	m := sshVersionRe.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return major > 8 || major == 8 && minor >= 4
}

// offerArgs son las opciones de ssh con una oferta: una sola pregunta por
// método y, si se ofrece la frase de una llave, ningún método con el que el
// servidor pueda imitar esa pregunta.
func offerArgs(b *askpass.Broker) []string {
	out := []string{"-o", "NumberOfPasswordPrompts=1"}
	password, keyPass := b.Offers()
	if keyPass {
		out = append(out, "-o", "KbdInteractiveAuthentication=no")
	}
	if keyPass && !password {
		out = append(out, "-o", "PasswordAuthentication=no")
	}
	return out
}

// authError explica un fallo de autenticación: qué faltó o qué no valió. nil
// si el fallo es otro (lo explica connectError).
func authError(target, stderr string, b *askpass.Broker) error {
	denied := strings.Contains(stderr, "Permission denied")
	if b == nil {
		if denied && (strings.Contains(stderr, "password") || strings.Contains(stderr, "keyboard-interactive")) {
			return passwordNeeded(target)
		}
		return nil
	}
	seen := b.Seen()
	switch {
	case seen.Unknown != nil:
		return &app.HostKeyUnknown{Host: text.Trunc(text.Sanitize(seen.Unknown.Host), 200), KeyType: text.Sanitize(seen.Unknown.Type),
			Fingerprint: seen.Unknown.Fingerprint}
	case !denied:
		return nil
	case seen.NeedsKeyPass && !seen.Answered:
		return app.ErrNeedsKeyPassphrase
	case seen.Answered:
		return app.ErrWrongPassword
	case seen.NeedsPassword:
		return passwordNeeded(target)
	}
	return nil
}

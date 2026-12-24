// Package hub es el almacén de copysse en un servidor SSH propio
// (docs/SERVIDOR.md §2): un único script POSIX embebido (hub.sh) que se
// ejecuta por ssh como `sh -c '<script>' hub ORDEN CARPETA ARGS`, con los
// argumentos validados aquí (y otra vez en el script) y los datos solo por
// stdin y stdout. El servidor nunca descifra nada: todo lo que se sube ya
// va cifrado con age y se comprueba por sha256 al bajarlo.
package hub

import (
	"bytes"
	"context"
	_ "embed" // hub.sh
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

//go:embed hub.sh
var hubSource string

var script = compact(hubSource)

// mark es la línea que el script escribe antes de sus datos: lo que la
// shell de login del servidor imprima antes (un .bashrc ruidoso) se descarta.
const mark = "@@copysse-hub-1@@\n"

// DefaultLockWait es cuánto se espera al candado antes del código 7.
const DefaultLockWait = 15 * time.Second

// Límites de lo que se acepta del servidor.
const (
	maxIndex  = 64 << 20
	maxKey    = 64 << 10
	maxCred   = 8 << 20
	maxSmall  = 1 << 20
	maxObject = 4 << 30  // un objeto
	maxFetch  = 16 << 30 // todos los de un FetchObjects
)

// Exec ejecuta una orden en el servidor (lo implementa infra/remote, el
// único sitio que lanza ssh) sin multiplexar.
type Exec interface {
	Exec(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (int, error)
}

// sharedExec es opcional: Exec multiplexado (remote.SSH.ExecShared). Solo
// lo usan las órdenes del almacén (call), que entran con el usuario
// dedicado; las del administrador (setup.go) van por Exec y nunca dejan una
// conexión maestra viva.
type sharedExec interface {
	ExecShared(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (int, error)
}

// Client habla con el almacén de un servidor.
type Client struct {
	SSH Exec
	// LockWait es la espera máxima al candado (0 = DefaultLockWait).
	LockWait time.Duration
}

var (
	_ app.HubReader = Client{}
	_ app.HubWriter = Client{}
	_ app.HubAdmin  = Client{}
	_ app.HubCreds  = Client{}
	_ app.HubProber = Client{}

	_ app.WorkspaceAdmin = Client{}
)

// Códigos de salida de hub.sh.
const (
	exitUsage    = 10
	exitMissing  = 11
	exitExists   = 12
	exitStale    = 13
	exitLocked   = 14
	exitUpload   = 15
	exitNoObject = 16
	exitNotHub   = 17
	exitBadHead  = 18
	exitNoRoom   = 19 // la subida dejaría menos de 1 GiB libre en el disco
	exitFull     = 20 // la subida pasaría del tope del almacén del grupo
	exitNoTool   = 127
)

// call ejecuta op y deja en out lo que el script escribió tras la marca.
func (c Client) call(ctx context.Context, s domain.Server, op string, args []string, in io.Reader, out io.Writer) error {
	argv, err := storeArgv(s, op, args)
	if err != nil {
		return err
	}
	mw := &markWriter{dst: out}
	code, err := c.storeExec(ctx, s, argv, in, mw)
	if err != nil {
		return err
	}
	if code != 0 {
		return exitError(op, code)
	}
	if mw.err != nil {
		return mw.err
	}
	if !mw.seen {
		return errors.New("el servidor no respondió como se esperaba (¿la shell de login no es sh, bash, zsh ni fish?)")
	}
	return nil
}

// storeArgv es la orden remota: el script entero con la carpeta del almacén
// o, en el usuario de un grupo, solo la orden para su puerta.
func storeArgv(s domain.Server, op string, args []string) ([]string, error) {
	if s.Team != "" {
		return teamCallArgv(op, args)
	}
	if err := domain.ValidHubDir(s.Hub()); err != nil {
		return nil, err
	}
	return append([]string{"sh", "-c", script, "hub", op, s.Hub()}, args...), nil
}

// storeExec ejecuta una orden del almacén, multiplexada si SSH lo permite.
func (c Client) storeExec(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (int, error) {
	if sh, ok := c.SSH.(sharedExec); ok {
		return sh.ExecShared(ctx, s, argv, in, out)
	}
	return c.SSH.Exec(ctx, s, argv, in, out)
}

// small ejecuta op y devuelve su salida (como mucho limit bytes).
func (c Client) small(ctx context.Context, s domain.Server, op string, args []string, in io.Reader, limit int) ([]byte, error) {
	lw := &limitWriter{max: limit}
	if err := c.call(ctx, s, op, args, in, lw); err != nil {
		return nil, err
	}
	if lw.over {
		return nil, fmt.Errorf("%w: la respuesta del servidor es demasiado grande", app.ErrIntegrity)
	}
	return lw.buf.Bytes(), nil
}

func (c Client) lockWait() string {
	w := c.LockWait
	if w <= 0 {
		w = DefaultLockWait
	}
	return strconv.Itoa(int(w.Round(time.Second) / time.Second))
}

const fullMsg = "el almacén del grupo llegó a su tope de tamaño: no se cambió nada. Quien administra el servidor " +
	"puede subir el tope"

// exitErrors son los códigos del script con un error fijo.
var exitErrors = map[int]error{
	exitMissing: fmt.Errorf("%w (el almacén o el espacio)", app.ErrHubMissing),
	exitExists:  app.ErrHubExists,
	exitStale:   app.ErrHubStale,
	exitLocked:  app.ErrHubLocked,
	exitUpload:  app.ErrUploadRejected,
	exitNotHub:  errors.New("esa carpeta del servidor no es un almacén de copysse: no la borro"),
	exitBadHead: fmt.Errorf("%w: HEAD del servidor está dañado", app.ErrIntegrity),
	exitNoRoom: errors.New("no queda sitio en el disco del servidor: cada subida tiene que dejar al menos 1 GiB libre, " +
		"contando las demás subidas en curso. No se cambió nada; libera espacio en el servidor o inténtalo más tarde"),
	exitFull: app.WithSteps(errors.New(fullMsg+" (server setup --team … --max-store)"), fullMsg),
	exitNoTool: app.WithSteps(fmt.Errorf("%w: falta una orden básica en el servidor (mira copysse server check)",
		app.ErrEnvIncomplete), "falta una orden básica en el servidor", app.StepServers),
}

// exitError traduce el código del script.
func exitError(op string, code int) error {
	if err, ok := exitErrors[code]; ok {
		return err
	}
	switch code {
	case exitNoObject:
		if op == "take" || op == "untake" {
			return app.ErrDeliveryGone
		}
		if strings.HasPrefix(op, "pair") {
			return app.ErrPairGone
		}
		return app.ErrObjectGone
	case exitUsage:
		return fmt.Errorf("%w: el servidor rechazó la orden %s", app.ErrMisconfig, op)
	}
	return fmt.Errorf("el servidor respondió con el código %d a %s", code, op)
}

// markWriter descarta lo anterior a la marca y pasa el resto a dst. Si dst
// falla, guarda el error y sigue aceptando bytes (para no bloquear ssh).
type markWriter struct {
	dst  io.Writer
	pre  []byte
	seen bool
	err  error
}

func (m *markWriter) Write(p []byte) (int, error) {
	n := len(p)
	if !m.seen {
		m.pre = append(m.pre, p...)
		i := markIndex(m.pre)
		if i < 0 {
			if keep := len(mark); len(m.pre) > 64<<10 {
				m.pre = append([]byte(nil), m.pre[len(m.pre)-keep:]...)
			}
			return n, nil
		}
		m.seen = true
		p, m.pre = m.pre[i+len(mark):], nil
	}
	if m.err == nil && len(p) > 0 {
		if _, err := m.dst.Write(p); err != nil {
			m.err = err
		}
	}
	return n, nil
}

// markIndex busca la marca al principio de una línea.
func markIndex(b []byte) int {
	for off := 0; ; {
		i := bytes.Index(b[off:], []byte(mark))
		if i < 0 {
			return -1
		}
		if at := off + i; at == 0 || b[at-1] == '\n' {
			return at
		}
		off += i + 1
	}
}

// limitWriter guarda como mucho max bytes.
type limitWriter struct {
	buf  bytes.Buffer
	max  int
	over bool
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.buf.Len()+len(p) > l.max {
		l.over = true
		return len(p), nil
	}
	return l.buf.Write(p)
}

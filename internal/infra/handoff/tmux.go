package handoff

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Tmux es app.Tmux con el socket propio de copysse y sin configuración
// (tmux -L copysse -f /dev/null): nunca toca las sesiones del usuario ni
// las de SSHorus. Todo por argv: tmux ejecuta la orden sin una shell.
type Tmux struct {
	Bin    string // "" = tmux
	Runner sys.Runner
}

var _ app.Tmux = Tmux{}

// safeArg: lo que va en la orden de tmux (rutas y argumentos) solo lleva
// caracteres que ninguna shell interpreta, por si un tmux antiguo la juntara
// en una línea.
var safeArg = regexp.MustCompile(`^[A-Za-z0-9/._+=:@,-]+$`)

func (t Tmux) bin() string {
	if t.Bin == "" {
		return "tmux"
	}
	return t.Bin
}

func (t Tmux) run(ctx context.Context, args ...string) (string, int, error) {
	full := append([]string{"-L", domain.TmuxSocket, "-f", "/dev/null"}, args...)
	out, err := t.Runner.Run(ctx, sys.Cmd{Bin: t.bin(), Args: full, Timeout: 30 * time.Second, MaxOutput: 1 << 20})
	if err != nil {
		return "", 0, err
	}
	return strings.TrimSpace(string(out.Stdout)), out.ExitCode, nil
}

// Start crea la sesión name en dir con argv (200×50) y deja el panel a la
// vista al terminar (remain-on-exit), para ver el código de salida.
func (t Tmux) Start(ctx context.Context, name, dir string, argv []string) error {
	if err := domain.ValidTmuxName(name); err != nil {
		return err
	}
	for _, a := range append([]string{dir}, argv...) {
		if !safeArg.MatchString(a) {
			return fmt.Errorf("argumento no válido para tmux: %q", a)
		}
	}
	args := append([]string{"new-session", "-d", "-s", name, "-c", dir, "-x", "200", "-y", "50", "--"}, argv...)
	args = append(args, ";", "set-window-option", "-t", name, "remain-on-exit", "on")
	_, code, err := t.run(ctx, args...)
	if err == nil && code != 0 {
		err = fmt.Errorf("tmux no pudo crear la sesión %s (código %d)", name, code)
	}
	return err
}

// Pane dice si la sesión existe, si su panel terminó (con su código) y
// cuándo tuvo actividad por última vez.
func (t Tmux) Pane(ctx context.Context, name string) (app.TmuxPane, error) {
	if err := domain.ValidTmuxName(name); err != nil {
		return app.TmuxPane{}, err
	}
	out, code, err := t.run(ctx, "list-panes", "-t", "="+name+":", "-F", "#{pane_dead} #{pane_dead_status} #{window_activity}")
	if errors.Is(err, sys.ErrNotInstalled) {
		return app.TmuxPane{}, err
	}
	if err != nil || code != 0 || out == "" {
		return app.TmuxPane{}, nil // no hay servidor tmux o no hay esa sesión
	}
	return parsePane(strings.Split(out, "\n")[0]), nil
}

func parsePane(line string) app.TmuxPane {
	f := strings.Fields(line)
	p := app.TmuxPane{Exists: true}
	if len(f) > 0 {
		p.Dead = f[0] == "1"
	}
	if len(f) > 2 {
		p.ExitCode, _ = strconv.Atoi(f[1])
		f = append(f[:1], f[2:]...)
	}
	if len(f) > 1 {
		if n, err := strconv.ParseInt(f[1], 10, 64); err == nil && n > 0 {
			p.LastActivity = time.Unix(n, 0).UTC()
		}
	}
	return p
}

// keyRe: las teclas que se envían son nombres de tmux (C-c, Enter…).
var keyRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,16}$`)

// SendKeys envía teclas al panel de la sesión.
func (t Tmux) SendKeys(ctx context.Context, name string, keys []string) error {
	if err := domain.ValidTmuxName(name); err != nil {
		return err
	}
	for _, k := range keys {
		if !keyRe.MatchString(k) {
			return fmt.Errorf("tecla no válida: %q", k)
		}
		if _, code, err := t.run(ctx, "send-keys", "-t", "="+name+":", k); err != nil || code != 0 {
			return fmt.Errorf("enviar %s a %s: %v", k, name, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	return nil
}

// Kill cierra la sesión (no falla si no estaba) y, si era la última del
// socket de copysse, no deja el socket (tidy).
func (t Tmux) Kill(ctx context.Context, name string) error {
	if err := domain.ValidTmuxName(name); err != nil {
		return err
	}
	_, _, err := t.run(ctx, "kill-session", "-t", "="+name)
	if errors.Is(err, sys.ErrNotInstalled) {
		return nil
	}
	if err == nil {
		t.tidy(ctx)
	}
	return err
}

// tidy: sin sesiones, el servidor de tmux de -L copysse se cierra (o se
// cierra aquí, con kill-server), pero tmux deja su socket; se borra si
// nadie escucha en él (staleSocket). Con alguna sesión, nada. Mejor
// esfuerzo: un socket que se queda no lleva datos.
func (t Tmux) tidy(ctx context.Context) {
	out, code, err := t.run(ctx, "list-sessions", "-F", "#{session_name}")
	if err != nil || code == 0 && out != "" {
		return
	}
	if code == 0 {
		_, _, _ = t.run(ctx, "kill-server")
	}
	removeStaleSocket(socketPath(domain.TmuxSocket))
}

package claude

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Generación automática del token (app.TokenAutoGenerator, EXPERIMENTAL):
// `claude setup-token` corre en una pseudoterminal; copysse ofrece abrir la
// URL que muestra, pide el código si Claude lo pide y recoge el token de la
// salida. El token y la salida nunca se muestran ni se registran.

// Límites de la generación automática.
const (
	tokenAutoTimeout = 10 * time.Minute
	pasteDelay       = 150 * time.Millisecond // entre el código y el Intro
)

var _ app.TokenAutoGenerator = (*Tool)(nil)

// GenerateTokenAuto ejecuta `claude setup-token` en una pseudoterminal y
// devuelve el token que muestra. Si no aparece en 10 minutos, la
// pseudoterminal falla o Claude termina sin mostrarlo, el error envuelve
// app.ErrFallback (conviene el método manual).
func (t *Tool) GenerateTokenAuto(ctx context.Context, _ domain.Account, ui app.TokenFlowUI) (string, error) {
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s := &autoSession{ui: ui, ctx: rctx, cancel: cancel, flow: newTokenFlow()}
	ui.Progress(ctx, "Iniciando `"+t.binLabel()+" setup-token`…")
	err := t.opt.Runner.RunPTY(rctx, sys.Cmd{Bin: t.opt.Bin, Args: []string{"setup-token"}, Env: ptyEnv(),
		Timeout: t.autoLimit()}, s.handle)
	s.stopInput()
	if tok := s.finalToken(); tok != "" {
		return tok, nil
	}
	return "", t.autoError(ctx, s.failure(), err)
}

func (t *Tool) autoLimit() time.Duration {
	if t.autoTimeout > 0 {
		return t.autoTimeout
	}
	return tokenAutoTimeout
}

// minutes escribe d en minutos (o tal cual si es menos de uno).
func minutes(d time.Duration) string {
	if d < time.Minute {
		return d.String()
	}
	return strconv.Itoa(int(d.Minutes())) + " minutos"
}

func (t *Tool) binLabel() string {
	return strings.TrimSuffix(strings.TrimSuffix(filepath.Base(t.opt.Bin), ".exe"), ".cmd")
}

// ptyEnv es el entorno de la pseudoterminal: una terminal corriente, ancha
// (para que Claude no parta la URL ni el token) y sin colores.
func ptyEnv() []string {
	return []string{"TERM=xterm-256color", "COLUMNS=" + strconv.Itoa(sys.PTYCols), "LINES=" + strconv.Itoa(sys.PTYRows),
		"NO_COLOR=1", "FORCE_COLOR=0"}
}

// autoError traduce el final sin token. Nunca lleva salida de Claude.
func (t *Tool) autoError(ctx context.Context, failed, err error) error {
	bin := t.binLabel()
	switch {
	case failed != nil:
		return failed
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, sys.ErrNotInstalled):
		return fmt.Errorf("no encontré `%s` en el PATH: instala Claude Code en este equipo", bin)
	case errors.Is(err, sys.ErrTimeout):
		return fmt.Errorf("no apareció la llave en %s: %w", minutes(t.autoLimit()), app.ErrFallback)
	case err != nil:
		return fmt.Errorf("`%s setup-token` no terminó bien (%w): %w", bin, err, app.ErrFallback)
	}
	return fmt.Errorf("`%s setup-token` terminó sin mostrar la llave: %w", bin, app.ErrFallback)
}

// autoSession es una ejecución de GenerateTokenAuto en curso.
type autoSession struct {
	ui     app.TokenFlowUI
	ctx    context.Context
	cancel context.CancelFunc

	// login: es `claude auth login` (no se espera ninguna llave; termina
	// cuando termina el programa).
	login bool

	mu          sync.Mutex
	flow        *tokenFlow
	token       string
	failed      error              // la UI falló o se canceló una pregunta
	cancelInput context.CancelFunc // pregunta en curso (nil = ninguna)
	wg          sync.WaitGroup
}

// handle es el sys.PTYHandler: lee la salida y actúa.
func (s *autoSession) handle(chunk string, in io.Writer) error {
	s.mu.Lock()
	a := s.flow.feed(chunk, false)
	if s.login {
		a.token = ""
	}
	if a.token != "" {
		s.token = a.token
		if s.cancelInput != nil {
			s.cancelInput() // ya no hace falta el código
		}
	}
	s.mu.Unlock()
	if a.token != "" {
		s.ui.Progress(s.ctx, "Llave recibida; guardándola…")
		return sys.ErrPTYDone
	}
	if a.openURL != "" {
		s.ui.Progress(s.ctx, "Aprueba el acceso en el navegador…")
		// La UI solo muestra la URL (claude ya abre el navegador); si no es
		// https no se muestra, y no es un fallo.
		_ = s.ui.OpenURL(s.ctx, a.openURL)
	}
	if a.ask != "" {
		s.ask(a.ask, in)
	}
	return nil
}

// ask pide el código en otra goroutine (Claude puede seguir solo, si el
// navegador vuelve a él, y entonces la pregunta se retira) y lo escribe en
// la terminal seguido de Intro. Si la UI falla o se cancela, se detiene
// todo.
func (s *autoSession) ask(prompt string, in io.Writer) {
	ictx, cancel := context.WithCancel(s.ctx)
	s.mu.Lock()
	s.cancelInput = cancel
	s.mu.Unlock()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		v, err := s.ui.Input(ictx, prompt, true)
		switch {
		case err != nil && ictx.Err() == nil:
			s.fail(fmt.Errorf("pedir el código: %w", err))
		case err == nil && strings.TrimSpace(v) != "":
			s.paste(ictx, in, strings.TrimSpace(v))
		}
		s.mu.Lock()
		s.flow.answered()
		s.mu.Unlock()
	}()
}

// paste escribe el código y, tras una pausa (Claude lo trata como pegado),
// el Intro.
func (s *autoSession) paste(ctx context.Context, in io.Writer, code string) {
	if _, err := io.WriteString(in, code); err != nil {
		return
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(pasteDelay):
	}
	if _, err := io.WriteString(in, "\r"); err == nil {
		s.ui.Progress(s.ctx, "Código enviado; esperando la llave…")
	}
}

func (s *autoSession) fail(err error) {
	s.mu.Lock()
	if s.failed == nil {
		s.failed = err
	}
	s.mu.Unlock()
	s.cancel()
}

func (s *autoSession) failure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}

// stopInput retira la pregunta en curso y espera a su goroutine.
func (s *autoSession) stopInput() {
	s.mu.Lock()
	if s.cancelInput != nil {
		s.cancelInput()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

// finalToken es el token encontrado, también uno al final mismo de la
// salida (sin nada detrás).
func (s *autoSession) finalToken() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token == "" && s.failed == nil {
		if a := s.flow.feed("", true); a.token != "" {
			s.token = a.token
		}
	}
	return s.token
}

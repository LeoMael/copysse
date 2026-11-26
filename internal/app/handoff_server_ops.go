package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"copysse/internal/domain"
)

// Esperas de --stop (§5.7, paso 1).
const (
	defaultQuitIdle = 20 * time.Second
	quitMax         = 10 * time.Minute // sin un rato de calma en este tiempo, se deja
	quitExit        = 30 * time.Second // lo que tarda en cerrarse tras las teclas
)

// States es el estado del agente de cada traspaso (§5.6).
func (s *HandoffServer) States(ctx context.Context, hubDir string, ids []string) ([]domain.HandoffLive, error) {
	out := []domain.HandoffLive{}
	for _, id := range ids {
		if err := domain.ValidHandoffID(id); err != nil {
			return nil, usageError("%v", err)
		}
		h, err := s.d.Space.Load(hubDir, id)
		if errors.Is(err, ErrHubMissing) {
			out = append(out, domain.HandoffLive{ID: id, State: domain.HandoffMissing})
			continue
		}
		if err != nil {
			return nil, err
		}
		l, err := s.live(ctx, *h)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func (s *HandoffServer) live(ctx context.Context, h domain.HandoffHere) (domain.HandoffLive, error) {
	pane, err := s.d.Tmux.Pane(ctx, h.Spec.Tmux)
	if err != nil {
		return domain.HandoffLive{}, err
	}
	l := domain.HandoffLive{ID: h.Spec.ID, State: domain.HandoffMissing, LastActivity: pane.LastActivity}
	switch {
	case pane.Exists && pane.Dead:
		code := pane.ExitCode
		l.State, l.ExitCode = domain.HandoffStopped, &code
	case pane.Exists:
		l.State = domain.HandoffRunning
	}
	if l.Changes, err = s.d.Snapshots.Changes(ctx, h); err != nil {
		return l, err
	}
	l.ChatSize = s.chatSize(ctx, h)
	return l, nil
}

// chatSize es el tamaño del registro de la conversación aquí (0 si no se sabe).
func (s *HandoffServer) chatSize(ctx context.Context, h domain.HandoffHere) int64 {
	t, acc, err := s.toolAccount(ctx, h.Spec.Tool, h.Spec.Account)
	if err != nil {
		return 0
	}
	log, err := t.(SessionLogger).SessionLog(ctx, acc, h.Spec.Chat)
	if err != nil {
		return 0
	}
	st, err := s.d.Logs.LogStat(log)
	if err != nil {
		return 0
	}
	return st.Size
}

// Quit cierra el agente con sus teclas cuando lleva QuitIdle sin actividad
// (ya terminó su respuesta) y espera a que se cierre.
func (s *HandoffServer) Quit(ctx context.Context, hubDir, id string) error {
	h, err := s.d.Space.Load(hubDir, id)
	if err != nil {
		return err
	}
	t, _, err := s.toolAccount(ctx, h.Spec.Tool, h.Spec.Account)
	if err != nil {
		return err
	}
	q, ok := As[AgentQuitter](t)
	if !ok {
		return usageError("no sé cerrar %s sin perder nada: engánchate a su sesión y ciérralo tú", h.Spec.Tool)
	}
	if err := s.waitIdle(ctx, h.Spec.Tmux); err != nil {
		return err
	}
	if err := s.d.Tmux.SendKeys(ctx, h.Spec.Tmux, q.QuitKeys()); err != nil {
		return err
	}
	return s.waitExit(ctx, h.Spec.Tmux)
}

func (s *HandoffServer) idle() time.Duration {
	if s.d.QuitIdle > 0 {
		return s.d.QuitIdle
	}
	return defaultQuitIdle
}

func (s *HandoffServer) sleep(d time.Duration) {
	if s.d.Sleep != nil {
		s.d.Sleep(d)
		return
	}
	time.Sleep(d)
}

// waitIdle espera a que el panel lleve un rato sin actividad.
func (s *HandoffServer) waitIdle(ctx context.Context, name string) error {
	for start := clockNow(s.d.Clock); clockNow(s.d.Clock).Sub(start) < quitMax; s.sleep(time.Second) {
		if err := ctx.Err(); err != nil {
			return err
		}
		p, err := s.d.Tmux.Pane(ctx, name)
		if err != nil || !p.Exists || p.Dead {
			return err
		}
		if !p.LastActivity.IsZero() && clockNow(s.d.Clock).Sub(p.LastActivity) >= s.idle() {
			return nil
		}
	}
	return fmt.Errorf("%w: el agente no paró de escribir en %s", ErrHubLocked, quitMax)
}

func (s *HandoffServer) waitExit(ctx context.Context, name string) error {
	for start := clockNow(s.d.Clock); clockNow(s.d.Clock).Sub(start) < quitExit; s.sleep(time.Second) {
		p, err := s.d.Tmux.Pane(ctx, name)
		if err != nil || !p.Exists || p.Dead {
			return err
		}
	}
	return fmt.Errorf("%w: el agente no se cerró", ErrHubLocked)
}

// Pack escribe en w la vuelta: la foto de la carpeta de trabajo y la
// conversación (con la memoria). Con el agente en marcha, código 7.
func (s *HandoffServer) Pack(ctx context.Context, hubDir, id string, w io.Writer) error {
	h, err := s.d.Space.Load(hubDir, id)
	if err != nil {
		return err
	}
	l, err := s.live(ctx, *h)
	if err != nil {
		return err
	}
	if l.State == domain.HandoffRunning {
		return fmt.Errorf("%w: el agente sigue en marcha", ErrHubLocked)
	}
	dir, done, err := s.d.Space.Scratch(hubDir, id)
	if err != nil {
		return err
	}
	defer done()
	back, err := s.d.Snapshots.Pack(ctx, *h, filepath.Join(dir, PartBack))
	if err != nil {
		return err
	}
	chat := filepath.Join(dir, PartChat)
	req := ExportRequest{IDs: []string{h.Spec.Chat}, ProjectCwd: h.Cwd, WithMemory: true, Output: chat}
	if _, err := s.d.Sessions.ExportSessions(ctx, Target{Tool: h.Spec.Tool, Account: h.Spec.Account}, req, approved{}); err != nil {
		return fmt.Errorf("empaquetar la conversación: %w", err)
	}
	return s.d.Wire.Write(w, back, []WirePart{{Name: PartBack, Path: filepath.Join(dir, PartBack)}, {Name: PartChat, Path: chat}})
}

// Clean deja el servidor sin el traspaso: la sesión tmux, la carpeta de
// trabajo (con los --with-file), la conversación y la llave. Con keepAuth
// la llave pasa a la cuenta de aquí (como `auth token install`).
func (s *HandoffServer) Clean(ctx context.Context, hubDir, id string, keepAuth bool) error {
	h, err := s.d.Space.Load(hubDir, id)
	if errors.Is(err, ErrHubMissing) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.clean(ctx, hubDir, *h, keepAuth)
}

func (s *HandoffServer) clean(ctx context.Context, hubDir string, h domain.HandoffHere, keepAuth bool) error {
	if err := s.d.Tmux.Kill(ctx, h.Spec.Tmux); err != nil {
		return err
	}
	if err := s.d.Space.RemoveWork(h.Spec.Work); err != nil {
		return err
	}
	if err := s.purgeChat(ctx, h); err != nil {
		return err
	}
	if keepAuth && h.Token {
		if err := s.keepToken(ctx, hubDir, h); err != nil {
			return err
		}
	}
	return s.d.Space.Remove(hubDir, h.Spec.ID)
}

// purgeChat borra la conversación de la cuenta de aquí (estaba en claro).
func (s *HandoffServer) purgeChat(ctx context.Context, h domain.HandoffHere) error {
	t, acc, err := s.toolAccount(ctx, h.Spec.Tool, h.Spec.Account)
	if err != nil {
		return err
	}
	p, ok := As[SessionPurger](t)
	if !ok {
		return nil
	}
	files, err := p.SessionFiles(ctx, acc, h.Spec.Chat)
	if err != nil {
		return err
	}
	return s.d.Space.Purge(acc.Home, files)
}

func (s *HandoffServer) keepToken(ctx context.Context, hubDir string, h domain.HandoffHere) error {
	tok, err := s.d.Space.Token(hubDir, h.Spec.ID)
	if err != nil || tok == "" {
		return err
	}
	_, err = s.d.Auth.InstallToken(ctx, Target{Tool: h.Spec.Tool, Account: h.Spec.Account}, tok)
	return err
}

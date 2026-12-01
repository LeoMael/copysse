package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// maxThere es cuántos traspasos y cuántos agentes se enseñan como mucho.
const maxThere = 200

// List son los traspasos que hay en este servidor, los hiciera el equipo que
// los hiciera, y los agentes abiertos por este usuario (`handoff list`). Que
// uno no se pueda mirar no tapa a los demás.
func (s *HandoffServer) List(ctx context.Context, hubDir string) (*domain.RemoteThere, error) {
	list, err := s.d.Space.List(hubDir)
	if err != nil {
		return nil, err
	}
	out := &domain.RemoteThere{Handoffs: []domain.HandoffThere{}, Agents: s.agents(ctx)}
	for _, h := range list[:min(len(list), maxThere)] {
		t := domain.HandoffThere{ID: h.Spec.ID, Tool: h.Spec.Tool, Chat: h.Spec.Chat, Account: h.Spec.Account, Work: h.Spec.Work,
			Cwd: h.Cwd, Tmux: h.Spec.Tmux, From: h.Spec.From, Started: h.StartedAt}
		live, err := s.live(ctx, h)
		if err != nil {
			t.LiveErr = text.Trunc(text.Sanitize(err.Error()), 200)
		}
		t.Live = live
		t.Live.ID = h.Spec.ID
		out.Handoffs = append(out.Handoffs, t)
	}
	return out, ctx.Err()
}

// agents son los procesos de este usuario que son de verdad una herramienta
// (ninguno si no se pueden mirar).
func (s *HandoffServer) agents(ctx context.Context) []domain.RemoteProc {
	out := []domain.RemoteProc{}
	if s.d.Procs == nil {
		return out
	}
	for _, t := range s.d.Tools.All() {
		tr, ok := As[AgentTracker](t)
		if !ok {
			continue
		}
		list, err := s.d.Procs.Processes(ctx, tr.AgentProcess)
		if err != nil {
			continue
		}
		for _, p := range list {
			if len(out) < maxThere {
				out = append(out, domain.RemoteProc{Tool: t.ID(), PID: p.PID, Started: p.Started, Cwd: p.Cwd})
			}
		}
	}
	return out
}

// StopProc pide que termine (SIGTERM) un agente abierto sin copysse, o por
// otro equipo, en este servidor (`handoff stop-proc`). Lo coge antes de mirar,
// para que el pid no pueda pasar a otro, y solo lo señala si es de este mismo
// usuario, es de verdad esa herramienta y empezó cuando se vio. Nunca lo mata:
// si no termina, lo dice (código 7).
func (s *HandoffServer) StopProc(ctx context.Context, want domain.RemoteProc) error {
	if !domain.ValidPID(want.PID) || want.Started.IsZero() {
		return usageError("proceso no válido")
	}
	if s.d.Procs == nil || s.d.Holder == nil {
		return fmt.Errorf("%w: aquí no se pueden parar procesos", ErrUnsupported)
	}
	t, err := lookupTool(s.d.Tools, want.Tool)
	if err != nil {
		return err
	}
	tracker, ok := As[AgentTracker](t)
	if !ok {
		return usageError("no sé reconocer los procesos de %s", want.Tool)
	}
	held, err := s.d.Holder.Hold(want.PID)
	if err != nil {
		return processChanged(want)
	}
	defer held.Release()
	if same, err := s.sameProc(ctx, tracker, want); err != nil || !same {
		return errOr(err, processChanged(want))
	}
	if err := held.Terminate(); err != nil {
		return fmt.Errorf("pedir al proceso %d que termine: %w", want.PID, err)
	}
	return s.waitStopped(ctx, tracker, held, want)
}

func errOr(err, other error) error {
	if err != nil {
		return err
	}
	return other
}

func processChanged(p domain.RemoteProc) error {
	return fmt.Errorf("%w (%s, pid %d): terminó o el pid es de otro. No se paró nada", ErrProcessChanged, p.Tool, p.PID)
}

// sameProc: el proceso sigue siendo el que se vio. ProcessLister solo da los
// de este mismo usuario.
func (s *HandoffServer) sameProc(ctx context.Context, tr AgentTracker, want domain.RemoteProc) (bool, error) {
	list, err := s.d.Procs.Processes(ctx, func(p domain.Process) bool { return p.PID == want.PID && tr.AgentProcess(p) })
	if err != nil {
		return false, fmt.Errorf("mirar los procesos: %w", err)
	}
	for _, p := range list {
		if p.PID == want.PID && tr.AgentProcess(p) && domain.SameStart(p.Started, want.Started) {
			return true, nil
		}
	}
	return false, nil
}

func (s *HandoffServer) waitStopped(ctx context.Context, tr AgentTracker, held HeldProcess, want domain.RemoteProc) error {
	for start := clockNow(s.d.Clock); clockNow(s.d.Clock).Sub(start) < stopWait; s.sleep(stopStep) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !held.Alive() {
			return nil
		}
		if same, err := s.sameProc(ctx, tr, want); err == nil && !same {
			return nil
		}
	}
	return busyError("se pidió a %s (pid %d) que terminara y sigue en marcha tras %s; no se ha forzado: ciérralo allí", want.Tool,
		want.PID, stopWait)
}

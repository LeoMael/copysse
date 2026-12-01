package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// maxThere es cuántos traspasos y cuántos agentes se enseñan como mucho.
const maxThere = 200

// List son los traspasos que hay en este servidor, los hiciera el equipo que
// los hiciera, y los agentes abiertos por este usuario (`handoff list`). Que
// uno no se pueda leer o mirar no tapa a los demás. Si hay demasiados, se
// quedan los ilegibles y los más nuevos, y se dice (Truncated).
func (s *HandoffServer) List(ctx context.Context, hubDir string) (*domain.RemoteThere, error) {
	list, err := s.handoffs(hubDir)
	if err != nil {
		return nil, err
	}
	agents, cut := s.agents(ctx)
	out := &domain.RemoteThere{Handoffs: []domain.HandoffThere{}, Agents: agents, Truncated: cut || len(list) > maxThere}
	slices.SortStableFunc(list, newestHandoff)
	for _, h := range list[:min(len(list), maxThere)] {
		out.Handoffs = append(out.Handoffs, s.there(ctx, h))
	}
	return out, ctx.Err()
}

// handoffs son los traspasos de aquí, también los ilegibles.
func (s *HandoffServer) handoffs(hubDir string) ([]domain.HandoffHere, error) {
	list, err := s.d.Space.List(hubDir)
	if errors.Is(err, ErrHandoffUnreadable) {
		err = nil
	}
	return list, err
}

// newestHandoff ordena: los ilegibles y, después, del más nuevo al más antiguo.
func newestHandoff(a, b domain.HandoffHere) int {
	if bad := a.Unreadable != ""; bad != (b.Unreadable != "") {
		if bad {
			return -1
		}
		return 1
	}
	return b.StartedAt.Compare(a.StartedAt)
}

// there es un traspaso de aquí con el estado de su agente.
func (s *HandoffServer) there(ctx context.Context, h domain.HandoffHere) domain.HandoffThere {
	t := domain.HandoffThere{ID: h.Spec.ID, Tool: h.Spec.Tool, Chat: h.Spec.Chat, Account: h.Spec.Account, Work: h.Spec.Work,
		Cwd: h.Cwd, Tmux: h.Spec.Tmux, From: h.Spec.From, Started: h.StartedAt, Unreadable: h.Unreadable != ""}
	if t.Unreadable {
		t.LiveErr, t.Live.State = text.Trunc(text.Sanitize(h.Unreadable), 200), domain.HandoffMissing
	} else {
		live, err := s.live(ctx, h)
		if err != nil {
			t.LiveErr = text.Trunc(text.Sanitize(err.Error()), 200)
		}
		t.Live = live
	}
	t.Live.ID = h.Spec.ID
	return t
}

// agents son los procesos de este usuario que son de verdad una herramienta
// (ninguno si no se pueden mirar); cut si había más de los que se dan.
func (s *HandoffServer) agents(ctx context.Context) (out []domain.RemoteProc, cut bool) {
	out = []domain.RemoteProc{}
	if s.d.Procs == nil {
		return out, false
	}
	for _, t := range s.d.Tools.All() {
		tr, ok := As[AgentTracker](t)
		if !ok {
			continue
		}
		list, err := s.d.Procs.Processes(ctx, genuineAgent(t, tr))
		if err != nil {
			continue
		}
		for _, p := range list {
			if len(out) == maxThere {
				return out, true
			}
			out = append(out, domain.RemoteProc{Tool: t.ID(), PID: p.PID, Started: p.Started, Cwd: p.Cwd})
		}
	}
	return out, false
}

// StopProc pide que termine (SIGTERM) un agente abierto sin copysse, o por
// otro equipo, en este servidor (`handoff stop-proc`). Lo coge antes de mirar,
// para que el pid no pueda pasar a otro, y solo lo señala si es de este mismo
// usuario, es de verdad esa herramienta, empezó cuando se vio y no puede ser el
// agente de un traspaso (esos se paran por su id). Nunca lo mata: si no
// termina, lo dice (código 7).
func (s *HandoffServer) StopProc(ctx context.Context, hubDir string, want domain.RemoteProc) error {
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
	proc, err := s.sameProc(ctx, genuineAgent(t, tracker), want)
	if err != nil || proc == nil {
		return errOr(err, processChanged(want))
	}
	if err := s.notHandoff(ctx, hubDir, want.Tool, *proc); err != nil {
		return err
	}
	if err := held.Terminate(); err != nil {
		return fmt.Errorf("pedir al proceso %d que termine: %w", want.PID, err)
	}
	return s.waitStopped(ctx, genuineAgent(t, tracker), held, want)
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

// sameProc es el proceso, si sigue siendo el que se vio (nil si no).
// ProcessLister solo da los de este mismo usuario.
func (s *HandoffServer) sameProc(ctx context.Context, is func(domain.Process) bool, want domain.RemoteProc) (*domain.Process, error) {
	list, err := s.d.Procs.Processes(ctx, func(p domain.Process) bool { return p.PID == want.PID && is(p) })
	if err != nil {
		return nil, fmt.Errorf("mirar los procesos: %w", err)
	}
	for _, p := range list {
		if p.PID == want.PID && is(p) && domain.SameStart(p.Started, want.Started) {
			return &p, nil
		}
	}
	return nil, nil
}

// notHandoff rechaza el proceso que es, o puede ser, el agente de un traspaso:
// se para por su id. Sin poder leer los traspasos, no se para nada.
func (s *HandoffServer) notHandoff(ctx context.Context, hubDir string, tool domain.ToolID, p domain.Process) error {
	list, err := s.handoffs(hubDir)
	if err != nil {
		return fmt.Errorf("mirar los traspasos antes de parar nada: %w", err)
	}
	proc := domain.RemoteProc{Tool: tool, PID: p.PID, Cwd: p.Cwd}
	for _, h := range list {
		t := domain.HandoffThere{ID: h.Spec.ID, Tool: h.Spec.Tool, Work: h.Spec.Work, Unreadable: h.Unreadable != ""}
		if t.LiveErr = h.Unreadable; !t.Unreadable {
			live, err := s.paneState(ctx, h)
			if err != nil {
				t.LiveErr = err.Error()
			}
			t.Live = live
		}
		if t.MayHold(proc) {
			return handoffAgent(t)
		}
	}
	return nil
}

// handoffAgent: un proceso que es, o puede ser, el agente de un traspaso.
func handoffAgent(h domain.HandoffThere) error {
	if h.Unreadable {
		return fmt.Errorf("%w (%s): ese proceso puede ser su agente, así que no lo paro; %s", ErrHandoffUnreadable, cmp.Or(text.Sanitize(h.LiveErr), h.ID), UnreadableFix)
	}
	if h.LiveErr != "" {
		return fmt.Errorf("%w (%s): ese proceso puede ser su agente, así que no lo paro", ErrHandoffUnreadable, h.ID)
	}
	return usageError("ese proceso es el agente del traspaso %s: páralo por ese id", h.ID)
}

func (s *HandoffServer) waitStopped(ctx context.Context, is func(domain.Process) bool, held HeldProcess, want domain.RemoteProc) error {
	for start := clockNow(s.d.Clock); clockNow(s.d.Clock).Sub(start) < stopWait; s.sleep(stopStep) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !held.Alive() {
			return nil
		}
		if proc, err := s.sameProc(ctx, is, want); err == nil && proc == nil {
			return nil
		}
	}
	return busyError("se pidió a %s (pid %d) que terminara y sigue en marcha tras %s; no se ha forzado: ciérralo allí", want.Tool,
		want.PID, stopWait)
}

package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"copysse/internal/domain"
)

// trackedTool reconoce como suyos los procesos con su nombre en argv[0].
type trackedTool struct{ Tool }

func (trackedTool) ID() domain.ToolID { return domain.ToolClaude }
func (trackedTool) AgentProcess(p domain.Process) bool {
	return len(p.Argv) > 0 && p.Argv[0] == "claude"
}
func (trackedTool) OpenChats(context.Context, domain.Account, []domain.Process) ([]domain.OpenChat, error) {
	return nil, nil
}

type oneTool struct{ t Tool }

func (o oneTool) Get(id domain.ToolID) (Tool, bool) { return o.t, id == o.t.ID() }
func (o oneTool) All() []Tool                       { return []Tool{o.t} }

type fakeProcs struct{ list []domain.Process }

func (f *fakeProcs) Processes(_ context.Context, match func(domain.Process) bool) ([]domain.Process, error) {
	var out []domain.Process
	for _, p := range f.list {
		if match(p) {
			out = append(out, p)
		}
	}
	return out, nil
}

// fakeHeld anota la señal; con stubborn, el proceso no hace caso.
type fakeHeld struct {
	procs    *fakeProcs
	stubborn bool
	termed   int
	released int
}

func (h *fakeHeld) Hold(pid int) (HeldProcess, error) {
	for _, p := range h.procs.list {
		if p.PID == pid {
			return h, nil
		}
	}
	return nil, errors.New("no existe")
}
func (h *fakeHeld) Terminate() error {
	h.termed++
	if !h.stubborn {
		h.procs.list = nil
	}
	return nil
}
func (h *fakeHeld) Alive() bool { return len(h.procs.list) > 0 }
func (h *fakeHeld) Release()    { h.released++ }

// TestStopProc: solo se señala un proceso que sigue siendo el que se vio y que
// es de verdad esa herramienta; nunca se mata.
func TestStopProc(t *testing.T) {
	start := time.Unix(1764500000, 0).UTC()
	want := domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: start}
	run := func(p domain.Process, w domain.RemoteProc, stubborn bool) (*fakeHeld, error) {
		procs := &fakeProcs{list: []domain.Process{p}}
		h := &fakeHeld{procs: procs, stubborn: stubborn}
		now := start
		s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{trackedTool{}}, Procs: procs, Holder: h, Space: &hereSpace{},
			Clock: func() time.Time { return now }, Sleep: func(d time.Duration) { now = now.Add(d) }}}
		return h, s.StopProc(context.Background(), "", w)
	}
	good := domain.Process{PID: 4321, Argv: []string{"claude"}, Started: start.Add(300 * time.Millisecond)}
	if h, err := run(good, want, false); err != nil || h.termed != 1 || h.released != 1 {
		t.Fatalf("parar: %+v %v", h, err)
	}
	if h, err := run(good, want, true); !errors.Is(err, ErrHubLocked) || h.termed != 1 {
		t.Fatalf("no hace caso: una sola señal y se dice: %+v %v", h, err)
	}
	later, other, gone := good, good, good
	later.Started = start.Add(time.Minute)
	other.Argv = []string{"vim"}
	gone.PID = 9
	for name, p := range map[string]domain.Process{"reutilizado": later, "otro programa": other, "ya no está": gone} {
		if h, err := run(p, want, false); !errors.Is(err, ErrProcessChanged) || h.termed != 0 {
			t.Errorf("%s: %+v %v", name, h, err)
		}
	}
	for _, bad := range []domain.RemoteProc{{Tool: "claude", PID: 1, Started: start}, {Tool: "claude", PID: -4321, Started: start},
		{Tool: "claude", PID: 4321}, {Tool: "codex", PID: 4321, Started: start}} {
		if h, err := run(good, bad, false); err == nil || h.termed != 0 {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if err := (&HandoffServer{}).StopProc(context.Background(), "", want); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("sin poder: %v", err)
	}
}

// hereSpace solo lista.
type hereSpace struct {
	HandoffSpace
	list []domain.HandoffHere
	err  error
}

func (s *hereSpace) List(string) ([]domain.HandoffHere, error) { return s.list, s.err }
func (*hereSpace) WorkExists(string) bool                      { return false }

// hereTmux: las sesiones de live están en marcha.
type hereTmux struct {
	Tmux
	live map[string]bool
	err  error
}

func (t hereTmux) Pane(_ context.Context, name string) (TmuxPane, error) {
	return TmuxPane{Exists: t.live[name]}, t.err
}

func hereHandoff(id, work string) domain.HandoffHere {
	h := domain.HandoffHere{StartedAt: time.Unix(1764500000, 0)}
	h.Spec.ID, h.Spec.Work, h.Spec.Tmux, h.Spec.Tool = id, work, "copysse-"+work, domain.ToolClaude
	return h
}

// TestStopProcHandoff (B3): el servidor tampoco para como suelto el agente de
// un traspaso, aunque se lo pidan; si no se puede saber, no para nada.
func TestStopProcHandoff(t *testing.T) {
	start := time.Unix(1764500000, 0).UTC()
	want := domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: start}
	const id, work = "h-20261130-1200-aaaa", "web-0a1b2c"
	unreadable := domain.HandoffHere{Unreadable: "dañado"}
	unreadable.Spec.ID = id
	cases := map[string]struct {
		cwd  string
		list []domain.HandoffHere
		err  error
		live bool
		tmux error
		want error // nil = se para
	}{
		"el de un traspaso":                 {"/home/c/copysse-work/web-0a1b2c/sub", []domain.HandoffHere{hereHandoff(id, work)}, nil, true, nil, ErrUsage},
		"de uno ya parado":                  {"/home/c/copysse-work/web-0a1b2c", []domain.HandoffHere{hereHandoff(id, work)}, nil, false, nil, nil},
		"en otra carpeta":                   {"/home/c/otra", []domain.HandoffHere{hereHandoff(id, work)}, nil, true, nil, nil},
		"sin saber su carpeta":              {"", []domain.HandoffHere{hereHandoff(id, work)}, nil, true, nil, ErrUsage},
		"sin poder mirar tmux":              {"/home/c/copysse-work/web-0a1b2c", []domain.HandoffHere{hereHandoff(id, work)}, nil, false, errors.New("x"), ErrHandoffUnreadable},
		"uno ilegible, y puede ser el suyo": {"/home/c/copysse-work/a-0a1b2c", []domain.HandoffHere{unreadable}, ErrHandoffUnreadable, false, nil, ErrHandoffUnreadable},
		"uno ilegible, pero fuera":          {"/home/c/otra", []domain.HandoffHere{unreadable}, ErrHandoffUnreadable, false, nil, nil},
		"sin poder leer la lista":           {"/home/c/otra", nil, ErrEnvIncomplete, false, nil, ErrEnvIncomplete},
	}
	for name, c := range cases {
		procs := &fakeProcs{list: []domain.Process{{PID: 4321, Argv: []string{"claude"}, Started: start, Cwd: c.cwd}}}
		h := &fakeHeld{procs: procs}
		s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{trackedTool{}}, Procs: procs, Holder: h,
			Space: &hereSpace{list: c.list, err: c.err}, Tmux: hereTmux{live: map[string]bool{"copysse-" + work: c.live}, err: c.tmux},
			Clock: func() time.Time { return start }, Sleep: func(time.Duration) {}}}
		err := s.StopProc(context.Background(), "", want)
		if !errors.Is(err, c.want) || (err != nil) != (c.want != nil) || (h.termed == 1) != (c.want == nil) || h.released != 1 {
			t.Errorf("%s: %v (señales %d)", name, err, h.termed)
		}
	}
}

// TestHandoffListNewest (B7): si no caben todos, se quedan los ilegibles y los
// más nuevos, y se dice.
func TestHandoffListNewest(t *testing.T) {
	sp := &hereSpace{}
	for i := 0; i < maxThere+5; i++ {
		h := hereHandoff(fmt.Sprintf("h-20261130-1200-%04x", i), fmt.Sprintf("w-%06x", i))
		h.StartedAt = time.Unix(1764500000+int64(i), 0)
		h.Spec.Tool = "nada" // sin herramienta: no se mira su conversación
		sp.list = append(sp.list, h)
	}
	sp.list[2].Unreadable = "dañado"
	s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{trackedTool{}}, Space: sp, Tmux: hereTmux{}}}
	got, err := s.List(context.Background(), "")
	if err != nil || !got.Truncated || len(got.Handoffs) != maxThere {
		t.Fatalf("%d %v", len(got.Handoffs), err)
	}
	if h := got.Handoffs[0]; !h.Unreadable || h.LiveErr == "" || h.ID != "h-20261130-1200-0002" {
		t.Errorf("el ilegible, primero: %+v", h)
	}
	if first, last := got.Handoffs[1].ID, got.Handoffs[maxThere-1].ID; first != "h-20261130-1200-00cc" || last != "h-20261130-1200-0006" {
		t.Errorf("los más nuevos: %s … %s", first, last)
	}
	sp.list = sp.list[:3]
	if got, _ := s.List(context.Background(), ""); got.Truncated || len(got.Handoffs) != 3 {
		t.Errorf("si caben, no se dice: %+v", got)
	}
}

// proverTool distingue el ejecutable de verdad.
type proverTool struct{ trackedTool }

func (proverTool) GenuineAgent(p domain.Process) bool { return p.Exe != "/usr/bin/sleep" }

// TestStopProcGenuine (B5): un proceso que solo lleva el nombre de la
// herramienta (argv[0]) no se enseña como agente ni se para.
func TestStopProcGenuine(t *testing.T) {
	start := time.Unix(1764500000, 0).UTC()
	procs := &fakeProcs{list: []domain.Process{{PID: 4321, Argv: []string{"claude"}, Exe: "/usr/bin/sleep", Started: start, Cwd: "/w"}}}
	h := &fakeHeld{procs: procs}
	s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{proverTool{}}, Procs: procs, Holder: h, Space: &hereSpace{}, Tmux: hereTmux{}}}
	if got, err := s.List(context.Background(), ""); err != nil || len(got.Agents) != 0 {
		t.Errorf("%+v %v", got, err)
	}
	if err := s.StopProc(context.Background(), "", domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: start}); !errors.Is(err, ErrProcessChanged) ||
		h.termed != 0 || h.released != 1 {
		t.Errorf("%v", err)
	}
}

// TestStopProcReleases: el proceso cogido (un pidfd) se suelta siempre, también
// al cancelar mientras se espera, si no hace caso o si ya no es el mismo.
func TestStopProcReleases(t *testing.T) {
	start := time.Unix(1764500000, 0).UTC()
	want := domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: start}
	for name, cancelled := range map[string]bool{"cancelado": true, "no hace caso": false} {
		procs := &fakeProcs{list: []domain.Process{{PID: 4321, Argv: []string{"claude"}, Started: start, Cwd: "/w"}}}
		h := &fakeHeld{procs: procs, stubborn: true}
		ctx, cancel := context.WithCancel(context.Background())
		now := start
		s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{trackedTool{}}, Procs: procs, Holder: h, Space: &hereSpace{}, Tmux: hereTmux{},
			Clock: func() time.Time { return now }, Sleep: func(d time.Duration) {
				now = now.Add(d)
				if cancelled {
					cancel()
				}
			}}}
		if err := s.StopProc(ctx, "", want); err == nil || h.released != 1 {
			t.Errorf("%s: %v (sueltos %d)", name, err, h.released)
		}
		cancel()
	}
}

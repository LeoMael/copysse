package app

import (
	"context"
	"errors"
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
		s := &HandoffServer{d: HandoffServerDeps{Tools: oneTool{trackedTool{}}, Procs: procs, Holder: h,
			Clock: func() time.Time { return now }, Sleep: func(d time.Duration) { now = now.Add(d) }}}
		return h, s.StopProc(context.Background(), w)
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
	if err := (&HandoffServer{}).StopProc(context.Background(), want); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("sin poder: %v", err)
	}
}

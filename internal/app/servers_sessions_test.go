package app_test

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

const (
	openChat   = "11111111-1b2c-4d3e-8f40-5a6b7c8d9e0f"
	closedChat = "22222222-1b2c-4d3e-8f40-5a6b7c8d9e0f"
)

var procStart = time.Unix(1764500000, 0).UTC()

// fakeRemote es app.RemoteSessions: los traspasos, los del HandoffServer de
// verdad; lo demás, fijo.
type fakeRemote struct {
	hf      *handoffFlow
	open    domain.RemoteOpen
	extra   []domain.HandoffThere
	old     bool
	fail    error // There falla con esto
	fake    int   // el pid de uno que no es de verdad la herramienta
	stopped []domain.RemoteProc
	removed []domain.RemoteSession
}

func (r *fakeRemote) There(ctx context.Context, _ domain.Server, _ string) (out *domain.RemoteThere, err error) {
	if r.old || r.fail != nil {
		return nil, cmp.Or(r.fail, app.ErrRemoteOld)
	}
	err = r.hf.link.server(func() error { out, err = r.hf.server.List(ctx, ""); return err })
	if err == nil {
		out.Handoffs = append(out.Handoffs, r.extra...)
		out.Agents = append(out.Agents, domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Started: procStart})
		for _, p := range r.open.Processes {
			if p.PID != r.fake {
				out.Agents = append(out.Agents, p)
			}
		}
	}
	return out, err
}

func (r *fakeRemote) Sessions(_ context.Context, _ domain.Server, _ string, all bool) (*domain.RemoteOpen, error) {
	if r.old {
		return nil, app.ErrRemoteOld
	}
	out := domain.RemoteOpen{Processes: r.open.Processes}
	for _, s := range r.open.Sessions {
		if all || s.Open != nil {
			out.Sessions = append(out.Sessions, s)
		}
	}
	return &out, nil
}

func (r *fakeRemote) StopProc(_ context.Context, _ domain.Server, _ string, p domain.RemoteProc) error {
	r.stopped = append(r.stopped, p)
	return nil
}

func (r *fakeRemote) RemoveSession(_ context.Context, _ domain.Server, _ string, c domain.RemoteSession) error {
	r.removed = append(r.removed, c)
	return nil
}

func (hf *handoffFlow) sessions() (*app.ServerSessions, *fakeRemote) {
	proc := func(pid int, cwd string) *domain.RemoteProc {
		return &domain.RemoteProc{Tool: domain.ToolClaude, PID: pid, Cwd: cwd, Started: procStart}
	}
	r := &fakeRemote{hf: hf, open: domain.RemoteOpen{
		Sessions: []domain.RemoteSession{
			{Tool: domain.ToolClaude, Account: "default", ID: openChat, Title: "abierta", Open: &domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Cwd: "/w"}},
			{Tool: domain.ToolClaude, Account: "default", ID: closedChat, Title: "cerrada", State: domain.ChatIdle},
			{Tool: domain.ToolClaude, Account: "default", ID: hoID, State: domain.ChatHandedOff, Title: "traspasada"}},
		Processes: []domain.RemoteProc{*proc(4321, "/w"), *proc(77, "/otra"), {Tool: domain.ToolCodex, PID: 78}}}}
	x, err := app.NewServerSessions(app.ServerSessionsDeps{Handoff: hf.local, Remote: r})
	mustDo(hf.t, err)
	return x, r
}

func (hf *handoffFlow) passOn() domain.HandoffRecord {
	hf.project()
	hf.a.use()
	res, err := hf.local.Start(context.Background(), app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"}, gate(true))
	mustDo(hf.t, err)
	return res.Record
}

// TestServerSessions: los traspasos del servidor (con su origen y si son de
// aquí), las conversaciones abiertas y los agentes sueltos, sin repetir.
func TestServerSessions(t *testing.T) {
	hf := newHandoffFlow(t)
	rec := hf.passOn()
	x, r := hf.sessions()
	ctx := context.Background()
	r.extra = []domain.HandoffThere{{ID: "h-20261130-1200-abcd", Tool: domain.ToolClaude, Chat: closedChat, Work: "otro-0a1b2c",
		Tmux: "copysse-claude-otro-0a1b2c", From: "mael@portátil", Live: domain.HandoffLive{State: domain.HandoffRunning}}}
	r.open.Processes = append(r.open.Processes, domain.RemoteProc{Tool: domain.ToolClaude, PID: 90, Cwd: "/home/c/copysse-work/otro-0a1b2c/sub"})
	res, err := x.List(ctx, app.ServerSessionsRequest{})
	if err != nil || res.Missing != "" || len(res.Handoffs) != 2 {
		t.Fatalf("%+v %v", res, err)
	}
	mine, other := res.Handoffs[0], res.Handoffs[1]
	if mine.ID != rec.ID {
		mine, other = other, mine
	}
	if !mine.Here() || mine.From == "" || !strings.Contains(mine.From, "@") || mine.Live.State != domain.HandoffRunning || len(mine.Attach) == 0 {
		t.Fatalf("el de aquí: %+v", mine)
	}
	if other.Here() || other.From != "mael@portátil" || len(other.Attach) == 0 {
		t.Fatalf("el de otro: %+v", other)
	}
	if len(res.Sessions) != 1 || res.Sessions[0].ID != openChat {
		t.Fatalf("abiertas: %+v", res.Sessions)
	}
	if len(res.Processes) != 2 || res.Processes[0].PID != 77 {
		t.Fatalf("sueltos (ni el de la abierta ni el del traspaso): %+v", res.Processes)
	}
	res, err = x.List(ctx, app.ServerSessionsRequest{All: true})
	if err != nil || len(res.Sessions) != 3 || res.Sessions[1].Handoff != "h-20261130-1200-abcd" || res.Sessions[2].Handoff != rec.ID {
		t.Fatalf("todas: %+v %v", res.Sessions, err)
	}
	// Con un copysse antiguo, los traspasos de este equipo y qué hacer.
	r.old = true
	res, err = x.List(ctx, app.ServerSessionsRequest{})
	if err != nil || res.Missing != app.OldCopysse || len(res.Handoffs) != 1 || res.Handoffs[0].Live.State != domain.HandoffRunning ||
		!errors.Is(res.SessionsErr, app.ErrRemoteOld) {
		t.Fatalf("antiguo: %+v %v", res, err)
	}
}

type noCopysse struct{ gate bool }

func (n noCopysse) Probe(ctx context.Context, s domain.Server) (*app.ServerFacts, error) {
	f, err := fakeFacts{}.Probe(ctx, s)
	f.CopyssePath, f.Gate = "", n.gate
	delete(f.Versions, "copysse")
	return f, err
}

func TestServerSessionsNoCopysse(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.passOn()
	ctx := context.Background()
	hf.prober(noCopysse{})
	x, _ := hf.sessions()
	res, err := x.List(ctx, app.ServerSessionsRequest{})
	if err != nil || res.Missing != app.MissingCopysse || res.Copysse.State != app.CopysseMissing || len(res.Handoffs) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: "claude:77"}, gate(true)); !errors.Is(err, app.ErrEnvIncomplete) {
		t.Fatalf("parar: %v", err)
	}
	hf.prober(noCopysse{gate: true})
	x, _ = hf.sessions()
	if _, err := x.List(ctx, app.ServerSessionsRequest{}); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("por la puerta de un grupo: %v", err)
	}
}

// TestServerStop: el agente de un traspaso de aquí se cierra con una
// confirmación normal; lo demás es de peligro y se ata al proceso que se vio.
func TestServerStop(t *testing.T) {
	hf := newHandoffFlow(t)
	rec := hf.passOn()
	x, r := hf.sessions()
	ctx := context.Background()
	ref := "claude:77@1764500000"
	danger := gate(true, domain.ConfirmServerStop)
	var nc *app.NeedsConfirmation
	_, err := x.Stop(ctx, app.ServerStopRequest{ID: ref}, gate(true))
	if !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmServerStop || !nc.Missing[0].Danger || len(r.stopped) != 0 {
		t.Fatalf("sin --accept: %v", err)
	}
	if pv, ok := nc.Preview.(*app.ServerStopPreview); !ok || pv.Ref() != ref {
		t.Fatalf("vista previa: %+v", nc.Preview)
	}
	for _, id := range []string{"claude:77", openChat} {
		if _, err := x.Stop(ctx, app.ServerStopRequest{ID: id}, danger); !errors.Is(err, app.ErrUsage) || !strings.Contains(err.Error(), "@1764500000") {
			t.Errorf("%s sin decir cuál: %v", id, err)
		}
	}
	for id, want := range map[string]error{"claude:77@1764400000": app.ErrProcessChanged, "codex:77@1764500000": app.ErrProcessChanged,
		"claude:99@1764500000": app.ErrProcessChanged, "codex:78": app.ErrUsage, closedChat: app.ErrUsage, "nada": app.ErrUsage,
		"h-20261130-1200-ffff": app.ErrUsage} {
		if _, err := x.Stop(ctx, app.ServerStopRequest{ID: id}, danger); !errors.Is(err, want) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if len(r.stopped) != 0 {
		t.Fatalf("se paró algo: %+v", r.stopped)
	}
	if res, err := x.Stop(ctx, app.ServerStopRequest{ID: ref}, danger); err != nil || res.Ref != ref || len(r.stopped) != 1 || r.stopped[0].PID != 77 {
		t.Fatalf("parar: %+v %v", r.stopped, err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, gate(false)); !errors.As(err, &nc) || nc.Missing[0].ID != app.ConfirmHandoffStop ||
		nc.Missing[0].Danger {
		t.Fatalf("el traspaso de aquí: %v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, gate(true)); err != nil || len(hf.tmux.keys) == 0 {
		t.Fatalf("cerrar el traspaso: %v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Fatalf("ya parado: %v", err)
	}
}

// TestServerStopForeign: el traspaso de otro equipo es de peligro.
func TestServerStopForeign(t *testing.T) {
	hf := newHandoffFlow(t)
	rec := hf.passOn()
	ctx := context.Background()
	mustDo(t, hf.forget(rec))
	x, _ := hf.sessions()
	var nc *app.NeedsConfirmation
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, gate(true)); !errors.As(err, &nc) || nc.Missing[0].ID != domain.ConfirmServerStop ||
		!strings.Contains(nc.Missing[0].Text, "otro equipo") {
		t.Fatalf("%v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, gate(true, domain.ConfirmServerStop)); err != nil || len(hf.tmux.keys) == 0 {
		t.Fatalf("%v", err)
	}
}

func TestServerAttach(t *testing.T) {
	hf := newHandoffFlow(t)
	rec := hf.passOn()
	x, _ := hf.sessions()
	ctx := context.Background()
	h, err := x.Attach(ctx, "", rec.ID)
	if err != nil || h.Attach[0] != "ssh" || !strings.Contains(strings.Join(h.Attach, " "), rec.Tmux) {
		t.Fatalf("%+v %v", h, err)
	}
	for _, id := range []string{openChat, "claude:77", "h-20261130-1200-ffff"} {
		if _, err := x.Attach(ctx, "", id); !errors.Is(err, app.ErrUsage) {
			t.Errorf("%s: %v", id, err)
		}
	}
	hf.tmux.panes = map[string]*app.TmuxPane{}
	if _, err := x.Attach(ctx, "", rec.ID); !errors.Is(err, app.ErrHubMissing) {
		t.Fatalf("sin sesión tmux: %v", err)
	}
}

// TestServerSessionRm: a la papelera de allí, con confirmación normal; ni la
// abierta ni la traspasada.
func TestServerSessionRm(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.passOn()
	x, r := hf.sessions()
	ctx := context.Background()
	for id, want := range map[string]error{openChat: app.ErrChatOpen, hoID: app.ErrChatHandedOff, "nada": app.ErrUsage, "codex:" + closedChat: app.ErrUsage} {
		if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: id}, gate(true)); !errors.Is(err, want) {
			t.Errorf("%s: %v", id, err)
		}
	}
	var nc *app.NeedsConfirmation
	if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: closedChat}, gate(false)); !errors.As(err, &nc) ||
		nc.Missing[0].ID != domain.ConfirmServerSessionRm || nc.Missing[0].Danger {
		t.Fatalf("sin confirmar: %v", err)
	}
	if res, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: closedChat[:8], DryRun: true}, gate(true)); err != nil || !res.DryRun || len(r.removed) != 0 {
		t.Fatalf("--dry-run: %v", err)
	}
	if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: closedChat[:8]}, gate(true)); err != nil || len(r.removed) != 1 || r.removed[0].ID != closedChat {
		t.Fatalf("%+v %v", r.removed, err)
	}
	r.old = true
	if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: closedChat}, gate(true)); !errors.Is(err, app.ErrRemoteOld) {
		t.Fatalf("antiguo: %v", err)
	}
}

// TestServerUnreadableHandoff (B1): un traspaso ilegible sale en la lista y
// protege lo suyo; si no se sabe qué es lo suyo, no se borra nada ni se para lo
// que trabaje en una carpeta de traspaso.
func TestServerUnreadableHandoff(t *testing.T) {
	hf := newHandoffFlow(t)
	x, r := hf.sessions()
	ctx := context.Background()
	const id = "h-20261130-1200-abcd"
	proc := domain.RemoteProc{Tool: domain.ToolClaude, PID: 90, Cwd: "/home/c/copysse-work/web-0a1b2c", Started: procStart}
	r.open.Processes = append(r.open.Processes, proc)
	half := domain.HandoffThere{ID: id, Unreadable: true, LiveErr: "dañado", Tool: domain.ToolClaude, Chat: closedChat, Work: "web-0a1b2c"}
	r.extra = []domain.HandoffThere{half}
	res, err := x.List(ctx, app.ServerSessionsRequest{})
	if err != nil || len(res.Handoffs) != 1 || res.Handoffs[0].Err == "" || len(res.Handoffs[0].Attach) != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	stop := gate(true, domain.ConfirmServerStop)
	rm := func(id string) error {
		_, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: id}, gate(true))
		return err
	}
	if err := rm(closedChat); !errors.Is(err, app.ErrChatHandedOff) {
		t.Errorf("borrar la suya: %v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: proc.Ref()}, stop); !errors.Is(err, app.ErrHandoffUnreadable) {
		t.Errorf("parar lo suyo: %v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: id}, stop); err == nil {
		t.Error("parar por su id")
	}
	r.extra = []domain.HandoffThere{{ID: id, Unreadable: true, LiveErr: "dañado"}}
	if err := rm(closedChat); !errors.Is(err, app.ErrHandoffUnreadable) || !strings.Contains(err.Error(), "dañado") || !strings.Contains(err.Error(), app.UnreadableFix) {
		t.Errorf("sin saber cuál es la suya: %v", err)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: proc.Ref()}, stop); !errors.Is(err, app.ErrHandoffUnreadable) {
		t.Errorf("sin saber cuál es su carpeta: %v", err)
	}
	if len(r.stopped) != 0 || len(r.removed) != 0 {
		t.Fatalf("se tocó algo: %+v %+v", r.stopped, r.removed)
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: "claude:77@1764500000"}, stop); err != nil {
		t.Errorf("lo de fuera sí: %v", err)
	}
}

// TestServerStopNoHandoffs (B3): sin saber los traspasos no se para nada: lo
// que parece suelto puede ser el agente de uno.
func TestServerStopNoHandoffs(t *testing.T) {
	hf := newHandoffFlow(t)
	rec := hf.passOn()
	x, r := hf.sessions()
	ctx := context.Background()
	proc := domain.RemoteProc{Tool: domain.ToolClaude, PID: 90, Cwd: "/home/c/" + domain.WorkDir(rec.Work), Started: procStart}
	r.open.Processes = append(r.open.Processes, proc)
	stop := gate(true, domain.ConfirmServerStop)
	r.fail = errors.New("se cortó")
	for _, id := range []string{proc.Ref(), "claude:77@1764500000", openChat} {
		if _, err := x.Stop(ctx, app.ServerStopRequest{ID: id}, stop); !errors.Is(err, r.fail) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: rec.ID}, stop); err == nil {
		t.Error("el traspaso, sin saber cómo está")
	}
	r.fail = nil
	if _, err := x.Stop(ctx, app.ServerStopRequest{ID: proc.Ref()}, stop); !errors.Is(err, app.ErrProcessChanged) {
		t.Errorf("el de un traspaso: %v", err)
	}
	if len(r.stopped) != 0 {
		t.Fatalf("%+v", r.stopped)
	}
}

// TestServerStopSamePID (B2): si dos conversaciones dicen el mismo proceso, no
// se para ni por una ni por otra ni por el pid.
func TestServerStopSamePID(t *testing.T) {
	hf := newHandoffFlow(t)
	x, r := hf.sessions()
	p := func() *domain.RemoteProc {
		return &domain.RemoteProc{Tool: domain.ToolClaude, PID: 4321, Cwd: "/w", Started: procStart}
	}
	r.open.Sessions = []domain.RemoteSession{{Tool: domain.ToolClaude, Account: "default", ID: closedChat, Title: "vieja", Open: p()},
		{Tool: domain.ToolClaude, Account: "work", ID: openChat, Title: "la que trabaja", Open: p()}}
	for _, id := range []string{closedChat, openChat, p().Ref()} {
		if _, err := x.Stop(context.Background(), app.ServerStopRequest{ID: id}, gate(true, domain.ConfirmServerStop)); !errors.Is(err, app.ErrUsage) ||
			!strings.Contains(err.Error(), "2 conversaciones") {
			t.Errorf("%s: %v", id, err)
		}
	}
	if len(r.stopped) != 0 {
		t.Fatalf("%+v", r.stopped)
	}
}

// TestServerTwoAccounts (B4): la misma conversación en dos cuentas se nombra
// con su cuenta, que es lo que dice el error.
func TestServerTwoAccounts(t *testing.T) {
	hf := newHandoffFlow(t)
	x, r := hf.sessions()
	ctx := context.Background()
	r.open.Sessions = append(r.open.Sessions, domain.RemoteSession{Tool: domain.ToolClaude, Account: "work", ID: closedChat, Title: "copia"})
	for _, id := range []string{closedChat, "claude:" + closedChat} {
		if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: id}, gate(true)); !errors.Is(err, app.ErrUsage) ||
			!strings.Contains(err.Error(), "claude:work:"+closedChat) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: "claude:nadie:" + closedChat}, gate(true)); !errors.Is(err, app.ErrUsage) {
		t.Errorf("otra cuenta: %v", err)
	}
	for _, id := range []string{"claude:work:" + closedChat, "claude:default:" + closedChat[:8]} {
		if _, err := x.Remove(ctx, app.ServerSessionRmRequest{ID: id}, gate(true)); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	if len(r.removed) != 2 || r.removed[0].Account != "work" || r.removed[1].Account != "default" {
		t.Fatalf("%+v", r.removed)
	}
}

// TestServerStopFake (B5): lo que el servidor no confirma como de verdad de la
// herramienta se ve, pero no se puede parar.
func TestServerStopFake(t *testing.T) {
	hf := newHandoffFlow(t)
	x, r := hf.sessions()
	r.fake = 77
	ctx := context.Background()
	res, err := x.List(ctx, app.ServerSessionsRequest{})
	if err != nil || len(res.Processes) != 2 || res.Processes[0].PID != 77 || !res.Processes[0].Started.IsZero() {
		t.Fatalf("%+v %v", res, err)
	}
	for _, id := range []string{"claude:77", "claude:77@1764500000"} {
		if _, err := x.Stop(ctx, app.ServerStopRequest{ID: id}, gate(true, domain.ConfirmServerStop)); err == nil {
			t.Errorf("%s: se paró", id)
		}
	}
	if len(r.stopped) != 0 {
		t.Fatalf("%+v", r.stopped)
	}
}

package app_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/gitsnap"
	"copysse/internal/infra/handoff"
	"copysse/internal/infra/hubstate"
)

// Traspaso de punta a punta sin contenedor ni ssh: el «servidor» es otro
// HOME de este proceso y el enlace llama a su HandoffServer directamente,
// con lo mismo que viajaría por la entrada estándar (handoff.Wire). tmux
// y el agente son dobles.

const hoID = "5e6f7a8b-9c0d-4e1f-8a2b-3c4d5e6f7a8b"

// handoffFlow son los dos lados de un traspaso.
type handoffFlow struct {
	t      *testing.T
	a, s   *flowMachine
	local  *app.Handoff
	server *app.HandoffServer
	tmux   *fakeTmux
	exec   *fakeExec
	space  handoff.Space
	link   *inproc
}

func newHandoffFlow(t *testing.T) *handoffFlow {
	f := newFlow(t)
	a, s := f.machine("A"), f.machine("S")
	hf := &handoffFlow{t: t, a: a, s: s, tmux: &fakeTmux{panes: map[string]*app.TmuxPane{}}, exec: &fakeExec{},
		space: handoff.Space{Home: s.home}}
	gs := s.graph()
	srv, err := app.NewHandoffServer(app.HandoffServerDeps{Space: hf.space, Wire: handoff.Wire{}, Snapshots: gitsnap.Snapshots{},
		Tmux: hf.tmux, Exec: hf.exec, Runtimes: fakeRuntimes{}, Sessions: gs.Sessions, Auth: gs.Auth, Tools: gs.Tools,
		Accounts: gs.Resolver, Logs: hubstate.Logs{}, Version: "test", Sleep: func(time.Duration) {}})
	mustDo(t, err)
	hf.server = srv
	a.add(t)
	hf.link = &inproc{hf: hf}
	hf.prober(fakeFacts{})
	return hf
}

// prober construye el lado de A con esa sonda.
func (hf *handoffFlow) prober(p app.HubProber) {
	h, err := app.NewHandoff(app.HandoffDeps{Hub: hf.a.graph().Hub, Prober: p, Link: hf.link, Snapshots: gitsnap.Snapshots{},
		Records: hf.records(), Runtimes: fakeRuntimes{}, Version: "test", Rand: func() string { return "9f2e" }})
	mustDo(hf.t, err)
	hf.local = h
}

func (hf *handoffFlow) records() handoff.Records {
	return handoff.Records{Dir: filepath.Join(hf.a.home, "handoffs")}
}

// forget quita el registro de este equipo, como si lo hubiera pasado otro.
func (hf *handoffFlow) forget(rec domain.HandoffRecord) error {
	return hf.records().Remove(context.Background(), rec.ID)
}

// project es el repo de A con un cambio sin commit, un .env y la
// conversación.
func (hf *handoffFlow) project() {
	t, p := hf.t, hf.a.proj
	gitInit(t, p)
	for name, body := range map[string]string{"a.txt": "uno\ndos\ntres\n", ".gitignore": "x/\n"} {
		mustDo(t, os.WriteFile(filepath.Join(p, name), []byte(body), 0o644))
	}
	runGit(t, p, "add", "-A")
	runGit(t, p, "commit", "-qm", "inicio")
	mustDo(t, os.WriteFile(filepath.Join(p, "b.txt"), []byte("sin commit\n"), 0o644),
		os.WriteFile(filepath.Join(p, ".env"), []byte("CLAVE=1\n"), 0o600))
	hf.a.chat(hoID, "trabajo para el servidor")
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=yo", "-c", "user.email=yo@pc"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// TestHandoffFlow: ida con un --with-file (de peligro), el agente arranca en
// tmux con --resume en la carpeta de trabajo, status, back rechazado con el
// agente en marcha y, ya parado, vuelta con conflictos, la conversación
// reemplazada y el servidor limpio.
func TestHandoffFlow(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none", Files: []string{filepath.Join(hf.a.proj, ".env")}}
	hf.a.use()
	_, err := hf.local.Start(ctx, req, gate(true))
	var nc *app.NeedsConfirmation
	if !errorsAs(err, &nc) || nc.Missing[0].ID != domain.ConfirmWithFile || !nc.Missing[0].Danger {
		t.Fatalf("--with-file sin --accept: %v", err)
	}
	res, err := hf.local.Start(ctx, req, gate(true, domain.ConfirmWithFile))
	if err != nil {
		t.Fatal(err)
	}
	rec := res.Record
	if rec.Snapshot.Kind != domain.SnapshotGit || rec.Tmux != domain.TmuxName(domain.ToolClaude, rec.Work) || len(res.Attach) == 0 {
		t.Fatalf("traspaso: %+v", res)
	}
	hf.checkServer(rec)
	hf.checkStatusAndBusy(rec)
	hf.checkBack(rec)
}

func (hf *handoffFlow) checkServer(rec domain.HandoffRecord) {
	t := hf.t
	if fi, err := os.Stat(filepath.Join(rec.WorkDir, ".env")); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf(".env en el servidor: %v %v", fi, err)
	}
	if b, err := os.ReadFile(filepath.Join(rec.WorkDir, "b.txt")); err != nil || string(b) != "sin commit\n" {
		t.Fatalf("b.txt en el servidor: %q %v", b, err)
	}
	st := hf.tmux.started
	if len(st) != 1 || st[0].dir != rec.WorkDir || st[0].argv[1] != "handoff" || st[0].argv[2] != "run" || st[0].argv[5] != rec.ID {
		t.Fatalf("tmux: %+v", st)
	}
	hf.s.use()
	err := hf.server.Run(context.Background(), "", rec.ID)
	hf.a.use()
	if err != nil || hf.exec.dir != rec.WorkDir || strings.Join(hf.exec.argv, " ") != "claude --resume "+hoID {
		t.Fatalf("run: %v %+v", err, hf.exec)
	}
}

func (hf *handoffFlow) checkStatusAndBusy(rec domain.HandoffRecord) {
	t, ctx := hf.t, context.Background()
	ls, err := hf.local.Status(ctx, app.HandoffStatusRequest{All: true})
	if err != nil || len(ls) != 1 || ls[0].Live.State != domain.HandoffRunning || ls[0].Live.Changes != 0 {
		t.Fatalf("status: %+v %v", ls, err)
	}
	_, err = hf.local.Start(ctx, app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"}, gate(true))
	if !errorsIs(err, app.ErrHubLocked) {
		t.Fatalf("segundo traspaso del mismo proyecto: %v", err)
	}
	if _, err := hf.local.Back(ctx, app.HandoffBackRequest{ID: rec.ID}, gate(true)); !errorsIs(err, app.ErrHubLocked) {
		t.Fatalf("back con el agente en marcha: %v", err)
	}
}

func (hf *handoffFlow) checkBack(rec domain.HandoffRecord) {
	t, ctx := hf.t, context.Background()
	mustDo(t, os.WriteFile(filepath.Join(rec.WorkDir, "a.txt"), []byte("uno\nSERVIDOR\ntres\n"), 0o644),
		os.WriteFile(filepath.Join(rec.WorkDir, "c.txt"), []byte("nuevo allí\n"), 0o644),
		os.WriteFile(filepath.Join(hf.a.proj, "a.txt"), []byte("uno\nAQUI\ntres\n"), 0o644))
	hf.s.appendTo(hoID, "desde-el-servidor")
	hf.tmux.panes[rec.Tmux].Dead = true
	hf.a.use()
	res, err := hf.local.Back(ctx, app.HandoffBackRequest{ID: rec.ID}, gate(true))
	if !errorsIs(err, app.ErrConflicts) || res == nil || len(res.Merge.Conflicts) != 1 || res.Chat != app.ChatReplaced || !res.Cleaned {
		t.Fatalf("back: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(hf.a.proj, "c.txt")); string(b) != "nuevo allí\n" || !hf.a.has("desde-el-servidor") {
		t.Fatal("no volvió lo del servidor")
	}
	if hf.space.WorkExists(rec.Work) || hf.tmux.panes[rec.Tmux] != nil || hf.s.has(hoID) {
		t.Fatal("el servidor no quedó limpio")
	}
	if ls, _ := hf.local.Status(ctx, app.HandoffStatusRequest{All: true}); len(ls) != 0 {
		t.Fatalf("el traspaso sigue guardado: %+v", ls)
	}
}

// inproc es app.HandoffLink sin ssh: llama al HandoffServer del otro HOME
// con lo que viajaría por la entrada estándar.
type inproc struct {
	hf *handoffFlow
	// afterPack, si no es nil, se ejecuta con la vuelta ya en dir (como un
	// servidor hostil o un agente que sigue trabajando).
	afterPack func(dir string)
	// facts, si no es nil, cambia lo que responde el copysse del servidor.
	facts func(*app.HandoffFacts)
	// refuses es lo que responde RefusesEmptyToken.
	refuses bool
	// install es lo que cambia al subir copysse (nil = falla).
	install func()
}

func (l *inproc) server(f func() error) error {
	l.hf.s.use()
	defer l.hf.a.use()
	return f()
}

func (l *inproc) Inspect(ctx context.Context, _ domain.Server, req app.HandoffInspect) (f *app.HandoffFacts, err error) {
	err = l.server(func() error {
		f, err = l.hf.server.Inspect(ctx, app.HandoffInspectRequest{Tool: req.Tool, Account: req.Account, Work: req.Work,
			Tmux: req.Tmux, Runtimes: req.Runtimes})
		return err
	})
	if err == nil && l.facts != nil {
		l.facts(f)
	}
	return f, err
}

func (l *inproc) Accept(ctx context.Context, _ domain.Server, _ string, spec domain.HandoffSpec, p app.HandoffParts) (a *app.HandoffAccepted, err error) {
	parts := []app.WirePart{{Name: app.PartSnapshot, Path: p.Snapshot}, {Name: app.PartChat, Path: p.Chat}}
	for i, f := range p.Files {
		parts = append(parts, app.WirePart{Name: app.FilePart(i), Path: f})
	}
	if len(p.Token) > 0 {
		parts = append(parts, app.WirePart{Name: app.PartToken, Data: p.Token})
	}
	var buf bytes.Buffer
	mustDo(l.hf.t, handoff.Wire{}.Write(&buf, spec, parts))
	err = l.server(func() error { a, err = l.hf.server.Accept(ctx, "", &buf); return err })
	return a, err
}

func (l *inproc) States(ctx context.Context, _ domain.Server, _ string, ids []string) (out []domain.HandoffLive, err error) {
	err = l.server(func() error { out, err = l.hf.server.States(ctx, "", ids); return err })
	return out, err
}

func (l *inproc) Quit(ctx context.Context, _ domain.Server, _, id string) error {
	return l.server(func() error { return l.hf.server.Quit(ctx, "", id) })
}

func (l *inproc) Pack(ctx context.Context, _ domain.Server, _, id, dir string) (*domain.HandoffBackInfo, error) {
	var buf bytes.Buffer
	if err := l.server(func() error { return l.hf.server.Pack(ctx, "", id, &buf) }); err != nil {
		return nil, err
	}
	var back domain.HandoffBackInfo
	got, err := handoff.Wire{}.Read(&buf, dir, &back, app.BackParts)
	if err != nil {
		return nil, err
	}
	mustDo(l.hf.t, os.Rename(got[app.PartBack], filepath.Join(dir, app.PartBack)),
		os.Rename(got[app.PartChat], filepath.Join(dir, app.PartChat)))
	if l.afterPack != nil {
		l.afterPack(dir)
	}
	return &back, nil
}

func (l *inproc) Clean(ctx context.Context, _ domain.Server, _, id string, token []byte) (c *app.HandoffCleaned, err error) {
	var in io.Reader
	if len(token) > 0 {
		in = bytes.NewReader(token)
	}
	err = l.server(func() error { c, err = l.hf.server.Clean(ctx, "", id, in); return err })
	return c, err
}

func (l *inproc) RefusesEmptyToken(context.Context, domain.Server, string) (bool, error) {
	return l.refuses, nil
}

func (l *inproc) Attach(s domain.Server, tmux string) []string { return handoff.Link{}.Attach(s, tmux) }

func (l *inproc) Install(context.Context, domain.Server, string, string) (string, error) {
	if l.install == nil {
		return "", io.EOF
	}
	l.install()
	return "/home/copysse/.local/bin/copysse", nil
}

// TestHandoffRsyncForkStop: con el árbol entero (rsync) y la conversación
// cambiada en los dos lados, --stop cierra el agente con sus teclas, lo de
// aquí queda como rama y, con --keep-remote, el servidor no se toca.
func TestHandoffRsyncForkStop(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.project()
	ctx := context.Background()
	hf.a.use()
	res, err := hf.local.Start(ctx, app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Snapshot: domain.SnapshotRsync,
		Auth: "none"}, gate(true))
	if err != nil {
		t.Fatal(err)
	}
	rec := res.Record
	if _, err := os.Stat(filepath.Join(rec.WorkDir, ".env")); err == nil {
		t.Fatal("con rsync viajó el .env sin --with-file")
	}
	hf.s.appendTo(hoID, "allí")
	hf.a.appendTo(hoID, "aquí")
	hf.a.use()
	back, err := hf.local.Back(ctx, app.HandoffBackRequest{ID: rec.ID, Stop: true, KeepRemote: true}, gate(true))
	if err != nil || back.Chat != app.ChatForked || back.ForkID == "" || back.Cleaned || len(hf.tmux.keys) != 2 {
		t.Fatalf("back: %+v %v (teclas %v)", back, err, hf.tmux.keys)
	}
	if !hf.a.has("allí") || !hf.a.has("aquí") || !hf.space.WorkExists(rec.Work) {
		t.Fatal("se perdió una de las dos líneas o se limpió el servidor con --keep-remote")
	}
}

// TestHandoffRefusals: sin servidor válido, con la conversación abierta,
// «Copiar mi sesión», la llave sin guardar, --snapshot git sin repositorio
// y un --with-file fuera del proyecto, nada sale de este equipo.
func TestHandoffRefusals(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.a.chat(hoID, "sin git")
	ctx := context.Background()
	base := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj}
	for name, c := range map[string]struct {
		req  func(app.HandoffRequest) app.HandoffRequest
		want error
	}{
		"creds":      {func(r app.HandoffRequest) app.HandoffRequest { r.Auth = "creds"; return r }, app.ErrUsage},
		"token":      {func(r app.HandoffRequest) app.HandoffRequest { r.Auth = "token"; return r }, app.ErrUsage},
		"git":        {func(r app.HandoffRequest) app.HandoffRequest { r.Snapshot = "git"; return r }, app.ErrUsage},
		"fuera":      {func(r app.HandoffRequest) app.HandoffRequest { r.Files = []string{"/etc/passwd"}; return r }, app.ErrUsage},
		"servidor":   {func(r app.HandoffRequest) app.HandoffRequest { r.Server = "otro"; return r }, app.ErrUsage},
		"otra_forma": {func(r app.HandoffRequest) app.HandoffRequest { r.Snapshot = "zip"; return r }, app.ErrUsage},
	} {
		hf.a.use()
		if _, err := hf.local.Start(ctx, c.req(base), gate(true)); !errorsIs(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	pid := filepath.Join(hf.a.home, ".claude", "sessions", "1.json")
	mustDo(t, os.MkdirAll(filepath.Dir(pid), 0o700), os.WriteFile(pid, []byte(`{"pid":`+itoa(os.Getpid())+`,"sessionId":"`+hoID+`"}`), 0o600))
	if _, err := hf.local.Start(ctx, base, gate(true)); !errorsIs(err, app.ErrChatOpen) {
		t.Errorf("abierta: %v", err)
	}
	mustDo(t, os.Remove(pid))
	res, err := hf.local.Start(ctx, base, gate(true))
	if err != nil || res.Record.Snapshot.Kind != domain.SnapshotRsync || !hf.space.WorkExists(res.Record.Work) {
		t.Fatalf("sin git, con rsync: %+v %v", res, err)
	}
}

// TestHandoffChecks: sin copysse, con un tmux antiguo o poco disco, la
// comprobación falla (código 6) y nada sale (con un copysse antiguo,
// TestHandoffOldCopysse); --dry-run con
// --install-copysse solo avisa; un servidor de otra arquitectura no recibe
// el binario.
func TestHandoffChecks(t *testing.T) {
	hf := newHandoffFlow(t)
	hf.a.chat(hoID, "x")
	ctx := context.Background()
	ga := hf.a.graph()
	mk := func(f app.ServerFacts) *app.Handoff {
		h, err := app.NewHandoff(app.HandoffDeps{Hub: ga.Hub, Prober: factsOf(f), Link: &inproc{hf: hf},
			Snapshots: gitsnap.Snapshots{}, Records: handoff.Records{Dir: t.TempDir()}, Runtimes: fakeRuntimes{},
			Version: "1.2.0", GOOS: "linux", GOARCH: "amd64", Self: func() (string, error) { return "/x", nil },
			Rand: func() string { return "0000" }})
		mustDo(t, err)
		return h
	}
	good, _ := fakeFacts{}.Probe(ctx, domain.Server{})
	req := app.HandoffRequest{Server: "vps", ProjectDir: hf.a.proj, Auth: "none"}
	for name, edit := range map[string]func(*app.ServerFacts){
		"sin copysse": func(f *app.ServerFacts) { f.CopyssePath = "" },
		"tmux viejo":  func(f *app.ServerFacts) { f.Versions["tmux"] = "tmux 1.8" },
		"disco":       func(f *app.ServerFacts) { f.FreeKB = 10 },
		"sin claude":  func(f *app.ServerFacts) { delete(f.Versions, "claude") },
	} {
		f := *good
		f.Versions = map[string]string{"tmux": "tmux 3.4", "claude": "2.1.332", "copysse": "copysse 1.2.3"}
		edit(&f)
		var cf *app.CheckFailed
		hf.a.use()
		if _, err := mk(f).Start(ctx, req, gate(true)); !errorsAs(err, &cf) || !errorsIs(err, app.ErrEnvIncomplete) {
			t.Errorf("%s: %v", name, err)
		}
	}
	missing := *good
	missing.CopyssePath = ""
	dry := req
	dry.DryRun, dry.InstallCopysse = true, true
	hf.a.use()
	res, err := mk(missing).Start(ctx, dry, gate(true))
	if err != nil || !res.DryRun || res.Preview == nil {
		t.Fatalf("--dry-run --install-copysse: %+v %v", res, err)
	}
	missing.Arch = "aarch64"
	dry.DryRun = false
	if _, err := mk(missing).Start(ctx, dry, gate(true)); !errorsIs(err, app.ErrEnvIncomplete) {
		t.Fatalf("otra arquitectura: %v", err)
	}
}

type factsOf app.ServerFacts

func (f factsOf) Probe(context.Context, domain.Server) (*app.ServerFacts, error) {
	out := app.ServerFacts(f)
	return &out, nil
}

func itoa(n int) string { return strconv.Itoa(n) }

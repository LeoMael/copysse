package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// event es un evento emitido.
type event struct {
	name    string
	payload any
}

// fakeEvents guarda los eventos en orden y deja esperarlos.
type fakeEvents struct{ ch chan event }

func newFakeEvents() *fakeEvents { return &fakeEvents{ch: make(chan event, 64)} }

func (f *fakeEvents) Emit(name string, payload any) { f.ch <- event{name, payload} }

// next espera el siguiente evento y comprueba su nombre.
func (f *fakeEvents) next(t *testing.T, name string) event {
	t.Helper()
	select {
	case e := <-f.ch:
		if e.name != name {
			t.Fatalf("evento %s (%+v), se esperaba %s", e.name, e.payload, name)
		}
		return e
	case <-time.After(3 * time.Second):
		t.Fatalf("no llegó el evento %s", name)
	}
	return event{}
}

// none comprueba que no llega ningún evento más.
func (f *fakeEvents) none(t *testing.T) {
	t.Helper()
	select {
	case e := <-f.ch:
		t.Fatalf("evento de más: %s %+v", e.name, e.payload)
	case <-time.After(50 * time.Millisecond):
	}
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type fakeDialogs struct{ path string }

func (d fakeDialogs) OpenFile(string, string) (string, error) { return d.path, nil }
func (d fakeDialogs) OpenFileIn(_, dir, _ string) (string, error) {
	return dir + d.path, nil
}
func (d fakeDialogs) OpenDir(string) (string, error)          { return d.path, nil }
func (d fakeDialogs) SaveFile(string, string) (string, error) { return d.path, nil }

// fakeTool es una herramienta con catálogo y nombre para mostrar.
type fakeTool struct {
	id  domain.ToolID
	exp bool
}

func (t fakeTool) ID() domain.ToolID                     { return t.id }
func (t fakeTool) Detect(context.Context) (string, bool) { return "1.2.3", true }
func (t fakeTool) Layout() app.AccountLayout             { return nil }
func (t fakeTool) DisplayName() string                   { return "Fake " + string(t.id) }
func (t fakeTool) Experimental() bool                    { return t.exp }
func (t fakeTool) ListSessions(context.Context, domain.Account, app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	return nil, nil, nil
}
func (t fakeTool) FindSession(context.Context, domain.Account, string) ([]domain.Session, error) {
	return nil, nil
}

type fakeTools struct{ tools []app.Tool }

func (f fakeTools) Get(id domain.ToolID) (app.Tool, bool) {
	for _, t := range f.tools {
		if t.ID() == id {
			return t, true
		}
	}
	return nil, false
}
func (f fakeTools) All() []app.Tool { return f.tools }

// fakeSessions delega en funciones de cada prueba.
type fakeSessions struct {
	list    func(app.SessionQuery) (*app.SessionList, error)
	export  func(context.Context, app.ExportRequest, app.Confirmer) (*app.ExportResult, error)
	imp     func(context.Context, app.Confirmer) (*app.ImportResult, error)
	inspect func(string) (*app.BundleInspection, error)
}

func (f *fakeSessions) ListSessions(_ context.Context, _ app.Target, q app.SessionQuery) (*app.SessionList, error) {
	return f.list(q)
}
func (f *fakeSessions) ExportSessions(ctx context.Context, _ app.Target, r app.ExportRequest, c app.Confirmer) (*app.ExportResult, error) {
	return f.export(ctx, r, c)
}
func (f *fakeSessions) ImportSessions(ctx context.Context, _ string, _ app.Target, _ app.ImportRequest, c app.Confirmer) (*app.ImportResult, error) {
	return f.imp(ctx, c)
}
func (f *fakeSessions) Inspect(_ context.Context, p string) (*app.BundleInspection, error) {
	return f.inspect(p)
}

type fakeAccounts struct {
	addMany func(context.Context, int, app.Confirmer) (*app.AddManyResult, error) // nil = ErrUnsupported
	login   func(context.Context, app.TokenFlowUI) (*app.LoginResult, error)      // nil = ErrUnsupported
}

func (f fakeAccounts) AddMany(ctx context.Context, _ domain.ToolID, n int, c app.Confirmer) (*app.AddManyResult, error) {
	if f.addMany == nil {
		return nil, app.ErrUnsupported
	}
	return f.addMany(ctx, n, c)
}
func (f fakeAccounts) Login(ctx context.Context, _ app.Target, ui app.TokenFlowUI) (*app.LoginResult, error) {
	if f.login == nil {
		return nil, app.ErrUnsupported
	}
	return f.login(ctx, ui)
}

func (fakeAccounts) Add(context.Context, app.AddAccountRequest, app.Confirmer) (*app.AddAccountResult, error) {
	return nil, app.ErrUnsupported
}
func (fakeAccounts) Remove(context.Context, app.RemoveAccountRequest, app.Confirmer) (*app.RemoveAccountResult, error) {
	return nil, app.ErrUnsupported
}
func (fakeAccounts) Use(context.Context, app.Target, domain.Shell, bool) (*app.UseResult, error) {
	return nil, app.ErrUnsupported
}

type fakeOverview struct {
	rows  []app.OverviewRow
	usage []app.UsageRow
}

func (f fakeOverview) Overview(context.Context, domain.ToolID) ([]app.OverviewRow, error) {
	return f.rows, nil
}

func (f fakeOverview) Usage(context.Context, domain.ToolID) ([]app.UsageRow, error) {
	return f.usage, nil
}

func (f fakeOverview) ProbeUsage(_ context.Context, tool domain.ToolID, name string) (app.UsageRow, error) {
	for _, r := range f.usage {
		if r.Account.Tool == tool && r.Account.Name == name {
			return r, nil
		}
	}
	return app.UsageRow{}, app.ErrUnknownAccount
}

type fakeResolver struct{}

func (fakeResolver) Resolve(_ context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	if name == "" {
		name = domain.DefaultAccount
	}
	return domain.Account{Tool: tool, Name: name, Home: "/home/u/." + string(tool)}, nil
}
func (fakeResolver) ListAccounts(context.Context, domain.ToolID) ([]domain.Account, error) {
	return nil, nil
}

// fakeAuth registra lo que recibe (para ver que el secreto llega al caso
// de uso) y deja a la prueba decidir el resultado.
type fakeAuth struct {
	gotToken  string
	gotPass   string
	gotImport []app.Target // destinos que recibe ImportOrMain
	export    func(context.Context, app.Confirmer) (*app.AuthExportResult, error)
	imp       func(context.Context, app.Confirmer) (*app.AuthInstallResult, error) // nil = ErrUnsupported
	removeErr error
	removed   []string
	auto      func(context.Context, app.TokenFlowUI) (*app.AuthInstallResult, error) // nil = ErrUnsupported
	live      *app.LiveCheck                                                         // nil = ErrUnsupported
}

func (f *fakeAuth) TokenUserEnv(context.Context, app.Target, app.Confirmer) (*app.UserEnvResult, error) {
	return nil, app.ErrUnsupported
}

func (f *fakeAuth) ProbeLive(context.Context, app.Target) (*app.LiveCheck, error) {
	if f.live == nil {
		return nil, app.ErrUnsupported
	}
	return f.live, nil
}

func (f *fakeAuth) AutoToken(ctx context.Context, _ app.Target, ui app.TokenFlowUI) (*app.AuthInstallResult, error) {
	if f.auto == nil {
		return nil, app.ErrUnsupported
	}
	return f.auto(ctx, ui)
}

func (f *fakeAuth) Status(context.Context, app.Target, bool) ([]app.AccountAuth, error) {
	return nil, nil
}
func (f *fakeAuth) InstallToken(_ context.Context, _ app.Target, token string) (*app.AuthInstallResult, error) {
	f.gotToken = token
	return &app.AuthInstallResult{}, nil
}
func (f *fakeAuth) Export(ctx context.Context, _ app.Target, _ domain.AuthMode, _ string, c app.Confirmer) (*app.AuthExportResult, error) {
	return f.export(ctx, c)
}
func (f *fakeAuth) ImportOrMain(ctx context.Context, _ string, tg app.Target, c app.Confirmer) (*app.AuthInstallResult, error) {
	f.gotImport = append(f.gotImport, tg)
	if f.imp == nil {
		return nil, app.ErrUnsupported
	}
	return f.imp(ctx, c)
}

// RemoveFile pregunta como app.Auth.RemoveFile (ConfirmApply, sin peligro).
func (f *fakeAuth) RemoveFile(ctx context.Context, path string, c app.Confirmer) (bool, error) {
	ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmApply, Text: "¿Borrar " + path + " ahora?"})
	if err != nil || !ok {
		return false, err
	}
	if f.removeErr != nil {
		return false, fmt.Errorf("no se pudo borrar: %w", f.removeErr)
	}
	f.removed = append(f.removed, path)
	return true, nil
}

// fakeFiles devuelve la detección configurada.
type fakeFiles struct {
	det *app.FileDetection
	err error
}

func (f *fakeFiles) DetectFile(context.Context, string) (*app.FileDetection, error) {
	return f.det, f.err
}

type fakeDoctor struct{}

// fakeSetup es app.Setup con un plan fijo; Apply confirma una vez.
type fakeSetup struct {
	first bool
	items []app.SetupItem
	got   []string
}

func (f *fakeSetup) FirstRun(context.Context) (bool, error) { return f.first, nil }
func (f *fakeSetup) Plan(context.Context) ([]app.SetupItem, error) {
	return f.items, nil
}
func (f *fakeSetup) Apply(ctx context.Context, ids []string, c app.Confirmer) (*app.SetupResult, error) {
	f.got = ids
	ok, err := c.Confirm(ctx, domain.Confirmation{ID: app.ConfirmFix, Text: "¿Hacer estos cambios?"})
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, app.ErrCanceled
	}
	return &app.SetupResult{Marked: true}, nil
}

func (fakeDoctor) Run(context.Context, string) (*app.DoctorReport, error) {
	return &app.DoctorReport{}, nil
}

// harness es un puente con fakes.
type harness struct {
	api    *API
	ev     *fakeEvents
	sess   *fakeSessions
	auth   *fakeAuth
	files  *fakeFiles
	accts  *fakeAccounts
	setup  *fakeSetup
	srv    *fakeServers
	hub    *fakeHub
	team   *fakeTeam
	hand   *fakeHandoff
	cont   *fakeContent
	chats  *fakeChats
	ext    *fakeExt
	skill  *fakeSkills
	remote *fakeServerSessions
	dev    *fakeDevices
	tools  *fakeTools
	// phrases son las frases con las que se construyó el último Servers/Hub.
	ws      *fakeWorkspaces
	runs    *fakeRuns
	loose   *fakeLoose
	sum     *fakeSummary
	phrases app.Passphrases
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{ev: newFakeEvents(), sess: &fakeSessions{}, auth: &fakeAuth{}, files: &fakeFiles{},
		accts: &fakeAccounts{}, setup: &fakeSetup{}, srv: &fakeServers{}, hub: &fakeHub{}, team: &fakeTeam{},
		hand: &fakeHandoff{}, runs: &fakeRuns{}, ws: &fakeWorkspaces{}, loose: &fakeLoose{}, sum: &fakeSummary{}, cont: &fakeContent{}, chats: &fakeChats{}, ext: &fakeExt{}, skill: &fakeSkills{},
		remote: &fakeServerSessions{}, dev: &fakeDevices{}, tools: &fakeTools{tools: []app.Tool{fakeTool{id: "claude"}, fakeTool{id: "agy", exp: true}}}}
	d := Deps{Tools: h.tools,
		Sessions: h.sess, Accounts: h.accts, Overview: fakeOverview{}, Resolver: fakeResolver{},
		Auth: h.auth, Doctor: fakeDoctor{}, Setup: h.setup, Files: h.files, Events: h.ev, Dialogs: fakeDialogs{path: "/elegido"},
		Server: HubDeps{Servers: h.srv, Hub: h.hub, Team: h.team, Handoff: h.hand, Content: h.cont,
			Workspaces: h.ws, Loose: h.loose, Summary: h.sum,
			WorkspacesWith: func(p app.Passphrases) (WorkspacesService, error) {
				h.phrases = p
				return h.ws, nil
			},
			LooseWith: func(p app.Passphrases) (LooseService, error) {
				h.phrases = p
				return h.loose, nil
			},
			RunsWith: func(p app.Passphrases) (ServerRunService, error) {
				h.phrases = p
				return h.runs, nil
			},
			With: func(p app.Passphrases) (ServersService, HubService, error) {
				h.phrases = p
				return h.srv, h.hub, nil
			},
			TeamWith: func(p app.Passphrases) (TeamService, error) {
				h.phrases = p
				return h.team, nil
			}},
		Manage: ManageDeps{Chats: h.chats, Extensions: h.ext, Skills: h.skill, Sessions: h.remote, Devices: h.dev,
			ExtensionsWith: func(pass string) (ExtensionsService, error) {
				h.ext.gotPass = pass
				return h.ext, nil
			}},
		AuthWith: func(pass string) (AuthService, error) {
			h.auth.gotPass = pass
			return h.auth, nil
		},
		Clock:    func() time.Time { return time.Date(2026, 11, 14, 10, 30, 0, 0, time.UTC) },
		HomeDir:  func() (string, error) { return "/home/u", nil },
		RealPath: func(p string) (string, error) { return p, nil }}
	api, err := New(d)
	if err != nil {
		t.Fatal(err)
	}
	h.api = api
	t.Cleanup(func() { Shutdown(api) })
	return h
}

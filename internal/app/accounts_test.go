package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

type accountsEnv struct {
	tool   *fullTool
	repo   *apptest.Repo
	shell  *fakeShell
	homes  *fakeHomes
	tokens *apptest.Tokens
	fs     *apptest.Installer
	conf   *fakeConfirmer
	cf     Confirmer
	src    apptest.Source[Tool]
	svc    *Accounts
	res    *AccountResolver
	shs    *ShellSetup
	creds  *Credentials
	ov     *AccountOverview
}

func newAccountsEnv() *accountsEnv {
	e := &accountsEnv{tool: newFullTool(), shell: &fakeShell{}, homes: &fakeHomes{existing: map[string]bool{}},
		tokens: &apptest.Tokens{Has: map[string]bool{}}, fs: &apptest.Installer{}, conf: &fakeConfirmer{}}
	e.repo = newRepo(
		domain.Account{Tool: domain.ToolClaude, Name: "zeta", Home: "/home/u/.fake-zeta", Command: "fake-zeta"},
		domain.Account{Tool: domain.ToolClaude, Name: "alfa", Home: "/home/u/.fake-alfa", Command: "fake-alfa"},
		domain.Account{Tool: domain.ToolCodex, Name: "otra", Home: "/c"},
	)
	e.cf = reviewingConfirmer{fakeConfirmer: e.conf}
	e.build(apptest.Source[Tool]{e.tool, &bareTool{id: domain.ToolAgy}}, e.shell)
	return e
}

// build (re)construye los servicios de cuentas con src y sh (sh también es
// ShellLister y ShellRC si los implementa; si no, se usan los de prueba).
func (e *accountsEnv) build(src apptest.Source[Tool], sh ShellIntegration) {
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	var err error
	e.src = src
	e.res, err = NewAccountResolver(src, e.repo)
	must(err)
	lister, rc := shellPorts(sh)
	e.svc, err = NewAccounts(AccountsDeps{Tools: src, Resolver: e.res, Repo: e.repo, Shell: sh, Lister: lister,
		Homes: e.homes, Tokens: e.tokens, FS: e.fs, Clock: apptest.Clock})
	must(err)
	e.shs, err = NewShellSetup(e.repo, sh, lister, rc)
	must(err)
	e.creds, err = NewCredentials(src, e.res)
	must(err)
	e.ov, err = NewAccountOverview(src, e.res, e.repo, e.homes)
	must(err)
}

// shellPorts devuelve sh como ShellLister y ShellRC si los implementa, o
// unos de prueba que no listan nada y no saben qué rc usar.
func shellPorts(sh ShellIntegration) (ShellLister, ShellRC) {
	var lister ShellLister = noLister{}
	var rc ShellRC = noRC{}
	if l, ok := sh.(ShellLister); ok {
		lister = l
	}
	if r, ok := sh.(ShellRC); ok {
		rc = r
	}
	return lister, rc
}

type noLister struct{}

func (noLister) ShellFunctions([]domain.Account) ([]ShellFunction, error) { return nil, nil }
func (noLister) ShadowWarning(string) string                              { return "" }

type noRC struct{}

func (noRC) DefaultRC() (string, error)                          { return "", errFake }
func (noRC) PlanRC(context.Context, string) (*RCPlan, error)     { return nil, errFake }
func (noRC) ApplyRC(context.Context, *RCPlan) (*RCResult, error) { return nil, errFake }

func TestResolve(t *testing.T) {
	e := newAccountsEnv()
	ctx := context.Background()
	def, err := e.res.Resolve(ctx, domain.ToolClaude, "")
	if err != nil || !def.IsDefault || def.Home != "/home/u/.fake" || def.Name != domain.DefaultAccount {
		t.Errorf("principal = %+v, %v", def, err)
	}
	alfa, err := e.res.Resolve(ctx, domain.ToolClaude, "alfa")
	if err != nil || alfa.Command != "fake-alfa" || alfa.IsDefault {
		t.Errorf("alfa = %+v, %v", alfa, err)
	}
	if _, err := e.res.Resolve(ctx, domain.ToolClaude, "nadie"); err == nil {
		t.Error("cuenta inexistente sin error")
	}
	if _, err := e.res.Resolve(ctx, domain.ToolClaude, "Mal Nombre"); err == nil {
		t.Error("nombre no válido sin error")
	}
	agy, err := e.res.Resolve(ctx, domain.ToolAgy, "default")
	if err != nil || agy.Home != "" || !agy.IsDefault {
		t.Errorf("agy sin layout = %+v, %v", agy, err)
	}
	e.repo.GetErr = errFake
	if _, err := e.res.Resolve(ctx, domain.ToolClaude, "alfa"); !errors.Is(err, errFake) {
		t.Errorf("error del registro: %v", err)
	}
}

func TestListAccountsDefaultFirst(t *testing.T) {
	e := newAccountsEnv()
	got, err := e.res.ListAccounts(context.Background(), domain.ToolClaude)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range got {
		names = append(names, a.Name)
	}
	if want := []string{"default", "alfa", "zeta"}; !reflect.DeepEqual(names, want) {
		t.Errorf("cuentas = %v", names)
	}
}

func TestAddAccount(t *testing.T) {
	e := newAccountsEnv()
	e.tool.provision = &ProvisionPlan{Install: fsplan.Plan{Ops: []fsplan.Op{fsplan.Put{Dst: "/home/u/.fake-nueva/settings.json"}}},
		Items: []string{"settings.json"}, Warnings: []domain.Warning{{Code: domain.WarnGeneric, Text: "ojo"}}}
	res, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "nueva", Copy: []string{"settings"}}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	acc := res.Preview.Account
	if acc.Home != "/home/u/.fake-nueva" || acc.Command != "claude-nueva" {
		t.Errorf("cuenta = %+v", acc)
	}
	if !reflect.DeepEqual(e.homes.created, []string{acc.Home}) || len(e.fs.Plans) != 1 || len(e.repo.Saved) != 1 {
		t.Errorf("creada=%v planes=%d guardadas=%d", e.homes.created, len(e.fs.Plans), len(e.repo.Saved))
	}
	if len(e.shell.got) != 4 || len(res.ShellFiles) != 1 {
		t.Errorf("shell recibió %d cuentas", len(e.shell.got))
	}
	if res.Preview.From == nil || res.Preview.From.Name != "default" || len(res.Preview.Warnings) != 1 {
		t.Errorf("preview = %+v", res.Preview)
	}
	if got := e.conf.AskedIDs(); !reflect.DeepEqual(got, []string{domain.ConfirmCreate}) {
		t.Errorf("preguntas = %v", got)
	}
}

func TestAddAccountRejects(t *testing.T) {
	ctx := context.Background()
	cases := map[string]AddAccountRequest{
		"principal":     {Tool: domain.ToolClaude, Name: "default"},
		"nombre":        {Tool: domain.ToolClaude, Name: "-x"},
		"ya existe":     {Tool: domain.ToolClaude, Name: "alfa"},
		"comando":       {Tool: domain.ToolClaude, Name: "b", Command: "1x; rm"},
		"sin cuentas":   {Tool: domain.ToolAgy, Name: "b"},
		"sin registrar": {Tool: domain.ToolCodex, Name: "b"},
		"carpeta":       {Tool: domain.ToolClaude, Name: "ocupada"},
	}
	for name, req := range cases {
		e := newAccountsEnv()
		e.homes.existing["/home/u/.fake-ocupada"] = true
		if _, err := e.svc.Add(ctx, req, e.cf); err == nil {
			t.Errorf("%s: sin error", name)
		}
		if len(e.homes.created)+len(e.repo.Saved) != 0 {
			t.Errorf("%s: escribió algo", name)
		}
	}
	e := newAccountsEnv()
	e.conf.Deny = map[string]bool{domain.ConfirmCreate: true}
	if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "b"}, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelar: %v", err)
	}
	if len(e.homes.created) != 0 {
		t.Error("creó la carpeta tras cancelar")
	}
}

func TestAddAccountProvisionFailure(t *testing.T) {
	e := newAccountsEnv()
	e.tool.provision = &ProvisionPlan{Items: []string{"settings.json"}}
	e.fs.Err = errFake
	res, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "b", Copy: []string{"settings"}}, e.cf)
	if !errors.Is(err, errFake) || res == nil || len(e.repo.Saved) != 0 {
		t.Errorf("err=%v res=%v guardadas=%d", err, res, len(e.repo.Saved))
	}
}

func TestRemoveAccount(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake-alfa"] = true
	e.tokens.Has["alfa"] = true
	e.tool.sessions = []domain.Session{{ID: "a", Running: true}, {ID: "b"}}
	res, err := e.svc.Remove(context.Background(), RemoveAccountRequest{Tool: domain.ToolClaude, Name: "alfa", Logout: true}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if !res.LoggedOut || res.BackupDir != "/backup/.fake-alfa" || !res.TokenDeleted || !res.Unregistered {
		t.Errorf("resultado = %+v", res)
	}
	if !reflect.DeepEqual(e.repo.Deleted, []string{"claude/alfa"}) || len(e.shell.got) == 0 {
		t.Errorf("borradas=%v", e.repo.Deleted)
	}
	if len(res.Preview.Warnings) != 1 || res.Preview.Warnings[0].Code != domain.WarnSessionRunning {
		t.Errorf("avisos = %+v", res.Preview.Warnings)
	}
	if q := e.conf.Asked; len(q) != 1 || !q[0].Danger {
		t.Errorf("preguntas = %+v", q)
	}
}

func TestRemoveAccountEdgeCases(t *testing.T) {
	ctx := context.Background()
	e := newAccountsEnv()
	if _, err := e.svc.Remove(ctx, RemoveAccountRequest{Tool: domain.ToolClaude, Name: "nadie"}, e.cf); err == nil {
		t.Error("cuenta inexistente sin error")
	}
	if _, err := e.svc.Remove(ctx, RemoveAccountRequest{Tool: domain.ToolClaude, Name: "default"}, e.cf); err == nil {
		t.Error("quitar la principal sin error")
	}
	e = newAccountsEnv()
	e.tokens.Has["huerfana"] = true
	e.tool.logoutErr = errFake
	res, err := e.svc.Remove(ctx, RemoveAccountRequest{Tool: domain.ToolClaude, Name: "huerfana", Logout: true}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if res.Unregistered || res.BackupDir != "" || !res.TokenDeleted || e.tool.loggedOut {
		t.Errorf("huérfana = %+v", res)
	}
	if len(res.Preview.Warnings) != 1 {
		t.Errorf("avisos = %+v", res.Preview.Warnings)
	}
	e = newAccountsEnv()
	e.homes.existing["/home/u/.fake-alfa"] = true
	e.tool.logoutErr = errFake
	res, err = e.svc.Remove(ctx, RemoveAccountRequest{Tool: domain.ToolClaude, Name: "alfa", Logout: true}, e.cf)
	if err != nil || res.LoggedOut || len(res.Warnings) != 1 {
		t.Errorf("logout fallido: %+v, %v", res, err)
	}
	e = newAccountsEnv()
	e.conf.Deny = map[string]bool{domain.ConfirmRemoveAcct: true}
	if _, err := e.svc.Remove(ctx, RemoveAccountRequest{Tool: domain.ToolClaude, Name: "alfa"}, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelar: %v", err)
	}
	if len(e.repo.Deleted) != 0 {
		t.Error("borró tras cancelar")
	}
}

func TestUseAccount(t *testing.T) {
	e := newAccountsEnv()
	e.shell.installed = true
	res, err := e.svc.Use(context.Background(), Target{Tool: domain.ToolClaude, Account: "alfa"}, domain.ShellSh, false)
	if err != nil {
		t.Fatal(err)
	}
	want := &UseResult{Account: res.Account, Launcher: "fake-alfa", EnvVar: "FAKE_DIR", Home: "/home/u/.fake-alfa",
		Shell: domain.ShellSh, ShellReady: true, ToolCmd: "claude"}
	if !reflect.DeepEqual(res, want) {
		t.Errorf("Use = %+v", res)
	}
	if _, err := e.svc.Use(context.Background(), Target{Tool: domain.ToolClaude, Account: "nadie"}, domain.ShellSh, false); err == nil {
		t.Error("cuenta inexistente sin error")
	}
}

func TestCapabilities(t *testing.T) {
	full := Capabilities(newFullTool())
	if full != (domain.Capabilities{Sessions: true, Export: true, Import: true, Auth: true, Accounts: true, LoginGuide: true}) {
		t.Errorf("completa = %+v", full)
	}
	if bare := Capabilities(&bareTool{id: domain.ToolAgy}); bare != (domain.Capabilities{}) {
		t.Errorf("mínima = %+v", bare)
	}
	noEnv := Capabilities(&bareTool{id: domain.ToolOpenCode, layout: testLayout("")})
	if noEnv.Accounts {
		t.Error("layout sin variable no debe contar como cuentas múltiples")
	}
}

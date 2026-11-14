package app

import (
	"context"
	"errors"
	"testing"

	"copysse/internal/domain"
)

// withActivation reconstruye Accounts y ShellSetup con lanzadores y PATH.
func (e *accountsEnv) withActivation(li LauncherInstaller, up UserPath) {
	lister, rc := shellPorts(e.shell)
	var err error
	e.svc, err = NewAccounts(AccountsDeps{Tools: e.src, Resolver: e.res, Repo: e.repo, Shell: e.shell, Lister: lister,
		Homes: e.homes, Tokens: e.tokens, FS: e.fs, Launchers: li, Path: up})
	if err != nil {
		panic(err)
	}
	if e.shs, err = NewShellSetup(e.repo, e.shell, lister, rc); err != nil {
		panic(err)
	}
	e.shs.WithActivation(li, up)
}

// Crear una cuenta pone al día los lanzadores y dice si su comando ya
// funciona desde cualquier terminal.
func TestAccountsAddSyncsLaunchers(t *testing.T) {
	e := newAccountsEnv()
	li := &fakeLaunchers{rep: LauncherReport{BinDir: "/home/u/.local/bin", Commands: []string{"claude2"}}}
	e.withActivation(li, &fakePath{canAdd: true})
	res, err := e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if len(li.synced) != 1 || len(li.synced[0]) != len(e.repo.Accs) {
		t.Fatalf("sync con %v", li.synced)
	}
	if res.Launchers == nil || res.Access == nil || res.Access.Command != "claude2" || !res.Access.Launcher ||
		res.Access.OnPath || !res.Access.CanAddPath {
		t.Errorf("acceso: %+v %+v", res.Launchers, res.Access)
	}
	// Un fallo de los lanzadores no deshace la cuenta: queda como aviso.
	li2 := &failingLaunchers{}
	e.withActivation(li2, nil)
	res, err = e.svc.Add(context.Background(), AddAccountRequest{Tool: domain.ToolClaude, Name: "otra"}, e.cf)
	if err != nil || res.Launchers == nil || len(res.Launchers.Warnings) != 1 {
		t.Errorf("fallo de los lanzadores: %+v %v", res, err)
	}
}

type failingLaunchers struct{}

func (failingLaunchers) SyncLaunchers(context.Context, []domain.Account) (*LauncherReport, error) {
	return nil, errFake
}
func (failingLaunchers) LauncherStatus(context.Context, []domain.Account) (*LauncherReport, error) {
	return nil, errFake
}

// shell-init prepara el cambio del PATH si los lanzadores no están en él y
// lo aplica, tras confirmarlo, con InstallPath.
func TestShellInitPlansPath(t *testing.T) {
	e := newAccountsEnv()
	li := &fakeLaunchers{rep: LauncherReport{BinDir: "/home/u/.local/bin", Commands: []string{"fake-alfa"}}}
	up := &fakePath{canAdd: true}
	e.withActivation(li, up)
	ctx := context.Background()
	res, err := e.shs.ShellInit(ctx, ShellInitRequest{})
	if err != nil || res.Launchers == nil || res.PathPlan == nil || res.PathPlan.Dir != "/home/u/.local/bin" {
		t.Fatalf("ShellInit: %+v %v", res, err)
	}
	e.conf.Deny = map[string]bool{domain.ConfirmApply: true}
	if _, err := e.shs.InstallPath(ctx, res.PathPlan, e.cf); !errors.Is(err, ErrCanceled) || len(up.applied) != 0 {
		t.Errorf("cancelado: %v %v", err, up.applied)
	}
	e.conf.Deny = nil
	if r, err := e.shs.InstallPath(ctx, res.PathPlan, e.cf); err != nil || !r.Changed || len(up.applied) != 1 {
		t.Errorf("InstallPath: %+v %v", r, err)
	}
	// Sin poder cambiarlo (Unix): solo la pista.
	up.canAdd = false
	if res, _ := e.shs.ShellInit(ctx, ShellInitRequest{}); res.PathPlan != nil || res.PathHint == "" {
		t.Errorf("pista: %+v", res)
	}
	// Ya en el PATH: nada.
	up.on = true
	if res, _ := e.shs.ShellInit(ctx, ShellInitRequest{}); res.PathPlan != nil || res.PathHint != "" {
		t.Errorf("en el PATH: %+v", res)
	}
	if r, err := e.shs.InstallPath(ctx, nil, e.cf); r != nil || err != nil {
		t.Errorf("sin plan: %+v %v", r, err)
	}
}

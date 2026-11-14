package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// fullShell es un ShellIntegration que además lista funciones e instala el rc.
type fullShell struct {
	fakeShell
	shadow   map[string]string
	rcErr    error
	plan     *RCPlan
	applied  []*RCPlan
	applyErr error
}

func (s *fullShell) ShellFunctions(accs []domain.Account) ([]ShellFunction, error) {
	var out []ShellFunction
	for _, a := range accs {
		out = append(out, ShellFunction{Account: a, Command: a.Launcher(), Home: a.Home})
	}
	return out, nil
}
func (s *fullShell) ShadowWarning(cmd string) string { return s.shadow[cmd] }
func (s *fullShell) DefaultRC() (string, error)      { return "/home/u/.bashrc", s.rcErr }
func (s *fullShell) PlanRC(_ context.Context, rc string) (*RCPlan, error) {
	if s.plan != nil {
		return s.plan, nil
	}
	return &RCPlan{RC: rc, Line: ". x", Shell: "bash"}, nil
}
func (s *fullShell) ApplyRC(_ context.Context, p *RCPlan) (*RCResult, error) {
	s.applied = append(s.applied, p)
	return &RCResult{Changed: true}, s.applyErr
}

var (
	_ ShellLister = (*fullShell)(nil)
	_ ShellRC     = (*fullShell)(nil)
)

func TestListAccountsUsesDefaultHome(t *testing.T) {
	e := newAccountsEnv()
	ctx := context.Background()
	// Dentro de otra cuenta Get falla, pero el listado no.
	e.repo.GetErr = errFake
	got, err := e.res.ListAccounts(ctx, domain.ToolClaude)
	if err != nil || len(got) != 3 || !got[0].IsDefault || got[0].Home != "/home/u/.fake" {
		t.Fatalf("lista = %+v, %v", got, err)
	}
	e.repo.Accs = append(e.repo.Accs, domain.Account{Tool: domain.ToolClaude, Name: "default", AuthMode: domain.AuthToken})
	if got, _ = e.res.ListAccounts(ctx, domain.ToolClaude); got[0].AuthMode != domain.AuthToken || len(got) != 3 {
		t.Errorf("principal registrada = %+v", got)
	}
	e.repo.DefHomeErr = errFake
	if _, err := e.res.ListAccounts(ctx, domain.ToolClaude); !errors.Is(err, errFake) {
		t.Errorf("error de DefaultHome: %v", err)
	}
	if got, err := e.res.ListAccounts(ctx, domain.ToolAgy); err != nil || len(got) != 1 || got[0].Home != "" {
		t.Errorf("agy = %+v, %v", got, err)
	}
}

func TestAddRejectsCommands(t *testing.T) {
	ctx := context.Background()
	for _, cmd := range []string{"fake-alfa", "agy", "claude", "copysse", "copysse-x", "copysse_y", "1mal"} {
		e := newAccountsEnv()
		if _, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "nueva", Command: cmd}, e.cf); err == nil {
			t.Errorf("comando %q aceptado", cmd)
		}
		if len(e.homes.created) != 0 {
			t.Errorf("%q: se creó la carpeta", cmd)
		}
	}
}

func TestAddShadowAndRollback(t *testing.T) {
	e := newAccountsEnv()
	sh := &fullShell{shadow: map[string]string{"claude-nueva": "tapará /usr/bin/claude-nueva"}}
	e.build(e.src, sh)
	e.tool.provision = &ProvisionPlan{Items: []string{"settings.json"}}
	e.fs.Err = errFake
	ctx := context.Background()
	res, err := e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "nueva", Command: "claude-nueva", Copy: []string{"settings"}}, e.cf)
	if !errors.Is(err, errFake) || res == nil {
		t.Fatalf("Add = %+v, %v", res, err)
	}
	if len(e.homes.discarded) != 1 || e.homes.discarded[0] != "/home/u/.fake-nueva" || len(e.repo.Saved) != 0 {
		t.Errorf("rollback: descartadas %v, guardadas %v", e.homes.discarded, e.repo.Saved)
	}
	if ws := res.Preview.Warnings; len(ws) == 0 || !strings.Contains(ws[0].Text, "tapará") {
		t.Errorf("sin aviso de función que tapa: %+v", ws)
	}
	e.fs.Err = nil
	res, err = e.svc.Add(ctx, AddAccountRequest{Tool: domain.ToolClaude, Name: "otra"}, e.cf)
	if err != nil || res.LoginGuide != "guía otra" {
		t.Errorf("guía: %+v %v", res, err)
	}
}

func TestRecordAuthMode(t *testing.T) {
	e := newAccountsEnv()
	ctx := context.Background()
	def := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Home: "/home/u/.fake", IsDefault: true}
	paths, err := e.svc.RecordAuthMode(ctx, def, domain.AuthToken)
	if err != nil || len(paths) != 1 {
		t.Fatalf("RecordAuthMode = %v, %v", paths, err)
	}
	if s := e.repo.Saved[0]; s.Command != "claude" || s.AuthMode != domain.AuthToken || s.Name != "default" {
		t.Errorf("guardada = %+v", s)
	}
	if _, err := e.svc.RecordAuthMode(ctx, def, "raro"); err == nil {
		t.Error("modo no válido aceptado")
	}
	if paths, err := e.svc.RecordAuthMode(ctx, domain.Account{Tool: domain.ToolAgy}, domain.AuthCreds); err != nil || paths != nil {
		t.Errorf("agy sin cuentas: %v %v", paths, err)
	}
}

func TestOverview(t *testing.T) {
	e := newAccountsEnv()
	e.homes.existing["/home/u/.fake"] = true
	e.homes.existing["/home/u/.fake-alfa"] = true
	e.tool.status = map[string]domain.AuthStatus{"alfa": {Verified: true, LoggedIn: true, Method: "x"}}
	e.tool.sessions = []domain.Session{{ID: "a"}, {ID: "b"}}
	rows, err := e.ov.Overview(context.Background(), domain.ToolClaude)
	if err != nil || len(rows) != 3 {
		t.Fatalf("Overview = %+v, %v", rows, err)
	}
	if rows[1].Status == nil || !rows[1].Status.LoggedIn || rows[1].Sessions != 2 {
		t.Errorf("alfa = %+v", rows[1])
	}
	if rows[2].HomeExists || rows[2].Status != nil || rows[2].Sessions != -1 {
		t.Errorf("zeta sin carpeta = %+v", rows[2])
	}
}

func TestShellInitAndInstallRC(t *testing.T) {
	e := newAccountsEnv()
	sh := &fullShell{shadow: map[string]string{"fake-alfa": "tapa"}}
	e.build(e.src, sh)
	ctx := context.Background()
	res, err := e.shs.ShellInit(ctx, ShellInitRequest{})
	if err != nil || len(res.Files) != 1 || len(res.Functions) != 3 || len(res.Warnings) != 1 || res.Plan.RC != "/home/u/.bashrc" {
		t.Fatalf("ShellInit = %+v, %v", res, err)
	}
	r, err := e.shs.InstallRC(ctx, res.Plan, e.cf)
	if err != nil || !r.Changed || len(sh.applied) != 1 || e.conf.AskedIDs()[0] != domain.ConfirmApply {
		t.Fatalf("InstallRC = %+v, %v", r, err)
	}
	if r, err := e.shs.InstallRC(ctx, &RCPlan{Current: true}, e.cf); r != nil || err != nil {
		t.Errorf("ya instalado: %+v %v", r, err)
	}
	e.conf.Deny = map[string]bool{domain.ConfirmApply: true}
	if _, err := e.shs.InstallRC(ctx, res.Plan, e.cf); !errors.Is(err, ErrCanceled) || len(sh.applied) != 1 {
		t.Errorf("cancelado: %v", err)
	}
	sh.rcErr = errFake
	if res, err := e.shs.ShellInit(ctx, ShellInitRequest{}); err != nil || res.RCErr == nil {
		t.Errorf("sin rc: %+v %v", res, err)
	}
	if _, err := e.shs.ShellInit(ctx, ShellInitRequest{Install: true}); !errors.Is(err, errFake) {
		t.Errorf("sin rc con --install: %v", err)
	}
	if _, err := NewShellSetup(e.repo, sh, sh, nil); !errors.Is(err, ErrMisconfig) || !strings.Contains(err.Error(), "RC") {
		t.Errorf("sin ShellRC: %v", err)
	}
}

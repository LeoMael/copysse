package app

import (
	"context"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// forgetTokens es apptest.Tokens que además sabe olvidar con respaldo.
type forgetTokens struct {
	*apptest.Tokens
	forgot []string
}

func (f *forgetTokens) ForgetToken(_ context.Context, _ domain.ToolID, a string) (string, error) {
	f.forgot = append(f.forgot, a)
	f.Has[a] = false
	return "/backup/" + a + ".token", nil
}

// honestTool es fullTool con el estado sin llave (BareStatuser) y las
// sesiones abiertas (SessionsRunning).
type honestTool struct {
	*fullTool
	bare    domain.AuthStatus
	running map[string]int
}

func (t honestTool) BareStatus(context.Context, domain.Account) (domain.AuthStatus, error) {
	return t.bare, nil
}
func (t honestTool) RunningSessions(acc domain.Account) int { return t.running[acc.Name] }

func credsPayload(account string) domain.SecretPayload {
	p := validPayload(account)
	p.Mode, p.Data = domain.AuthCreds, `{"claudeAiOauth":{}}`
	return p
}

func warnings(r *AuthInstallResult, code string) []string {
	var out []string
	for _, w := range r.Result.Warnings {
		if w.Code == code {
			out = append(out, w.Text)
		}
	}
	return out
}

// Credenciales en una cuenta con llave guardada: se pregunta y, por
// defecto, se olvida la llave (con respaldo), que si no las taparía.
func TestAuthImportCredsForgetsStoredToken(t *testing.T) {
	for _, tc := range []struct {
		pick   string
		forgot bool
	}{{domain.OptionForget, true}, {domain.OptionKeep, false}} {
		e := newAuthEnv()
		tok := &forgetTokens{Tokens: &apptest.Tokens{Has: map[string]bool{"trabajo": true}}}
		e.deps.Tokens = tok
		e.vault.Unsealed = credsPayload("trabajo")
		e.rebuild()
		c := &fakeChooser{reviewingConfirmer: reviewingConfirmer{fakeConfirmer: e.conf}, pick: tc.pick}
		res, err := e.svc.Import(context.Background(), "x", Target{Account: "trabajo"}, c)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.got) != 1 || c.got[0].ID != domain.ChoiceStoredToken {
			t.Fatalf("elecciones: %+v", c.got)
		}
		if rec, _ := c.got[0].Recommended(); rec.ID != domain.OptionForget {
			t.Errorf("recomendada: %+v", rec)
		}
		shadow := warnings(res, domain.WarnTokenOverride)
		if tc.forgot != (len(tok.forgot) == 1) || tc.forgot != (res.TokenBackup != "") || tc.forgot == (len(shadow) == 1) {
			t.Errorf("%s: olvidadas=%v respaldo=%q avisos=%v", tc.pick, tok.forgot, res.TokenBackup, shadow)
		}
	}
	// Sin Chooser se pregunta si se acepta la recomendada (olvidarla).
	e := newAuthEnv()
	tok := &forgetTokens{Tokens: &apptest.Tokens{Has: map[string]bool{"trabajo": true}}}
	e.deps.Tokens = tok
	e.vault.Unsealed = credsPayload("trabajo")
	e.rebuild()
	if _, err := e.svc.Import(context.Background(), "x", Target{Account: "trabajo"}, e.cf); err != nil || len(tok.forgot) != 1 {
		t.Errorf("sin Chooser: %v %v", err, tok.forgot)
	}
	// Un token en modo token no pregunta nada de esto.
	e = newAuthEnv()
	e.deps.Tokens = &forgetTokens{Tokens: &apptest.Tokens{Has: map[string]bool{"trabajo": true}}}
	e.vault.Unsealed = validPayload("trabajo")
	e.rebuild()
	c := &fakeChooser{reviewingConfirmer: reviewingConfirmer{fakeConfirmer: e.conf}, pick: domain.OptionForget}
	if _, err := e.svc.Import(context.Background(), "x", Target{Account: "trabajo"}, c); err != nil || len(c.got) != 0 {
		t.Errorf("modo token: %v %+v", err, c.got)
	}
}

// La llave en la principal: en Windows (o sin las funciones de shell
// cargadas) el `claude` normal no la usa, y el resultado lo dice con lo que
// verá sin ella.
func TestAuthTokenMainEffectiveLaunch(t *testing.T) {
	for _, tc := range []struct {
		goos      string
		installed bool
		warn      bool
	}{{"windows", true, true}, {"linux", false, true}, {"linux", true, false}} {
		e := newAuthEnv()
		ht := honestTool{fullTool: e.tool, bare: domain.AuthStatus{Verified: true, LoggedIn: true, Method: "claude.ai", Email: "viejo@x"}}
		e.deps.Tools = apptest.Source[Tool]{ht}
		e.deps.GOOS, e.deps.Shell = tc.goos, &fakeShell{installed: tc.installed}
		e.rebuild()
		res, err := e.svc.InstallToken(context.Background(), Target{Tool: domain.ToolClaude}, "tok-nuevo")
		if err != nil {
			t.Fatal(err)
		}
		got := warnings(res, domain.WarnLaunchPath)
		if tc.warn != (len(got) == 1) || tc.warn != (res.Bare != nil) {
			t.Fatalf("%+v: avisos=%v bare=%+v", tc, got, res.Bare)
		}
		if tc.goos == "windows" && !strings.Contains(got[0], "el `claude` normal no usará esta llave; usa `claude` desde "+
			"PowerShell con copysse activado, o importa en modo credenciales") {
			t.Errorf("aviso: %s", got[0])
		}
		if tc.warn && res.Bare.Email != "viejo@x" {
			t.Errorf("bare: %+v", res.Bare)
		}
	}
}

// Sesiones abiertas en la cuenta de destino y la principal mientras otra
// cuenta está activa: se avisa antes de confirmar y la opción no se llama
// "Reemplazar `claude`".
func TestAuthImportWarnsRunningAndActive(t *testing.T) {
	e := newChoiceEnv(func(f *fullTool) Tool { return honestTool{fullTool: f, running: map[string]int{"default": 2}} })
	if err := e.acc.repo.SetActive(context.Background(), domain.ToolClaude, "alfa"); err != nil {
		t.Fatal(err)
	}
	c := e.chooser(domain.ReplaceOption("default"))
	res, err := e.svc.Import(context.Background(), "x", Target{}, c)
	if err != nil {
		t.Fatal(err)
	}
	pv := e.conf.reviewed[0].(*AuthPreview)
	var codes []string
	for _, w := range pv.Warnings {
		codes = append(codes, w.Code)
	}
	if strings.Join(codes, ",") != domain.WarnSessionRunning+","+domain.WarnLaunchPath {
		t.Errorf("avisos antes de confirmar: %+v", pv.Warnings)
	}
	main, _ := c.got[0].Option(domain.ReplaceOption("default"))
	if strings.Contains(main.Label, "`claude`") || !strings.HasPrefix(main.Label, "Reemplazar la cuenta principal") ||
		!strings.Contains(main.Detail, "abre ahora `fake-alfa`") || !strings.HasPrefix(c.got[0].Text, "La cuenta principal") {
		t.Errorf("opción de la principal: %+v (%s)", main, c.got[0].Text)
	}
	if len(warnings(res, domain.WarnLaunchPath)) != 1 || len(warnings(res, domain.WarnSessionRunning)) != 1 {
		t.Errorf("avisos del resultado: %+v", res.Result.Warnings)
	}
}

// fakeLaunchers devuelve siempre rep.
type fakeLaunchers struct {
	rep    LauncherReport
	synced [][]domain.Account
	// fixes: SyncLaunchers crea los que faltan (si no, siguen faltando).
	fixes bool
}

func (f *fakeLaunchers) SyncLaunchers(_ context.Context, accs []domain.Account) (*LauncherReport, error) {
	f.synced = append(f.synced, accs)
	if f.fixes {
		for _, m := range f.rep.Missing {
			f.rep.Written = append(f.rep.Written, "/home/u/.local/bin/"+m)
		}
		f.rep.Missing = nil
	}
	r := f.rep
	return &r, nil
}
func (f *fakeLaunchers) LauncherStatus(context.Context, []domain.Account) (*LauncherReport, error) {
	r := f.rep
	return &r, nil
}

// fakePath es un PATH sin la carpeta (o con ella, con on).
type fakePath struct {
	on      bool
	canAdd  bool
	applied []string
}

func (p *fakePath) Contains(string) (bool, error) { return p.on, nil }
func (p *fakePath) CanAdd() bool                  { return p.canAdd }
func (p *fakePath) PlanAdd(_ context.Context, dir string) (*PathPlan, error) {
	return &PathPlan{Dir: dir, New: dir, Changed: !p.on}, nil
}
func (p *fakePath) ApplyAdd(_ context.Context, pl *PathPlan) (*PathResult, error) {
	p.applied = append(p.applied, pl.Dir)
	return &PathResult{Changed: true, Backup: "/bk/path.txt"}, nil
}
func (p *fakePath) Hint(dir string) string { return "export PATH=" + dir }

// Instalar en una cuenta extra dice si su comando ya funciona desde
// cualquier terminal (lanzador y PATH).
func TestAuthInstallReportsAccess(t *testing.T) {
	e := newAuthEnv()
	li := &fakeLaunchers{rep: LauncherReport{BinDir: "/h/.local/bin", Commands: []string{"fake-trabajo"}}}
	e.deps.Launchers, e.deps.Path = li, &fakePath{canAdd: true}
	e.rebuild()
	res, err := e.svc.InstallToken(context.Background(), Target{Tool: domain.ToolClaude, Account: "trabajo"}, "tok")
	if err != nil {
		t.Fatal(err)
	}
	if a := res.Access; a == nil || !a.Launcher || a.OnPath || !a.CanAddPath || a.Ready() {
		t.Errorf("acceso: %+v", res.Access)
	}
	li.rep.Missing = []string{"fake-trabajo"}
	res, _ = e.svc.InstallToken(context.Background(), Target{Tool: domain.ToolClaude, Account: "trabajo"}, "tok")
	if a := res.Access; a == nil || a.Launcher {
		t.Errorf("sin lanzador: %+v", res.Access)
	}
	// La principal no tiene lanzador.
	if res, _ = e.svc.InstallToken(context.Background(), Target{Tool: domain.ToolClaude}, "tok"); res.Access != nil {
		t.Errorf("principal: %+v", res.Access)
	}
}

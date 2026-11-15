package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Pruebas de ARQUITECTURA.md §6.8: forma de la llave, comprobación real,
// inicio de sesión sin llave, varias cuentas, marca de bienvenida, Doctor
// token.shape y preparación del equipo.

var fakeKeyRe = regexp.MustCompile(`LLAVE-[A-Z0-9]{8,}`)

// shapeTool es fullTool con TokenValidator (llaves "LLAVE-XXXXXXXX"),
// LiveProber, AccountLoginer, TokenAutoGenerator y AccountSeeder.
type shapeTool struct {
	*fullTool
	live      LiveProbe
	loginMail string
	loginErr  error
	logins    []domain.Account
	auto      string
}

func (s *shapeTool) ExtractToken(text string) (string, error) {
	m := fakeKeyRe.FindAllString(text, -1)
	if len(m) != 1 {
		return "", errors.New("no encontré exactamente una llave")
	}
	return m[0], nil
}
func (s *shapeTool) ValidToken(tok string) error {
	if !fakeKeyRe.MatchString(tok) || fakeKeyRe.FindString(tok) != tok {
		return errors.New("no es una llave válida")
	}
	return nil
}
func (s *shapeTool) ProbeLive(context.Context, domain.Account) (LiveProbe, error) { return s.live, nil }
func (s *shapeTool) LoginAuto(_ context.Context, acc domain.Account, ui TokenFlowUI) (string, error) {
	s.logins = append(s.logins, acc)
	_ = ui.OpenURL(context.Background(), "https://claude.ai/oauth")
	return s.loginMail, s.loginErr
}
func (s *shapeTool) GenerateTokenAuto(context.Context, domain.Account, TokenFlowUI) (string, error) {
	return s.auto, nil
}
func (s *shapeTool) SeedAccount(acc domain.Account) ([]fsplan.Op, []string) {
	return []fsplan.Op{fsplan.Put{Dst: acc.Home + "/.seed.json", Data: []byte("{}"), Policy: fsplan.KeepExisting}},
		[]string{".seed.json"}
}

type nopUI struct{ urls []string }

func (u *nopUI) OpenURL(_ context.Context, url string) error {
	u.urls = append(u.urls, url)
	return nil
}
func (u *nopUI) Input(ctx context.Context, _ string, _ bool) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}
func (u *nopUI) Progress(context.Context, string) {}

func TestInstallTokenExtractsAndRejects(t *testing.T) {
	e := newAuthEnv()
	st := &shapeTool{fullTool: e.tool}
	e.deps.Tools = apptest.Source[Tool]{st}
	e.rebuild()
	ctx := context.Background()
	tg := Target{Tool: domain.ToolClaude}
	// El texto pegado lleva más cosas: se saca la llave.
	res, err := e.svc.InstallToken(ctx, tg, "Your OAuth token:\n\nLLAVE-ABCDEFGH12\n\nStore it")
	if err != nil || res == nil || len(e.tool.installed) != 1 || e.tool.installed[0].Data != "LLAVE-ABCDEFGH12" {
		t.Fatalf("InstallToken = %+v, %v (%+v)", res, err, e.tool.installed)
	}
	if res.ToolName == "" {
		t.Error("sin ToolName")
	}
	// Basura (el caso real: 347 caracteres, 2 líneas): error y nada instalado.
	junk := strings.Repeat("texto ", 50) + "\notra línea"
	if _, err := e.svc.InstallToken(ctx, tg, junk); err == nil || len(e.tool.installed) != 1 {
		t.Fatalf("basura: %v (%d instaladas)", err, len(e.tool.installed))
	}
	// Exportar o enviar una llave guardada mal formada: error.
	e.tool.payload = domain.SecretPayload{Data: "basura"}
	if _, err := e.svc.Export(ctx, tg, domain.AuthToken, "/tmp/x", e.cf); err == nil ||
		!strings.Contains(err.Error(), "no la exporto") {
		t.Fatalf("exportar basura: %v", err)
	}
	if _, err := e.svc.Send(ctx, tg, domain.AuthToken, Remote{Host: "otro", Bin: "copysse"}, e.cf); err == nil {
		t.Fatal("enviar basura sin error")
	}
	// Importar (archivo) una llave mal formada: error antes de preguntar.
	e.vault.Unsealed = domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken,
		Account: "default", Data: "basura"}
	if _, err := e.svc.Import(ctx, "/f", tg, e.cf); err == nil || !strings.Contains(err.Error(), "no la instalo") {
		t.Fatalf("importar basura: %v", err)
	}
	// La llave automática que no tiene forma de llave: método manual.
	st.auto = "no-es-llave"
	if _, err := e.svc.AutoToken(ctx, tg, &nopUI{}); !errors.Is(err, ErrFallback) {
		t.Fatalf("AutoToken: %v", err)
	}
}

func TestProbeLive(t *testing.T) {
	e := newAuthEnv()
	st := &shapeTool{fullTool: e.tool, live: LiveProbe{Outcome: LiveRejected, ExitCode: 1}}
	e.deps.Tools = apptest.Source[Tool]{st}
	e.rebuild()
	res, err := e.svc.ProbeLive(context.Background(), Target{Tool: domain.ToolClaude})
	if err != nil || res.Probe.Outcome != LiveRejected || !res.Account.IsMain() {
		t.Fatalf("ProbeLive = %+v, %v", res, err)
	}
	e.deps.Tools = apptest.Source[Tool]{e.tool}
	e.rebuild()
	if _, err := e.svc.ProbeLive(context.Background(), Target{Tool: domain.ToolClaude}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("sin LiveProber: %v", err)
	}
}

func shapeAccounts(t *testing.T) (*accountsEnv, *shapeTool) {
	t.Helper()
	e := newAccountsEnv()
	st := &shapeTool{fullTool: e.tool}
	e.build(apptest.Source[Tool]{st}, e.shell)
	return e, st
}

func TestAccountsLogin(t *testing.T) {
	e, st := shapeAccounts(t)
	st.loginMail = "ana@example.com"
	ctx := context.Background()
	ui := &nopUI{}
	res, err := e.svc.Login(ctx, Target{Tool: domain.ToolClaude, Account: "alfa"}, ui)
	if err != nil || res.Email != "ana@example.com" || len(ui.urls) != 1 || len(st.logins) != 1 {
		t.Fatalf("Login = %+v, %v", res, err)
	}
	if last := e.repo.Saved[len(e.repo.Saved)-1]; last.Name != "alfa" || last.AuthMode != domain.AuthCreds ||
		e.repo.Emails["claude/alfa"] != "ana@example.com" {
		t.Errorf("registro: %+v %v", last, e.repo.Emails)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("avisos: %+v", res.Warnings)
	}
	// Con una llave guardada, avisa de que tiene prioridad.
	e.tokens.Has["alfa"] = true
	if res, err = e.svc.Login(ctx, Target{Tool: domain.ToolClaude, Account: "alfa"}, ui); err != nil || len(res.Warnings) != 1 {
		t.Fatalf("con llave: %+v %v", res, err)
	}
	st.loginErr = fmt.Errorf("no terminó: %w", ErrFallback)
	if _, err := e.svc.Login(ctx, Target{Tool: domain.ToolClaude, Account: "alfa"}, ui); !errors.Is(err, ErrFallback) {
		t.Fatalf("fallo: %v", err)
	}
	if _, err := e.svc.Login(ctx, Target{Tool: domain.ToolClaude}, nil); !errors.Is(err, ErrMisconfig) {
		t.Fatalf("sin UI: %v", err)
	}
}

func TestAddManyAndSeed(t *testing.T) {
	e, _ := shapeAccounts(t)
	e.tool.provision = &ProvisionPlan{Items: []string{"settings.json"}}
	ctx := context.Background()
	res, err := e.svc.AddMany(ctx, domain.ToolClaude, 2, e.cf)
	if err != nil || len(res.Items) != 2 || res.Failed() != 0 {
		t.Fatalf("AddMany = %+v, %v", res, err)
	}
	if len(e.conf.Asked) != 1 || len(e.conf.reviewed) != 1 {
		t.Errorf("preguntas %d, revisiones %d: quiero una de cada", len(e.conf.Asked), len(e.conf.reviewed))
	}
	for i, want := range []string{"2", "3"} {
		pv := res.Items[i].Result.Preview
		if pv.Account.Name != want || pv.Account.Command != "claude"+want {
			t.Errorf("cuenta %d = %+v", i, pv.Account)
		}
		if pv.Provision == nil || len(pv.Provision.Seeded) != 1 {
			t.Errorf("sin marca inicial: %+v", pv.Provision)
		}
	}
	for _, n := range []string{"2", "3"} {
		if _, ok, _ := e.repo.Get(ctx, domain.ToolClaude, n); !ok {
			t.Errorf("cuenta %s sin registrar", n)
		}
	}
	// La marca va en el plan con KeepExisting (nunca pisa).
	var seeded int
	for _, p := range e.fs.Plans {
		for _, op := range p.Ops {
			if put, ok := op.(fsplan.Put); ok && strings.HasSuffix(put.Dst, "/.seed.json") && put.Policy == fsplan.KeepExisting {
				seeded++
			}
		}
	}
	if seeded != 2 {
		t.Errorf("marcas en los planes = %d", seeded)
	}
	// Siguen la numeración (4, 5…) y se valida el número.
	if pv, err := e.svc.PlanAddMany(ctx, domain.ToolClaude, 1); err != nil || pv.Accounts[0].Account.Name != "4" {
		t.Fatalf("siguiente: %+v %v", pv, err)
	}
	for _, n := range []int{0, MaxAddMany + 1} {
		if _, err := e.svc.PlanAddMany(ctx, domain.ToolClaude, n); err == nil {
			t.Errorf("AddMany(%d) sin error", n)
		}
	}
	e.conf.DenyAll = true
	if _, err := e.svc.AddMany(ctx, domain.ToolClaude, 1, e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelado: %v", err)
	}
}

// shapeTokens es un TokenStore con contenido y TokenForgetter.
type shapeTokens struct {
	apptest.Tokens
	val       map[string]string
	forgotten []string
}

func (s *shapeTokens) Token(_ context.Context, _ domain.ToolID, a string) (string, error) {
	return s.val[a], nil
}
func (s *shapeTokens) ForgetToken(_ context.Context, _ domain.ToolID, a string) (string, error) {
	s.forgotten = append(s.forgotten, a)
	delete(s.Has, a)
	return "/respaldo/" + a, nil
}

func (s *shapeTokens) Path(tool domain.ToolID, acc string) (string, error) {
	return "/home/u/.config/copysse/tokens/" + string(tool) + "-" + acc, nil
}

func TestDoctorTokenShape(t *testing.T) {
	e := newDoctorEnv()
	st := &shapeTool{fullTool: e.tool.fullTool}
	src := apptest.Source[Tool]{st}
	e.build(src, e.sh)
	for _, h := range []string{"/home/u/.fake", "/home/u/.fake-alfa", "/home/u/.fake-zeta"} {
		e.files.st[h] = FileStat{IsDir: true, Perm: 0o700}
	}
	toks := &shapeTokens{Tokens: apptest.Tokens{Has: map[string]bool{"alfa": true, "zeta": true}},
		val: map[string]string{"alfa": "347 caracteres de otra cosa\nsegunda", "zeta": "LLAVE-BUENA1234"}}
	d, err := NewDoctor(DoctorDeps{Tools: src, Accounts: e.res, Repo: e.repo, Registry: e.reg, TokenPaths: toks,
		Lister: e.sh, Status: e.sh, RC: e.sh, Files: e.files, Tokens: toks, Modes: e.svc})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	rep, _ := d.Run(ctx, "")
	var bad *DoctorCheck
	ok := 0
	for i, c := range rep.Checks {
		if c.Kind != KindTokenShape {
			continue
		}
		switch {
		case c.Account == "alfa" && c.Level == CheckFail:
			bad = &rep.Checks[i]
		case c.Account == "zeta" && c.Level == CheckOK:
			ok++
		}
	}
	if bad == nil || ok != 1 || bad.Fix == nil || bad.Fix.Label != ForgetTokenFixLabel || bad.Detail == "" {
		t.Fatalf("token.shape: %+v (ok %d)", bad, ok)
	}
	if strings.Contains(bad.Msg, "otra cosa") {
		t.Errorf("el mensaje repite lo guardado: %s", bad.Msg)
	}
	fr, err := d.Fix(ctx, DoctorRequest{}, bad.Fix.ID, &apptest.Confirmer{})
	if err != nil || fr.BackupDir != "/respaldo/alfa" || len(toks.forgotten) != 1 {
		t.Fatalf("Fix = %+v, %v", fr, err)
	}
}

// lockPolicy es ExecPolicy + PolicyLocker.
type lockPolicy struct {
	policy, lockScope string
	allowed           int
}

func (p *lockPolicy) ExecutionPolicy(context.Context) (string, error) { return p.policy, nil }
func (p *lockPolicy) AllowLocalScripts(context.Context) error {
	p.allowed++
	p.policy = "RemoteSigned"
	return nil
}
func (p *lockPolicy) PolicyLock(context.Context) (string, string, error) {
	if p.lockScope == "" {
		return "", "", nil
	}
	return p.lockScope, p.policy, nil
}

type fakeMarker struct{ done bool }

func (m *fakeMarker) Done() (bool, error) { return m.done, nil }
func (m *fakeMarker) MarkDone() error     { m.done = true; return nil }

func setupEnv(t *testing.T, pol *lockPolicy) (*doctorEnv, *Setup, *fakeMarker) {
	t.Helper()
	e := newDoctorEnv()
	e.sh.plan = &RCPlan{RC: "/home/u/.bashrc", Shell: "bash", Line: ". x"}
	src := apptest.Source[Tool]{e.tool}
	d, err := NewDoctor(DoctorDeps{Tools: src, Accounts: e.res, Repo: e.repo, Registry: e.reg, TokenPaths: &pathTokens{},
		Lister: e.sh, Status: e.sh, RC: e.sh, Files: e.files, Policy: pol,
		LookPath: func(string) (string, error) { return "/usr/local/bin/copysse", nil }})
	if err != nil {
		t.Fatal(err)
	}
	m := &fakeMarker{}
	s, err := NewSetup(d, m)
	if err != nil {
		t.Fatal(err)
	}
	return e, s, m
}

func TestSetupPlanAndApply(t *testing.T) {
	pol := &lockPolicy{policy: "Restricted"}
	e, s, m := setupEnv(t, pol)
	ctx := context.Background()
	if first, _ := s.FirstRun(ctx); !first {
		t.Fatal("FirstRun sin marca debe ser true")
	}
	items, err := s.Plan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]SetupItem{}
	for _, it := range items {
		byID[it.ID] = it
		if it.NeedsAdmin {
			t.Errorf("%s pide administrador", it.ID)
		}
	}
	if !byID[FixExecPolicyID].Needed || !byID[FixInstallRCID].Needed || byID[FixInstallCLIID].Needed {
		t.Fatalf("plan: %+v", items)
	}
	conf := &fakeConfirmer{}
	res, err := s.Apply(ctx, nil, reviewingConfirmer{fakeConfirmer: conf})
	if err != nil || !res.Marked || len(res.Applied) != 2 || !m.done {
		t.Fatalf("Apply = %+v, %v", res, err)
	}
	if len(conf.Asked) != 1 || len(conf.reviewed) != 1 {
		t.Errorf("una sola confirmación: %d preguntas, %d revisiones", len(conf.Asked), len(conf.reviewed))
	}
	if pol.allowed != 1 || len(e.sh.applied) != 1 {
		t.Errorf("arreglos: directiva %d, rc %d", pol.allowed, len(e.sh.applied))
	}
	if _, err := s.Apply(ctx, []string{"no-existe"}, reviewingConfirmer{fakeConfirmer: conf}); err == nil {
		t.Error("ID desconocido sin error")
	}
}

// TestSetupBlockedByGroupPolicy: una directiva de grupo no se intenta
// cambiar (haría falta un administrador): sale como Blocked.
func TestSetupBlockedByGroupPolicy(t *testing.T) {
	pol := &lockPolicy{policy: "AllSigned", lockScope: "MachinePolicy"}
	_, s, _ := setupEnv(t, pol)
	ctx := context.Background()
	items, _ := s.Plan(ctx)
	var it *SetupItem
	for i := range items {
		if items[i].ID == FixExecPolicyID {
			it = &items[i]
		}
	}
	if it == nil || it.Blocked == "" || !strings.Contains(it.Blocked, "MachinePolicy") || !strings.Contains(it.Blocked, "administrador") {
		t.Fatalf("directiva bloqueada: %+v", it)
	}
	if _, err := s.Apply(ctx, []string{FixExecPolicyID}, reviewingConfirmer{fakeConfirmer: &fakeConfirmer{}}); err != nil {
		t.Fatal(err)
	}
	if pol.allowed != 0 {
		t.Error("intentó cambiar una directiva de grupo")
	}
}

// TestSetupFirstRunNothingNeeded: sin nada pendiente no se abre la
// preparación y la marca se guarda sin decir nada; con algo pendiente sí.
func TestSetupFirstRunNothingNeeded(t *testing.T) {
	pol := &lockPolicy{policy: "RemoteSigned"}
	e, s, m := setupEnv(t, pol)
	ctx := context.Background()
	if first, err := s.FirstRun(ctx); err != nil || !first || m.done {
		t.Fatalf("con el perfil sin instalar: FirstRun = %v, %v (marca %v)", first, err, m.done)
	}
	e.sh.plan = &RCPlan{RC: "/home/u/.bashrc", Current: true}
	items, err := s.Plan(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.Needed {
			t.Fatalf("no debería faltar nada: %+v", items)
		}
	}
	if first, err := s.FirstRun(ctx); err != nil || first || !m.done {
		t.Fatalf("listo: FirstRun = %v, %v (marca %v)", first, err, m.done)
	}
	if pol.allowed != 0 || len(e.sh.applied) != 0 {
		t.Error("FirstRun cambió algo")
	}
	// Con la marca puesta ya no se revisa nada.
	e.sh.plan = &RCPlan{RC: "/home/u/.bashrc", Shell: "bash", Line: ". x"}
	if first, _ := s.FirstRun(ctx); first {
		t.Error("con marca, FirstRun = true")
	}
}

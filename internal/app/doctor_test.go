package app

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// doctorTool añade a fullTool los puertos que usa Doctor.
type doctorTool struct {
	*fullTool
	overrides []domain.Warning
}

func (d *doctorTool) TokenEnvVar() string            { return "FAKE_TOKEN" }
func (d *doctorTool) EnvOverrides() []domain.Warning { return d.overrides }
func (d *doctorTool) SecretFiles(a domain.Account) []string {
	return []string{path.Join(a.Home, "cred.json")}
}

type fakePerms struct {
	st   map[string]FileStat
	unix bool
}

func (f fakePerms) Stat(p string) (FileStat, error) {
	s, ok := f.st[p]
	if !ok {
		return FileStat{}, fs.ErrNotExist
	}
	return s, nil
}
func (f fakePerms) UnixPerms() bool { return f.unix }

type doctorShell struct {
	fullShell
	upToDate bool
}

func (s *doctorShell) UpToDate(context.Context, []domain.Account) (bool, error) {
	return s.upToDate, nil
}

type pathTokens struct{ apptest.Tokens }

func (pathTokens) Path(tool domain.ToolID, acc string) (string, error) {
	return "/home/u/.config/copysse/tokens/" + string(tool) + "-" + acc, nil
}

type doctorEnv struct {
	*accountsEnv
	tool  *doctorTool
	codex *bareTool
	files fakePerms
	sh    *doctorShell
	env   map[string]string
	reg   *regWarnings
	d     *Doctor
}

func newDoctorEnv() *doctorEnv {
	a := newAccountsEnv()
	e := &doctorEnv{accountsEnv: a, tool: &doctorTool{fullTool: a.tool}, files: fakePerms{st: map[string]FileStat{}, unix: true},
		sh: &doctorShell{}, env: map[string]string{}, reg: &regWarnings{}}
	e.sh.plan = &RCPlan{RC: "/home/u/.bashrc", Current: true}
	e.codex = codexLike()
	src := apptest.Source[Tool]{e.tool, e.codex}
	a.build(src, e.sh)
	d, err := NewDoctor(DoctorDeps{Tools: src, Accounts: a.res, Repo: a.repo, Registry: e.reg, TokenPaths: &pathTokens{},
		Lister: e.sh, Status: e.sh, RC: e.sh, Files: e.files,
		LookPath: func(string) (string, error) { return "/usr/local/bin/copysse", nil },
		Getenv:   func(k string) string { return e.env[k] }})
	if err != nil {
		panic(err)
	}
	e.d = d
	return e
}

// regWarnings es un RegistryWarner con avisos fijos.
type regWarnings struct {
	ws  []string
	err error
}

func (r *regWarnings) Warnings(context.Context) ([]string, error) { return r.ws, r.err }

func (e *doctorEnv) run(t *testing.T) *DoctorReport {
	t.Helper()
	r, err := e.d.Run(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func hasCheck(r *DoctorReport, l CheckLevel, sub string) bool {
	for _, c := range r.Checks {
		if c.Level == l && strings.Contains(c.Msg, sub) {
			return true
		}
	}
	return false
}

func TestDoctorChecks(t *testing.T) {
	e := newDoctorEnv()
	e.files.st["/home/u/.fake"] = FileStat{IsDir: true, Perm: 0o700}
	e.files.st["/home/u/.fake-alfa"] = FileStat{IsDir: true, Perm: 0o755}
	e.files.st["/home/u/.fake-alfa/cred.json"] = FileStat{Perm: 0o644}
	e.files.st["/home/u/.fake/cred.json"] = FileStat{Perm: 0o600}
	e.files.st["/home/u/.config/copysse/tokens/claude-alfa"] = FileStat{Perm: 0o644}
	e.files.st["/home/u/.config/copysse/tokens"] = FileStat{IsDir: true, Perm: 0o755}
	e.tool.overrides = []domain.Warning{{Text: "OVERRIDE está definida"}}
	e.env["FAKE_TOKEN"] = "x"
	e.tool.sessions = []domain.Session{{ID: "s", Running: true}}
	e.repo.Accs[1].Active = true // alfa
	r := e.run(t)
	for _, w := range []struct {
		l   CheckLevel
		sub string
	}{
		{CheckOK, "claude 2.0"},
		{CheckOK, "copysse en el PATH"},
		{CheckWarn, "OVERRIDE está definida"},
		{CheckWarn, "FAKE_TOKEN está definida en tu entorno"},
		{CheckOK, "cuenta default: /home/u/.fake (700)"},
		{CheckOK, "cuenta default: cred.json con permisos 600"},
		{CheckWarn, "cuenta alfa: /home/u/.fake-alfa tiene permisos 755"},
		{CheckFail, "/home/u/.fake-alfa/cred.json tiene permisos 644"},
		{CheckFail, "el token /home/u/.config/copysse/tokens/claude-alfa tiene permisos 644"},
		{CheckFail, "la carpeta de tokens"},
		{CheckFail, "cuenta zeta: /home/u/.fake-zeta no existe"},
		{CheckOK, "`claude` a secas abre la cuenta alfa"},
		{CheckOK, "cuenta alfa: 1 sesión abierta ahora"},
		{CheckFail, "cuenta otra (codex): /c no existe (créala de nuevo o quítala con `copysse account remove otra -t codex`)"},
		{CheckWarn, "desactualizadas"},
		{CheckOK, "carga las funciones"},
	} {
		if !hasCheck(r, w.l, w.sub) {
			t.Errorf("falta %d %q en %+v", w.l, w.sub, r.Checks)
		}
	}
	if r.Failures() == 0 {
		t.Error("Failures = 0")
	}
}

// Una cuenta con la sesión copiada (modo creds) que ya no tiene sesión:
// aviso con la pista de volver a copiarla y sin botón de arreglo. Las que
// no usan creds o siguen con sesión no avisan, y la preparación del equipo
// no pregunta a la herramienta.
func TestDoctorSessionClosed(t *testing.T) {
	e := newDoctorEnv()
	e.files.st["/home/u/.fake"] = FileStat{IsDir: true, Perm: 0o700}
	e.files.st["/home/u/.fake-alfa"] = FileStat{IsDir: true, Perm: 0o700}
	e.repo.Accs[1].AuthMode = domain.AuthCreds // alfa
	e.tool.status = map[string]domain.AuthStatus{"alfa": {Verified: true}, "default": {Verified: true}}
	r := e.run(t)
	var got []DoctorCheck
	for _, c := range r.Checks {
		if c.Kind == KindSessionClosed {
			got = append(got, c)
		}
	}
	if len(got) != 1 || got[0].Level != CheckWarn || got[0].Account != "alfa" || got[0].Fix != nil ||
		!strings.Contains(got[0].Msg, "cuenta alfa: la sesión se cerró en este equipo") ||
		!strings.Contains(got[0].Msg, "Llevar → Cuenta → Copiar mi sesión") || !strings.Contains(got[0].Msg, "Traer → De un archivo") {
		t.Fatalf("avisos de sesión cerrada: %+v", got)
	}
	e.tool.status["alfa"] = domain.AuthStatus{Verified: true, LoggedIn: true}
	if r = e.run(t); hasCheck(r, CheckWarn, "la sesión se cerró") {
		t.Errorf("con sesión no avisa: %+v", r.Checks)
	}
	e.tool.status["alfa"] = domain.AuthStatus{Verified: true}
	r, err := e.d.RunFor(context.Background(), DoctorRequest{Desktop: true, Setup: true})
	if err != nil || hasCheck(r, CheckWarn, "la sesión se cerró") {
		t.Errorf("la preparación no pregunta por la sesión: %v %+v", err, r)
	}
}

func TestDoctorMissingToolAndShell(t *testing.T) {
	e := newDoctorEnv()
	e.tool.found, e.codex.found = false, false
	e.repo.Accs = nil
	e.d.d.LookPath = func(string) (string, error) { return "", fs.ErrNotExist }
	e.sh.plan = &RCPlan{RC: "/home/u/.bashrc", Present: true}
	e.files.unix = false
	r := e.run(t)
	if !hasCheck(r, CheckFail, "no encontré `claude`") || !hasCheck(r, CheckWarn, "copysse no está en el PATH") ||
		!hasCheck(r, CheckWarn, "cuenta default: /home/u/.fake no existe (¿claude nunca se ejecutó aquí?)") {
		t.Fatalf("%+v", r.Checks)
	}
	if hasCheck(r, CheckWarn, "codex") {
		t.Errorf("codex sin cuentas ni instalada no debe salir: %+v", r.Checks)
	}
	// Con funciones y una línea antigua en el rc.
	e.repo.Accs = []domain.Account{{Tool: domain.ToolClaude, Name: "w", Home: "/w", Command: "claude-w"}}
	e.sh.shadow = map[string]string{"claude-w": "tapará /usr/bin/claude-w"}
	e.sh.upToDate = true
	r = e.run(t)
	if !hasCheck(r, CheckWarn, "tapará") || !hasCheck(r, CheckOK, "funciones de shell generadas: claude-w") ||
		!hasCheck(r, CheckWarn, "línea de copysse antigua") {
		t.Fatalf("%+v", r.Checks)
	}
	if _, err := NewDoctor(DoctorDeps{}); !errors.Is(err, ErrMisconfig) {
		t.Errorf("Doctor sin dependencias: %v", err)
	}
	e.reg.ws, e.reg.err = []string{"entrada repetida"}, errFake
	r = e.run(t)
	if !hasCheck(r, CheckWarn, "registro de cuentas: entrada repetida") || !hasCheck(r, CheckFail, "registro de cuentas: fallo simulado") {
		t.Fatalf("%+v", r.Checks)
	}
}

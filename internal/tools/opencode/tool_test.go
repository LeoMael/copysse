package opencode

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/contracttest"
	"copysse/internal/domain"
)

var defaultAcc = domain.Account{Tool: domain.ToolOpenCode, Name: domain.DefaultAccount, IsDefault: true}

func newTool(testing.TB) *Tool { return New(nil) }

func TestContract(t *testing.T) {
	setupFake(t)
	contracttest.TestAll(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
		return newTool(t), defaultAcc, contracttest.Fixture{
			SessionIDs: []string{"ses_AAA111", "ses_BBB222"},
			Cwd:        t.TempDir(),
			NewTarget:  func(testing.TB) domain.Account { return defaultAcc },
			// El opencode falso exporta una credencial con este secreto.
			Auth: &contracttest.AuthFixture{Secrets: []string{"sk-SECRETO"}},
		}
	})
}

func TestCapabilities(t *testing.T) {
	c := app.Capabilities(New(nil))
	if !c.Sessions || !c.Export || !c.Import || !c.NativeImport || !c.Auth || !c.Credentials || !c.LoginGuide || c.Accounts {
		t.Fatalf("capacidades = %+v", c)
	}
}

func TestCatalog(t *testing.T) {
	f := setupFake(t)
	tool := newTool(t)
	proj := t.TempDir()
	list, _, err := tool.ListSessions(bg, defaultAcc, app.SessionQuery{Cwd: proj, Limit: 3})
	if err != nil || len(list) != 2 {
		t.Fatalf("ListSessions = %+v, %v", list, err)
	}
	if list[0].ID != "ses_AAA111" || list[0].Tool != domain.ToolOpenCode || list[0].Cwd != "/proj" ||
		list[0].Extra["project_id"] != "aba436" {
		t.Fatalf("la más reciente primero: %+v", list[0])
	}
	if got := f.lastCall(t); got != "session list --format json --max-count 3" {
		t.Fatalf("argv = %q", got)
	}
	found, err := tool.FindSession(bg, defaultAcc, "ses_BBB222")
	if err != nil || len(found) != 1 || found[0].ID != "ses_BBB222" {
		t.Fatalf("FindSession = %+v, %v", found, err)
	}
	if found, err := tool.FindSession(bg, defaultAcc, "../x"); err != nil || found != nil {
		t.Fatalf("ID no válido: %+v, %v", found, err)
	}
}

func TestPlanExport(t *testing.T) {
	setupFake(t)
	tool := newTool(t)
	plan, err := tool.PlanExport(bg, defaultAcc, app.ExportRequest{IDs: []string{"ses_AAA111", "ses_CCC333", "ses_AAA111"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Sessions) != 2 || len(plan.Entries) != 2 {
		t.Fatalf("plan = %+v", plan)
	}
	listed, extra := plan.Sessions[0], plan.Sessions[1]
	if listed.Cwd != "/proj" || listed.Size == 0 {
		t.Fatalf("sesión del listado: %+v", listed)
	}
	if extra.Title != "Info ses_CCC333" || extra.Cwd != "/otro" || extra.ModTime.UnixMilli() != 1794602000000 ||
		extra.Extra["project_id"] != "p9" {
		t.Fatalf("sesión leída de la exportación: %+v", extra)
	}
	if plan.Project.Cwd != "" || len(plan.Warnings) != 1 || plan.Warnings[0].Code != domain.WarnSensitive {
		t.Fatalf("proyecto/avisos: %+v %+v", plan.Project, plan.Warnings)
	}
	e := plan.Entries[1]
	if e.Dst != "opencode/sessions/ses_CCC333.json" || e.Src != "" || !strings.Contains(string(e.Data), `"Info ses_CCC333"`) ||
		e.Validate() != nil || extra.Size != int64(len(e.Data)) {
		t.Fatalf("entrada = %+v", e)
	}
}

func TestPlanExportErrors(t *testing.T) {
	setupFake(t)
	tool := newTool(t)
	_, err := tool.PlanExport(bg, defaultAcc, app.ExportRequest{IDs: []string{"ses_AAA111", "ses_NOPE"}})
	if err == nil || !strings.Contains(err.Error(), "Session not found") {
		t.Fatalf("err = %v", err)
	}
	if _, err := tool.PlanExport(bg, defaultAcc, app.ExportRequest{IDs: []string{"--help"}}); err == nil {
		t.Fatal("ID no válido aceptado")
	}
	if _, err := tool.PlanExport(bg, defaultAcc, app.ExportRequest{}); !errors.Is(err, app.ErrNoSessions) {
		t.Fatalf("sin IDs: %v", err)
	}
	t.Setenv("FAKE_EMPTY", "1")
	if _, err := tool.PlanExport(bg, defaultAcc, app.ExportRequest{Latest: true, ProjectCwd: t.TempDir()}); !errors.Is(err, app.ErrNoSessions) {
		t.Fatalf("Latest sin sesiones: %v", err)
	}
}

func TestPlanExportLatest(t *testing.T) {
	setupFake(t)
	proj := t.TempDir()
	plan, err := newTool(t).PlanExport(bg, defaultAcc, app.ExportRequest{Latest: true, ProjectCwd: proj})
	if err != nil || len(plan.Sessions) != 1 || plan.Sessions[0].ID != "ses_AAA111" || plan.Project.Cwd != "/proj" {
		t.Fatalf("Latest = %+v, %v", plan, err)
	}
}

// bundleView es un app.BundleView en memoria sobre una carpeta.
type bundleView struct {
	root string
	m    app.Manifest
}

func (b bundleView) Manifest() app.Manifest { return b.m }
func (b bundleView) Root() string           { return b.root }
func (b bundleView) Open(p string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(b.root, filepath.FromSlash(p)))
}

func TestNativeImport(t *testing.T) {
	f := setupFake(t)
	root := t.TempDir()
	rel := "opencode/sessions/ses_AAA111.json"
	if err := os.MkdirAll(filepath.Join(root, "opencode", "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := app.Manifest{Tool: domain.ToolOpenCode, Project: domain.Project{Cwd: "/origen"},
		Sessions: []domain.Session{{ID: "ses_AAA111"}}, Files: []app.BundleFile{{Path: rel}}}
	tool := newTool(t)
	// Sin DestCwd (la resuelve y confirma app) no se planifica: opencode
	// usaría la carpeta que trae cada archivo.
	if _, err := tool.PlanNativeImport(bg, defaultAcc, bundleView{root, m}, app.ImportRequest{}); !errors.Is(err, app.ErrMisconfig) {
		t.Fatalf("sin DestCwd: %v", err)
	}
	p, err := tool.PlanNativeImport(bg, defaultAcc, bundleView{root, m}, app.ImportRequest{DestCwd: "/aqui", DestFromManifest: true})
	if err != nil || len(p.State.(nativeState).files) != 1 || !p.Summary.DestFromManifest || p.Summary.DestCwd != "/aqui" || len(p.Confirmations) != 0 {
		t.Fatalf("plan = %+v, %v", p, err)
	}
	if n := len(f.calls()); n != 0 {
		t.Fatal("planificar no debe llamar a opencode")
	}
	res, err := tool.RunNativeImport(bg, p)
	if err != nil || len(res.Written) != 1 || res.Written[0] != "ses_AAA111" {
		t.Fatalf("RunNativeImport = %+v, %v", res, err)
	}
	if got := f.lastCall(t); got != "session import --directory /aqui "+p.State.(nativeState).files[0] {
		t.Fatalf("argv = %q", got)
	}
	t.Setenv("FAKE_EXISTS", "1")
	if res, err = tool.RunNativeImport(bg, p); err != nil || len(res.Written) != 0 || len(res.Warnings) != 1 {
		t.Fatalf("sesión existente: %+v, %v", res, err)
	}
	if _, err := tool.RunNativeImport(bg, &app.NativeImportPlan{}); !errors.Is(err, app.ErrMisconfig) {
		t.Fatalf("plan ajeno: %v", err)
	}
	bad := []app.Manifest{
		{Tool: domain.ToolClaude, Sessions: m.Sessions, Files: m.Files},
		{Tool: domain.ToolOpenCode, Sessions: m.Sessions, Files: append(m.Files, app.BundleFile{Path: "otro/x"})},
		{Tool: domain.ToolOpenCode, Sessions: []domain.Session{{ID: "ses_ZZZ"}}, Files: m.Files},
		{Tool: domain.ToolOpenCode},
	}
	for i, bm := range bad {
		if _, err := tool.PlanNativeImport(bg, defaultAcc, bundleView{root, bm}, app.ImportRequest{}); err == nil {
			t.Errorf("paquete %d aceptado", i)
		}
	}
}

func TestResumeArgs(t *testing.T) {
	tool := New(nil)
	argv, env := tool.ResumeArgs(defaultAcc, "ses_A1")
	if strings.Join(argv, " ") != "opencode -s ses_A1" || env != nil {
		t.Fatal(argv, env)
	}
	if argv, _ = tool.ResumeArgs(domain.Account{Command: "oc"}, "ses_A1"); argv[0] != "oc" {
		t.Fatal(argv)
	}
	if argv, _ = tool.ResumeArgs(domain.Account{}, "ses_A1"); argv[0] != "opencode" {
		t.Fatal(argv)
	}
	if m := tool.AuthModes(); !strings.Contains(m, "creds") {
		t.Fatal(m)
	}
}

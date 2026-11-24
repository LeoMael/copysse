package agy

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestCapabilities(t *testing.T) {
	c := app.Capabilities(New())
	if !c.Sessions || !c.Export || !c.Import || c.NativeImport || c.Auth || !c.LoginGuide || !c.Accounts {
		t.Fatalf("capacidades = %+v", c)
	}
}

// TestDescribe: el nombre para mostrar es el del producto, sin el id entre
// paréntesis (como "Claude Code" o "Codex"); el id sigue siendo "agy".
func TestDescribe(t *testing.T) {
	name, exp := app.Describe(New())
	if name != "Antigravity CLI" || !exp {
		t.Errorf("Describe = %q, %v; quiero \"Antigravity CLI\", experimental", name, exp)
	}
	if id := New().ID(); id != "agy" {
		t.Errorf("ID = %q", id)
	}
}

func TestCatalog(t *testing.T) {
	acc := account(fakeStore(t, "/home/u/proyecto", "/home/u/otro dir"))
	tool := New()
	cs, _, err := tool.ListSessions(bg, acc, app.SessionQuery{All: true})
	if err != nil || len(cs) != 2 {
		t.Fatalf("ListSessions = %+v, %v", cs, err)
	}
	c2, c1 := cs[0], cs[1]
	if c2.ID != id2 || c1.ID != id1 {
		t.Fatalf("orden: %s, %s (la más reciente primero)", c2.ID, c1.ID)
	}
	if c1.Size != int64(len("SQLite format 3\x00 uno"))+10+4 || c1.Extra != nil {
		t.Fatalf("tamaño de 1: %+v", c1)
	}
	if c1.Cwd != "/home/u/proyecto" || c1.Title != "Primera" || c1.Tool != domain.ToolAgy {
		t.Fatalf("last_conversations manda sobre los metadatos: %+v", c1)
	}
	if c2.Cwd != filepath.FromSlash("/home/u/otro dir") || strings.ContainsRune(c2.Title, 0x1b) || c2.Extra["wal"] != "true" ||
		c2.Size != int64(len("SQLite format 3\x00 dos dos")+3) {
		t.Fatalf("metadatos de 2: %+v", c2)
	}
	proj, _, err := tool.ListSessions(bg, acc, app.SessionQuery{Cwd: "/home/u/proyecto/"})
	if err != nil || len(proj) != 1 || proj[0].ID != id1 {
		t.Fatalf("filtro por proyecto: %+v, %v", proj, err)
	}
	if f, err := tool.FindSession(bg, acc, "../x"); err != nil || f != nil {
		t.Fatalf("ID no válido: %v, %v", f, err)
	}
	if f, err := tool.FindSession(bg, acc, id1); err != nil || len(f) != 1 || f[0].ID != id1 {
		t.Fatalf("FindSession = %v, %v", f, err)
	}
}

func TestListNoDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "antigravity-cli")
	if _, _, err := New().ListSessions(bg, account(dir), app.SessionQuery{All: true}); !errors.Is(err, ErrNoDir) {
		t.Fatalf("err = %v", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if cs, _, err := New().ListSessions(bg, account(dir), app.SessionQuery{All: true}); err != nil || len(cs) != 0 {
		t.Fatal(cs, err)
	}
	if d := (&Tool{Dir: dir}); d.mustStore(t).dir != dir {
		t.Fatal("Tool.Dir sin cuenta")
	}
}

func (t *Tool) mustStore(tb testing.TB) store {
	s, err := t.storeFor(domain.Account{})
	if err != nil {
		tb.Fatal(err)
	}
	return s
}

func TestPlanExport(t *testing.T) {
	acc := account(fakeStore(t, "/home/u/proyecto", "/home/u/otro"))
	plan, err := New().PlanExport(bg, acc, app.ExportRequest{IDs: []string{id1, id2, id1}})
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, e := range plan.Entries {
		paths = append(paths, e.Dst)
	}
	want := []string{
		"agy/conversations/" + id1 + ".db",
		"agy/brain/" + id1 + "/plan.md",
		"agy/brain/" + id1 + "/scratch/notas.md",
		"agy/annotations/" + id1 + ".pbtxt",
		"agy/conversations/" + id2 + ".db",
		"agy/conversations/" + id2 + ".db-wal",
	}
	if strings.Join(paths, "\n") != strings.Join(want, "\n") {
		t.Fatalf("archivos:\n%s\nquiero:\n%s", strings.Join(paths, "\n"), strings.Join(want, "\n"))
	}
	if len(plan.Sessions) != 2 || plan.Project.Cwd != "" || len(plan.Warnings) != 2 ||
		plan.Warnings[0].Code != domain.WarnExperimental || plan.Warnings[1].Code != domain.WarnSessionRunning {
		t.Fatalf("plan = %+v", plan)
	}
	latest, err := New().PlanExport(bg, acc, app.ExportRequest{Latest: true, ProjectCwd: "/home/u/proyecto"})
	if err != nil || len(latest.Sessions) != 1 || latest.Sessions[0].ID != id1 || latest.Project.Cwd != "/home/u/proyecto" {
		t.Fatalf("Latest = %+v, %v", latest, err)
	}
	for _, ids := range [][]string{nil, {"../etc"}, {"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"}} {
		if _, err := New().PlanExport(bg, acc, app.ExportRequest{IDs: ids}); err == nil {
			t.Errorf("ids %v aceptados", ids)
		}
	}
	if _, err := New().PlanExport(bg, acc, app.ExportRequest{Latest: true, ProjectCwd: "/nada"}); !errors.Is(err, app.ErrNoSessions) {
		t.Errorf("Latest sin conversaciones: %v", err)
	}
}

func TestDetect(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	bin := filepath.Join(t.TempDir(), "agy")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 1.5.8\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if v, ok := (&Tool{Bin: bin}).Detect(bg); !ok || v != "1.5.8" {
		t.Fatalf("Detect = %q %v", v, ok)
	}
	if _, ok := (&Tool{Bin: filepath.Join(t.TempDir(), "no")}).Detect(bg); ok {
		t.Fatal("Detect de un binario inexistente")
	}
}

func TestGuideTexts(t *testing.T) {
	g := New().LoginGuide(domain.Account{Name: "2", Command: "agy2"})
	for _, w := range []string{"llavero", "Google", "agy2", "/logout", "1.5.16"} {
		if !strings.Contains(g, w) {
			t.Errorf("la guía no menciona %q", w)
		}
	}
	if ResumeHint(id1) != "agy --conversation "+id1 || !strings.Contains(ExperimentalWarning, "EXPERIMENTAL") {
		t.Fatal(ResumeHint(id1))
	}
	if New().Layout() == nil {
		t.Fatal("Layout debe permitir cuentas")
	}
}

func TestURIPath(t *testing.T) {
	if got := uriPath("file:///ruta%20x"); got != filepath.FromSlash("/ruta x") {
		t.Fatal(got)
	}
	if got := uriPath("https://x/y"); got != "https://x/y" {
		t.Fatal(got)
	}
	if got := uriPath("file:///C:/x"); got != filepath.FromSlash("C:/x") {
		t.Fatal(got)
	}
}

func TestResumeArgs(t *testing.T) {
	tool := New()
	argv, env := tool.ResumeArgs(domain.Account{Tool: domain.ToolAgy}, id1)
	if strings.Join(argv, " ") != "agy --conversation "+id1 || env != nil {
		t.Fatal(argv, env)
	}
	argv, _ = tool.ResumeArgs(domain.Account{}, id1)
	if argv[0] != "agy" {
		t.Fatal(argv)
	}
	argv, _ = tool.ResumeArgs(domain.Account{Tool: domain.ToolAgy, Command: "agy-w"}, id1)
	if argv[0] != "agy-w" {
		t.Fatal(argv)
	}
}

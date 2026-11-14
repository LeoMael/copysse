package codex

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestLayout(t *testing.T) {
	base := env(t)
	t.Setenv("CODEX_HOME", "")
	h := filepath.Join(base, "home")
	l := Layout{}
	want := map[string]string{"": filepath.Join(h, ".codex"), "default": filepath.Join(h, ".codex"),
		"trabajo": filepath.Join(h, ".codex-trabajo")}
	for acc, w := range want {
		if got, err := l.Home(acc); err != nil || got != w {
			t.Errorf("Home(%q) = %q, %v; quiero %q", acc, got, err, w)
		}
	}
	t.Setenv("CODEX_HOME", filepath.Join(base, "x", "y")+string(filepath.Separator))
	if got, _ := l.Home("default"); got != filepath.Join(base, "x", "y") {
		t.Errorf("Home(default) con CODEX_HOME = %q", got)
	}
	if got, _ := l.Home("trabajo"); got != filepath.Join(h, ".codex-trabajo") {
		t.Errorf("una cuenta con nombre no debe usar CODEX_HOME: %q", got)
	}
	for _, bad := range []string{"..", "a/b", `a\b`, "a\nb", "Mayus"} {
		if _, err := l.Home(bad); err == nil {
			t.Errorf("Home(%q) debería fallar", bad)
		}
	}
	if l.EnvVar() != "CODEX_HOME" {
		t.Errorf("EnvVar = %q", l.EnvVar())
	}
	if err := CheckHome(filepath.Join(base, "nada")); err == nil {
		t.Error("CheckHome de una carpeta inexistente debería fallar")
	}
}

func TestResumeArgs(t *testing.T) {
	tool := &Tool{}
	cases := []struct {
		acc  domain.Account
		argv string
		env  []string
	}{
		{domain.Account{Tool: domain.ToolCodex, Name: "trabajo", Home: "/h/.codex-trabajo", Command: "codex-trabajo"},
			"codex-trabajo resume " + idMain, nil},
		{account("default", "/h/.codex"), "codex resume " + idMain, nil},
		{domain.Account{Name: "x", Home: "/h/.codex-x"}, "codex resume " + idMain, []string{"CODEX_HOME=/h/.codex-x"}},
		{domain.Account{Tool: domain.ToolCodex}, "codex resume x; rm", nil},
	}
	for _, c := range cases {
		id := idMain
		if strings.Contains(c.argv, "x; rm") {
			id = "x; rm"
		}
		argv, env := tool.ResumeArgs(c.acc, id)
		if strings.Join(argv, " ") != c.argv || strings.Join(env, " ") != strings.Join(c.env, " ") {
			t.Errorf("ResumeArgs(%+v) = %q %q", c.acc, argv, env)
		}
	}
	if argv, _ := tool.ResumeArgs(domain.Account{}, "x; rm"); len(argv) != 3 || argv[2] != "x; rm" {
		t.Errorf("el id va como un solo argumento, sin citar: %q", argv)
	}
	if !strings.Contains(tool.AuthModes(), "creds") {
		t.Error(tool.AuthModes())
	}
}

// Un rollout ilegible se omite con aviso al listar y es un error al importar.
func TestScanHomeUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("permisos Unix")
	}
	base := env(t)
	home, _ := fakeHome(t, base)
	bad := filepath.Join(home, filepath.FromSlash(SessionsDir+"/"+relMain))
	if err := os.Chmod(bad, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(bad, 0o600)
	l, warns, err := (&Tool{}).ListSessions(context.Background(), account("default", home), app.SessionQuery{All: true})
	if err != nil || len(warns) != 1 || warns[0].Code != domain.WarnPartial || len(l) == 0 {
		t.Fatalf("ListSessions = %d %+v %v", len(l), warns, err)
	}
	if _, err := scanHomeStrict(home); err == nil {
		t.Fatal("scanHomeStrict debería fallar")
	}
}

func TestParseRolloutName(t *testing.T) {
	id, rel, ok := ParseRolloutName(filepath.Base(relMain))
	if !ok || id != idMain || rel != relMain {
		t.Errorf("ParseRolloutName = %q %q %v", id, rel, ok)
	}
	for _, bad := range []string{"rollout-x.jsonl", idMain + ".jsonl", "rollout-2026-11-07T12-47-02-" + idMain + ".json"} {
		if _, _, ok := ParseRolloutName(bad); ok {
			t.Errorf("%q no debería ser un rollout", bad)
		}
	}
}

func TestScanHome(t *testing.T) {
	base := env(t)
	home, cwd := fakeHome(t, base)
	all, warns, err := scanHome(home)
	if err != nil || warns != nil {
		t.Fatal(err, warns)
	}
	if len(all) != 5 || all[len(all)-1].ID != idOld {
		t.Fatalf("scanHome: %d sesiones, la última %s", len(all), all[len(all)-1].ID)
	}
	byID := map[string]*rollout{}
	for _, r := range all {
		byID[r.ID] = r
	}
	m := byID[idMain]
	if m.Title != "Arreglar tests" || m.FirstPrompt != "arregla el test" || m.Cwd != cwd ||
		m.CLIVersion != "0.167.0" || m.Source != "cli" || m.Originator != "codex-tui" || m.isSubagent() ||
		m.RelPath != relMain || m.StartedAt.IsZero() || m.Size == 0 {
		t.Errorf("sesión principal mal leída: %+v", m)
	}
	if o := byID[idOld]; o.FirstPrompt != "hola" || o.CLIVersion != "0.104.0-alpha.1" || o.Title != "" {
		t.Errorf("sesión antigua mal leída: %+v", o)
	}
	if s := byID[idSub]; !s.isSubagent() || s.ParentID != idMain || s.Source != "subagent" {
		t.Errorf("subagente mal leído: %+v", s)
	}
	if a := byID[idArch]; !a.Archived {
		t.Errorf("debería estar archivada: %+v", a)
	}
	if l, _, err := scanHome(filepath.Join(base, "vacio")); err != nil || len(l) != 0 {
		t.Errorf("scanHome de un home vacío: %v %v", l, err)
	}
}

func TestListFind(t *testing.T) {
	base := env(t)
	home, cwd := fakeHome(t, base)
	tool, acc, ctx := &Tool{}, account("default", home), context.Background()
	list := func(q app.SessionQuery) []string {
		l, _, err := tool.ListSessions(ctx, acc, q)
		if err != nil {
			t.Fatal(err)
		}
		return sessionIDs(l)
	}
	if got := list(app.SessionQuery{Cwd: cwd}); strings.Join(got, ",") != idMain+","+idMain2 {
		t.Errorf("List por cwd: %v", got)
	}
	if got := list(app.SessionQuery{Cwd: cwd, IncludeArchived: true, IncludeSubagents: true}); len(got) != 4 {
		t.Errorf("List con todo: %v", got)
	}
	if got := list(app.SessionQuery{All: true, Limit: 2}); len(got) != 2 {
		t.Errorf("List con límite: %v", got)
	}
	f, err := tool.FindSession(ctx, acc, strings.ToUpper(idSub))
	if err != nil || len(f) != 1 || f[0].Extra[ExtraParent] != idMain || f[0].Versions[0] != "0.167.0" {
		t.Errorf("Find: %+v %v", f, err)
	}
	if _, err := tool.FindSession(ctx, acc, "../x"); err == nil {
		t.Error("Find con un id inválido debería fallar")
	}
}

func sessionIDs(l []domain.Session) []string {
	var out []string
	for _, s := range l {
		out = append(out, s.ID)
	}
	return out
}

func TestDetect(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	tool := &Tool{Bin: fakeCodex(t)}
	if v, ok := tool.Detect(context.Background()); !ok || v != "0.167.0" {
		t.Errorf("Detect = %q %v", v, ok)
	}
	tool.Bin = filepath.Join(t.TempDir(), "no-existe")
	if _, ok := tool.Detect(context.Background()); ok {
		t.Error("Detect sin codex debería dar ok=false")
	}
}

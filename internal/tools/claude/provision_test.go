package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/installer"
)

var ctx = context.Background()

// provTool es el adaptador para planificar copias en las pruebas.
func provTool(goos string, getenv func(string) string) *Tool {
	t := New(Options{})
	t.goos, t.getenv = goos, getenv
	return t
}

// parseCopy es lo que hace la CLI con --copy: separar por comas.
func parseCopy(s string) []string {
	var out []string
	for _, k := range strings.Split(s, ",") {
		if k = strings.TrimSpace(k); k != "" && k != "none" {
			out = append(out, k)
		}
	}
	return out
}

func sandbox(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	return home
}

func writeMode(t *testing.T, p, s string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), mode); err != nil {
		t.Fatal(err)
	}
}

// fakeSource crea una ~/.claude de mentira con todo lo que nunca debe copiarse.
func fakeSource(t *testing.T, home string) string {
	src := filepath.Join(home, ".claude")
	settings := `{
  "attribution": {"commit": "", "pr": ""},
  "hooks": {
    "PreToolUse": [{"matcher": "Bash", "hooks": [
      {"type": "command", "command": "bash \"$HOME/.claude/hooks/block-claude-coauthor.sh\""},
      {"type": "command", "command": "bash '` + src + `/hooks/state.sh' session"},
      {"type": "command", "command": "~/.claude/hooks/a.sh && ${HOME}/.claude/hooks/b.sh"},
      {"type": "command", "command": "~/.claude-otra/hooks/no-tocar.sh"}
    ]}]
  },
  "statusLine": {"type": "command", "command": "~/.claude/statusline.sh"}
}
`
	writeMode(t, filepath.Join(src, "settings.json"), settings, 0o644)
	writeMode(t, filepath.Join(src, "hooks", "block-claude-coauthor.sh"), "#!/bin/sh\nexit 0\n", 0o755)
	writeMode(t, filepath.Join(src, "hooks", "lib", "util.sh"), "x\n", 0o644)
	writeMode(t, filepath.Join(src, "CLAUDE.md"), "# instrucciones\n", 0o644)
	writeMode(t, filepath.Join(src, "skills", "s1", "SKILL.md"), "skill\n", 0o644)
	writeMode(t, filepath.Join(src, "agents", "a.md"), "agent\n", 0o644)
	writeMode(t, filepath.Join(src, ".credentials.json"), `{"secreto":1}`, 0o600)
	writeMode(t, filepath.Join(src, "hooks", ".credentials.json"), `{"secreto":2}`, 0o600)
	writeMode(t, filepath.Join(src, "hooks", ".claude.json", "x"), `{"secreto":3}`, 0o600)
	writeMode(t, filepath.Join(src, "projects", "-x", "s.jsonl"), "{}\n", 0o644)
	writeMode(t, filepath.Join(src, "history.jsonl"), "{}\n", 0o644)
	writeMode(t, filepath.Join(src, ".claude.json"), "{}\n", 0o600)
	if runtime.GOOS != "windows" {
		os.Symlink("block-claude-coauthor.sh", filepath.Join(src, "hooks", "enlace.sh"))
		os.Symlink("/no/existe", filepath.Join(src, "hooks", "roto.sh"))
	}
	return src
}

func acc(home, name string) domain.Account {
	if name == "default" {
		return domain.Account{Tool: domain.ToolClaude, Name: name, Home: filepath.Join(home, ".claude"), IsDefault: true}
	}
	return domain.Account{Tool: domain.ToolClaude, Name: name, Home: filepath.Join(home, ".claude-"+name)}
}

// provision planifica y ejecuta la copia como hace app.Accounts.Add.
func provision(t *testing.T, from, to domain.Account, items []string) *app.ProvisionPlan {
	t.Helper()
	pp, err := provTool("linux", nil).PlanProvision(ctx, from, to, items)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(to.Home, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := (installer.Installer{}).Apply(ctx, pp.Install, fsplan.ApplyOptions{BackupRoot: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	return pp
}

func warned(pp *app.ProvisionPlan, sub string) bool {
	for _, w := range pp.Warnings {
		if strings.Contains(w.Text, sub) {
			return true
		}
	}
	return false
}

func TestProvisionDefaultCopy(t *testing.T) {
	home := sandbox(t)
	fakeSource(t, home)
	_, items := provTool("", nil).ProvisionItems()
	to := acc(home, "cuenta2")
	pp := provision(t, acc(home, "default"), to, items)
	dst := to.Home
	if warned(pp, "no hooks/") {
		t.Fatalf("no debería avisar de hooks: %v", pp.Warnings)
	}
	if strings.Join(pp.Items, ",") != "settings.json,hooks,CLAUDE.md" || len(pp.Missing) != 0 {
		t.Fatalf("items: %v missing: %v", pp.Items, pp.Missing)
	}
	for _, p := range []string{"settings.json", "hooks/block-claude-coauthor.sh", "hooks/lib/util.sh", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(dst, p)); err != nil {
			t.Errorf("falta %s", p)
		}
	}
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(filepath.Join(dst, "hooks/block-claude-coauthor.sh"))
		if fi.Mode().Perm()&0o100 == 0 {
			t.Error("el hook perdió el bit de ejecución")
		}
		if b, err := os.ReadFile(filepath.Join(dst, "hooks/enlace.sh")); err != nil || string(b) != "#!/bin/sh\nexit 0\n" {
			t.Errorf("enlace a archivo: %q %v", b, err)
		}
		if !warned(pp, "roto.sh: está roto") {
			t.Errorf("faltó el aviso del enlace roto: %v", pp.Warnings)
		}
	}
	for _, p := range []string{".credentials.json", "hooks/.credentials.json", "hooks/.claude.json", ".claude.json", "projects",
		"history.jsonl", "skills", "agents", "commands", "hooks/roto.sh"} {
		if _, err := os.Lstat(filepath.Join(dst, p)); err == nil {
			t.Errorf("no debería existir %s", p)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dst, "settings.json"))
	s := string(b)
	if !json.Valid(b) {
		t.Fatalf("settings inválido:\n%s", s)
	}
	for _, w := range []string{
		`bash \"$HOME/.claude-cuenta2/hooks/block-claude-coauthor.sh\"`,
		`bash '` + dst + `/hooks/state.sh' session`,
		`~/.claude-cuenta2/hooks/a.sh && ${HOME}/.claude-cuenta2/hooks/b.sh`,
		`~/.claude-otra/hooks/no-tocar.sh`,
		`~/.claude/statusline.sh`,
		"{\n  \"attribution\"",
	} {
		if !strings.Contains(s, w) {
			t.Errorf("settings.json no contiene %q:\n%s", w, s)
		}
	}
	if strings.Contains(s, "/.claude/hooks") {
		t.Errorf("quedó una ruta a los hooks de origen:\n%s", s)
	}
	for _, w := range []string{"se reescriben rutas", "~/.claude (1 vez)", "attribution"} {
		if !warned(pp, w) {
			t.Errorf("falta el aviso %q: %v", w, pp.Warnings)
		}
	}
}

func TestProvisionMatrix(t *testing.T) {
	cases := []struct {
		copy      string
		present   []string
		absent    []string
		hooksWarn bool
	}{
		{"settings", []string{"settings.json"}, []string{"hooks", "CLAUDE.md"}, true},
		{"none", nil, []string{"settings.json", "hooks", "CLAUDE.md"}, false},
		{"settings,hooks,claude-md,skills,agents,commands", []string{"settings.json", "hooks", "CLAUDE.md", "skills/s1/SKILL.md", "agents/a.md"}, []string{"commands", "projects"}, false},
		{"skills", []string{"skills/s1/SKILL.md"}, []string{"settings.json"}, false},
	}
	for _, c := range cases {
		t.Run(c.copy, func(t *testing.T) {
			home := sandbox(t)
			src := fakeSource(t, home)
			items := parseCopy(c.copy)
			to := acc(home, "x")
			pp := provision(t, acc(home, "default"), to, items)
			if warned(pp, "no hooks/") != c.hooksWarn {
				t.Errorf("aviso de hooks: %v", pp.Warnings)
			}
			for _, p := range c.present {
				if _, err := os.Stat(filepath.Join(to.Home, p)); err != nil {
					t.Errorf("falta %s", p)
				}
			}
			for _, p := range c.absent {
				if _, err := os.Lstat(filepath.Join(to.Home, p)); err == nil {
					t.Errorf("sobra %s", p)
				}
			}
			if strings.Contains(c.copy, "commands") && strings.Join(pp.Missing, ",") != "commands" {
				t.Errorf("missing: %v", pp.Missing)
			}
			if c.copy == "settings" {
				b, _ := os.ReadFile(filepath.Join(to.Home, "settings.json"))
				if !strings.Contains(string(b), src+"/hooks/state.sh") {
					t.Error("sin copiar hooks, settings debe seguir apuntando a los del origen")
				}
			}
		})
	}
}

func TestProvisionFromOtherAccountAndErrors(t *testing.T) {
	home := sandbox(t)
	fakeSource(t, home)
	uno := acc(home, "uno")
	provision(t, acc(home, "default"), uno, []string{"settings", "hooks"})
	provision(t, uno, acc(home, "dos"), []string{"settings", "hooks", "settings"})
	b, _ := os.ReadFile(filepath.Join(home, ".claude-dos", "settings.json"))
	if !strings.Contains(string(b), "$HOME/.claude-dos/hooks/block-claude-coauthor.sh") || strings.Contains(string(b), ".claude-uno") {
		t.Fatalf("desde uno:\n%s", b)
	}
	c := provTool("", nil)
	if pp, err := c.PlanProvision(ctx, acc(home, "noexiste"), acc(home, "tres"), nil); err != nil || len(pp.Install.Ops) != 0 {
		t.Fatalf("sin elementos: %+v %v", pp, err)
	}
	bad := []struct {
		from, to domain.Account
		items    []string
	}{
		{acc(home, "noexiste"), acc(home, "tres"), []string{"settings"}},
		{acc(home, "default"), domain.Account{Home: "rel"}, []string{"settings"}},
		{acc(home, "default"), acc(home, "tres"), []string{"credenciales"}},
	}
	for _, x := range bad {
		if _, err := c.PlanProvision(ctx, x.from, x.to, x.items); err == nil {
			t.Errorf("esperaba error con %+v", x)
		}
	}
	// Un archivo donde se espera una carpeta.
	writeMode(t, filepath.Join(home, ".claude", "agents2"), "", 0o644)
	os.RemoveAll(filepath.Join(home, ".claude", "commands"))
	writeMode(t, filepath.Join(home, ".claude", "commands"), "x", 0o644)
	if _, err := c.PlanProvision(ctx, acc(home, "default"), acc(home, "tres"), []string{"commands"}); err == nil ||
		!strings.Contains(err.Error(), "no es una carpeta") {
		t.Errorf("tipo incorrecto: %v", err)
	}
	if _, err := c.PlanProvision(ctx, acc(home, "default"), acc(home, "tres"), []string{"settings", "credenciales"}); err == nil ||
		!strings.Contains(err.Error(), "opciones: settings,hooks") {
		t.Errorf("--copy debería rechazar elementos desconocidos: %v", err)
	}
	if all, def := c.ProvisionItems(); strings.Join(all, ",") != "settings,hooks,claude-md,skills,agents,commands" ||
		strings.Join(def, ",") != "settings,hooks,claude-md" {
		t.Errorf("ProvisionItems = %v %v", all, def)
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.PlanProvision(cctx, acc(home, "default"), acc(home, "tres"), []string{"settings"}); err == nil {
		t.Error("contexto cancelado sin error")
	}
}

func TestProvisionWindowsShHooks(t *testing.T) {
	home := sandbox(t)
	fakeSource(t, home)
	env := map[string]string{}
	c := provTool("windows", func(k string) string { return env[k] })
	pp, err := c.PlanProvision(ctx, acc(home, "default"), acc(home, "w"), []string{"settings", "hooks"})
	if err != nil {
		t.Fatal(err)
	}
	if !warned(pp, "block-claude-coauthor.sh") || !warned(pp, "util.sh") || !warned(pp, "no está definida") {
		t.Fatalf("avisos: %v", pp.Warnings)
	}
	env["CLAUDE_CODE_GIT_BASH_PATH"] = `C:\git\bash.exe`
	pp, _ = c.PlanProvision(ctx, acc(home, "default"), acc(home, "w"), []string{"claude-md"})
	if warned(pp, "Git Bash") {
		t.Fatalf("sin hooks no debe avisar: %v", pp.Warnings)
	}
}

func TestSettingsInvalidJSON(t *testing.T) {
	home := sandbox(t)
	writeMode(t, filepath.Join(home, ".claude", "settings.json"), `{"a": "~/.claude/hooks/x" `, 0o644)
	writeMode(t, filepath.Join(home, ".claude", "hooks", "x"), "", 0o644)
	to := acc(home, "j")
	pp := provision(t, acc(home, "default"), to, []string{"settings", "hooks"})
	if !warned(pp, "JSON válido") || !warned(pp, "sigue mencionando") {
		t.Fatalf("avisos: %v", pp.Warnings)
	}
	job := settingsJob{srcDir: "/h/.claude", dstDir: "/h/.claude-n"}
	in := []byte(`{"a":"/h/.claude/hooks/x"`)
	if out, _, notes := job.convert(in); string(out) != string(in) || len(notes) != 1 || !strings.Contains(notes[0], "del origen") {
		t.Fatalf("origen inválido: %s %v", out, notes)
	}
}

func TestRewriteSettingsBoundaries(t *testing.T) {
	in := `{"a":"/h/.claude/hooks/x","b":"/h/.claude/hooksX/y","c":"/h/.claude/hooks","d":"/h/.claude-2/hooks/z","e":"C:\\h\\.claude\\hooks\\w"}`
	out, rws := rewriteSettings([]byte(in), "/h/.claude", "/h/.claude-n", "/h", []string{"hooks"})
	want := `{"a":"/h/.claude-n/hooks/x","b":"/h/.claude/hooksX/y","c":"/h/.claude-n/hooks","d":"/h/.claude-2/hooks/z","e":"C:\\h\\.claude\\hooks\\w"}`
	if string(out) != want {
		t.Fatalf("\n got %s\nwant %s", out, want)
	}
	if len(rws) != 1 || rws[0].Count != 2 {
		t.Fatalf("%+v", rws)
	}
	if l := leftoverRefs(out, "/h/.claude", "/h"); len(l) != 1 || l[0].Count != 1 {
		t.Fatalf("leftover: %+v", l)
	}
}

func TestProvisionSkillSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("enlaces simbólicos")
	}
	home := sandbox(t)
	src := fakeSource(t, home)
	writeMode(t, filepath.Join(home, "compartidas", "s2", "SKILL.md"), "fuera\n", 0o644)
	if err := os.Symlink(filepath.Join(home, "compartidas", "s2"), filepath.Join(src, "skills", "fuera")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("s1", filepath.Join(src, "skills", "dentro")); err != nil {
		t.Fatal(err)
	}
	to := acc(home, "enl")
	pp := provision(t, acc(home, "default"), to, []string{"skills"})
	if _, err := os.Stat(filepath.Join(to.Home, "skills", "s1", "SKILL.md")); err != nil {
		t.Fatal("la skill normal debe copiarse")
	}
	for _, p := range []string{"fuera", "dentro"} {
		if _, err := os.Lstat(filepath.Join(to.Home, "skills", p)); err == nil {
			t.Errorf("el enlace %s no debería copiarse", p)
		}
	}
	// Fuera de la cuenta: el ln -s apunta al mismo sitio; dentro de lo que
	// se copia: a la cuenta nueva.
	wantOut := "ln -s " + filepath.Join(home, "compartidas", "s2") + " " + filepath.Join(to.Home, "skills", "fuera")
	wantIn := "ln -s " + filepath.Join(to.Home, "skills", "s1") + " " + filepath.Join(to.Home, "skills", "dentro")
	if !warned(pp, "apunta a la carpeta") || !warned(pp, wantOut) || !warned(pp, wantIn) || warned(pp, "no apunta a un archivo") {
		t.Fatalf("avisos de enlaces: %v", pp.Warnings)
	}
}

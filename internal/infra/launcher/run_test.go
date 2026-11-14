package launcher

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runEnv es un launchers.json con el lanzador claude2 y un PATH con un
// `claude` falso.
type runEnv struct {
	dir, manifest, tool, tokenFile string
	path                           string
	got                            struct {
		bin  string
		argv []string
		env  []string
	}
	stderr bytes.Buffer
}

func newRunEnv(t *testing.T) *runEnv {
	t.Helper()
	dir := t.TempDir()
	e := &runEnv{dir: dir, manifest: filepath.Join(dir, ManifestName), tokenFile: filepath.Join(dir, "tok")}
	toolDir := filepath.Join(dir, "tools")
	if err := os.MkdirAll(toolDir, 0o755); err != nil {
		t.Fatal(err)
	}
	e.tool = filepath.Join(toolDir, "claude")
	if err := os.WriteFile(e.tool, []byte("#!/bin/sh\necho claude\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.path = toolDir
	m := &Manifest{Version: manifestVersion, BinDir: filepath.Join(dir, "bin"), Launchers: []Entry{{Command: "claude2",
		Tool: "claude", Account: "2", Home: "/h/.claude-2", EnvVar: "CLAUDE_CONFIG_DIR", TokenVar: "CLAUDE_CODE_OAUTH_TOKEN",
		TokenFile: e.tokenFile, Path: filepath.Join(dir, "bin", "claude2")}}}
	if err := writeManifest(e.manifest, m); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *runEnv) runner(environ []string) Runner {
	return Runner{Manifest: e.manifest, GOOS: "linux", Stderr: &e.stderr,
		Self:    func() (string, error) { return filepath.Join(e.dir, "copysse"), nil },
		Environ: func() []string { return environ },
		Getenv: func(k string) string {
			if k == "PATH" {
				return e.path
			}
			return ""
		},
		Exec: func(bin string, argv, env []string) int {
			e.got.bin, e.got.argv, e.got.env = bin, argv, env
			return 7
		}}
}

func envValue(env []string, k string) (string, bool) {
	for _, kv := range env {
		if name, v, _ := strings.Cut(kv, "="); name == k {
			return v, true
		}
	}
	return "", false
}

// El lanzador fija la carpeta de la cuenta, lee el token al lanzar y pasa
// los argumentos tal cual; devuelve el código de la herramienta.
func TestRunSetsHomeAndToken(t *testing.T) {
	e := newRunEnv(t)
	if err := os.WriteFile(e.tokenFile, []byte("tok-de-la-cuenta-2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inherited := []string{"PATH=/x", "CLAUDE_CONFIG_DIR=/h/.claude", "CLAUDE_CODE_OAUTH_TOKEN=tok-de-otra", "OTRA=1"}
	code := e.runner(inherited).Run("claude2", []string{"-p", "hola mundo", "--"})
	if code != 7 || e.got.bin != e.tool || strings.Join(e.got.argv, "|") != e.tool+"|-p|hola mundo|--" {
		t.Fatalf("code=%d bin=%s argv=%q %s", code, e.got.bin, e.got.argv, e.stderr.String())
	}
	if v, _ := envValue(e.got.env, "CLAUDE_CONFIG_DIR"); v != "/h/.claude-2" {
		t.Errorf("CLAUDE_CONFIG_DIR=%q", v)
	}
	if v, _ := envValue(e.got.env, "CLAUDE_CODE_OAUTH_TOKEN"); v != "tok-de-la-cuenta-2" {
		t.Errorf("token=%q", v)
	}
	if strings.Count(strings.Join(e.got.env, "\n"), "CLAUDE_CODE_OAUTH_TOKEN=") != 1 {
		t.Errorf("token repetido: %q", e.got.env)
	}
	if v, ok := envValue(e.got.env, "OTRA"); !ok || v != "1" {
		t.Error("se perdió el resto del entorno")
	}
	// El token se lee en cada llamada: se cambia y se ve.
	if err := os.WriteFile(e.tokenFile, []byte("tok-nuevo"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.runner(inherited).Run("claude2", nil)
	if v, _ := envValue(e.got.env, "CLAUDE_CODE_OAUTH_TOKEN"); v != "tok-nuevo" {
		t.Errorf("token no releído: %q", v)
	}
}

// Sin token guardado (o vacío) se quita el heredado: sería el de otra cuenta.
func TestRunUnsetsInheritedToken(t *testing.T) {
	e := newRunEnv(t)
	for _, content := range []string{"", "  \n"} {
		if content != "" {
			if err := os.WriteFile(e.tokenFile, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		e.runner([]string{"CLAUDE_CODE_OAUTH_TOKEN=tok-de-otra"}).Run("claude2", nil)
		if _, ok := envValue(e.got.env, "CLAUDE_CODE_OAUTH_TOKEN"); ok {
			t.Errorf("token heredado (%q): %q", content, e.got.env)
		}
	}
}

// La búsqueda de la herramienta se salta el propio copysse (un lanzador es
// un enlace a él) y los lanzadores de copysse, pero no la carpeta de
// comandos entera (el instalador nativo de Claude pone ahí `claude`).
func TestRunResolveSkipsSelfAndLaunchers(t *testing.T) {
	e := newRunEnv(t)
	selfDir := filepath.Join(e.dir, "self")
	launchDir := filepath.Join(e.dir, "bin")
	for _, d := range []string{selfDir, launchDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	self := filepath.Join(e.dir, "copysse")
	if err := os.WriteFile(self, []byte("copysse"), 0o755); err != nil {
		t.Fatal(err)
	}
	// selfDir/claude es un enlace duro a copysse; launchDir/claude un script de copysse.
	if err := os.Link(self, filepath.Join(selfDir, "claude")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(launchDir, "claude"), script(self, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.path = strings.Join([]string{"relativa", selfDir, launchDir, filepath.Dir(e.tool)}, string(os.PathListSeparator))
	e.runner(nil).Run("claude2", nil)
	if e.got.bin != e.tool {
		t.Errorf("ejecutó %s, no %s", e.got.bin, e.tool)
	}
	// En la carpeta de comandos, un `claude` que no es de copysse sí vale.
	native := filepath.Join(launchDir, "claude")
	if err := os.WriteFile(native, []byte("#!/bin/sh\necho nativo\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.runner(nil).Run("claude2", nil)
	if e.got.bin != native {
		t.Errorf("no usó el claude nativo de la carpeta de comandos: %s", e.got.bin)
	}
	// Sin herramienta: 127 y un mensaje claro.
	e.path = selfDir
	e.got.bin = ""
	if code := e.runner(nil).Run("claude2", nil); code != exitNotFound || e.got.bin != "" ||
		!strings.Contains(e.stderr.String(), "no encontré `claude` en el PATH") {
		t.Errorf("sin claude: %d %q", code, e.stderr.String())
	}
}

// Un comando que no está en launchers.json (o una cuenta quitada) no lanza.
func TestRunUnknownCommand(t *testing.T) {
	e := newRunEnv(t)
	for _, cmd := range []string{"claude9", "copysse"} {
		e.stderr.Reset()
		if code := e.runner(nil).Run(cmd, nil); code != exitNotFound || !strings.Contains(e.stderr.String(), "copysse shell-init") {
			t.Errorf("%s: %d %q", cmd, code, e.stderr.String())
		}
	}
	m, _, _ := readManifest(e.manifest)
	m.Launchers[0].Removed = true
	if err := writeManifest(e.manifest, m); err != nil {
		t.Fatal(err)
	}
	if code := e.runner(nil).Run("claude2", nil); code != exitNotFound {
		t.Errorf("cuenta quitada: %d", code)
	}
}

// En Windows solo valen .exe, .cmd, .bat y .com, y las variables no
// distinguen mayúsculas.
func TestRunWindowsRules(t *testing.T) {
	r := Runner{GOOS: "windows"}
	for p, ok := range map[string]bool{`C:\x\claude.exe`: true, `C:\x\claude.CMD`: true, `C:\x\claude.bat`: true,
		`C:\x\claude.com`: true, `C:\x\claude`: false, `C:\x\claude.ps1`: false} {
		if r.runnable(p) != ok {
			t.Errorf("runnable(%s) != %v", p, ok)
		}
	}
	env := setEnv([]string{"Path=x", "claude_config_dir=/viejo"}, "CLAUDE_CONFIG_DIR", "/nuevo", true)
	if strings.Join(env, ";") != "Path=x;CLAUDE_CONFIG_DIR=/nuevo" {
		t.Errorf("setEnv: %q", env)
	}
}

func TestCommandNameAndMain(t *testing.T) {
	for in, want := range map[string]string{"/usr/bin/claude2": "claude2", `C:\Users\a\.local\bin\claude2.exe`: "claude2",
		"copysse.EXE": "copysse", "claude-w": "claude-w"} {
		if got := CommandName(in); got != want {
			t.Errorf("CommandName(%q) = %q", in, got)
		}
	}
	for name, cli := range map[string]bool{"copysse": true, "COPYSSE": true, "copysse-linux-amd64": true, "copysse.test": true,
		"claude2": false, "copysse2": false} {
		if isCopysse(name) != cli {
			t.Errorf("isCopysse(%q) != %v", name, cli)
		}
	}
	if _, ok := Main([]string{"/x/copysse", "session", "list"}); ok {
		t.Error("la CLI normal no es un lanzador")
	}
	if _, ok := Main(nil); ok {
		t.Error("sin argumentos")
	}
	if code, ok := Main([]string{"copysse", "launch", "claude2"}); !ok || code != 2 {
		t.Errorf("launch sin --: %d %v", code, ok)
	}
	if _, _, err := parseLaunch([]string{"bad name", "--"}); err == nil {
		t.Error("nombre no válido")
	}
	if cmd, rest, err := parseLaunch([]string{"claude2", "--", "--", "-x"}); err != nil || cmd != "claude2" ||
		strings.Join(rest, " ") != "-- -x" {
		t.Errorf("parseLaunch: %s %q %v", cmd, rest, err)
	}
}

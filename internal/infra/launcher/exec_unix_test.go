//go:build !windows

package launcher

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/shell"
)

// TestMain hace de copysse cuando el binario de pruebas se llama como tal
// desde un lanzador (COPYSSE_LAUNCHER_TESTMAIN=1).
func TestMain(m *testing.M) {
	if os.Getenv("COPYSSE_LAUNCHER_TESTMAIN") == "1" {
		if code, ok := Main(os.Args); ok {
			os.Exit(code)
		}
		os.Exit(3)
	}
	os.Exit(m.Run())
}

const fakeClaude = `#!/bin/sh
printf 'dir=%s\n' "$CLAUDE_CONFIG_DIR"
printf 'tok=%s\n' "${CLAUDE_CODE_OAUTH_TOKEN-sin}"
for a in "$@"; do printf 'arg=%s\n' "$a"; done
exit 5
`

// De punta a punta: el script claude2 ejecuta `copysse launch claude2 --`,
// que con syscall.Exec abre el `claude` del PATH con la carpeta y el token de
// la cuenta (leído al lanzar), los argumentos intactos y su código de salida.
func TestLauncherEndToEnd(t *testing.T) {
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(dir, "app")
	tools := filepath.Join(dir, "tools")
	for _, d := range []string{app, tools} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	copysse := filepath.Join(app, "copysse")
	if err := os.Link(self, copysse); err != nil {
		if err := copyFile(self, copysse); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(tools, "claude"), []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "cfg")
	tok := filepath.Join(dir, "tok")
	f := shell.Function{Account: domain.Account{Tool: domain.ToolClaude, Name: "2"}, Command: "claude2", Bin: "claude",
		HomeVar: "CLAUDE_CONFIG_DIR", Home: filepath.Join(dir, "home 2"), TokenVar: "CLAUDE_CODE_OAUTH_TOKEN", TokenFile: tok}
	in := &Installer{Functions: &fakeFns{fns: []shell.Function{f}}, BinDir: func() (string, error) { return filepath.Join(dir, "bin"), nil },
		Target: func() (string, error) { return copysse, nil }, Manifest: filepath.Join(cfg, "copysse", ManifestName), goos: "linux"}
	if _, err := in.SyncLaunchers(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	run := func() (string, int) {
		cmd := exec.Command(filepath.Join(dir, "bin", "claude2"), "-p", "dos palabras", "--resume")
		cmd.Env = []string{"COPYSSE_LAUNCHER_TESTMAIN=1", "XDG_CONFIG_HOME=" + cfg, "HOME=" + dir,
			"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + tools + string(os.PathListSeparator) + "/usr/bin:/bin",
			"CLAUDE_CODE_OAUTH_TOKEN=tok-heredado", "CLAUDE_CONFIG_DIR=/otra"}
		out, err := cmd.CombinedOutput()
		var ee *exec.ExitError
		if err != nil && !errors.As(err, &ee) {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out), cmd.ProcessState.ExitCode()
	}
	out, code := run()
	want := "dir=" + filepath.Join(dir, "home 2") + "\ntok=sin\narg=-p\narg=dos palabras\narg=--resume\n"
	if code != 5 || out != want {
		t.Fatalf("código %d, salida:\n%s\nesperaba:\n%s", code, out, want)
	}
	if err := os.WriteFile(tok, []byte("tok-cuenta-2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _ := run(); !strings.Contains(out, "tok=tok-cuenta-2\n") {
		t.Errorf("token no leído al lanzar:\n%s", out)
	}
}

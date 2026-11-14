package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/accountsrepo"
	"copysse/internal/infra/secret"
)

const sessID = "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

// isolate aísla HOME, XDG_*, TMPDIR y las variables de las herramientas en
// carpetas temporales. Devuelve el HOME ya resuelto.
func isolate(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("las herramientas falsas son scripts de sh")
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	for _, k := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "CLAUDE_CODE_OAUTH_TOKEN", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"} {
		t.Setenv(k, "")
	}
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("SHELL", "/bin/bash")
	tmp := filepath.Join(home, "tmp")
	mustMkdir(t, tmp)
	t.Setenv("TMPDIR", tmp)
	return home
}

// fakeBin pone en el PATH un ejecutable falso name con el script dado.
func fakeBin(t *testing.T, home, name, script string) {
	t.Helper()
	bin := filepath.Join(home, "bin")
	mustMkdir(t, bin)
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(os.Getenv("PATH"), bin) {
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
}

// testIO son las entradas que usan las CLI de prueba (pipeStdin y setStdin
// las cambian para una prueba).
var testIO struct {
	stdin     io.Reader
	promptIn  *os.File
	promptOut io.Writer
}

// testCLI es la CLI de las pruebas: salida en out y errOut, entradas de
// testIO y sin señales reales.
func testCLI(out, errOut io.Writer) *cli {
	c := newCLI(out, errOut)
	c.flagOut = os.Stderr
	if testIO.stdin != nil {
		c.stdin = testIO.stdin
	}
	c.promptIn, c.promptOut = testIO.promptIn, testIO.promptOut
	c.notify = func(ctx context.Context) (context.Context, context.CancelFunc) { return context.WithCancel(ctx) }
	return c
}

// run ejecuta un comando con la CLI de prueba.
func run(args []string, out io.Writer) error {
	return testCLI(out, os.Stderr).run(context.Background(), args)
}

// realMain es main con la CLI de prueba: devuelve el código de salida.
func realMain(args []string, out, errOut io.Writer) int {
	return testCLI(out, errOut).main(args)
}

func runOut(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

// addAccount registra una cuenta de Claude (sin crear su carpeta).
func addAccount(t *testing.T, name string) domain.Account {
	t.Helper()
	home, _ := os.UserHomeDir()
	a := domain.Account{Tool: domain.ToolClaude, Name: name, Home: filepath.Join(home, ".claude-"+name),
		Command: "claude-" + name, AuthMode: domain.AuthLogin}
	if err := (&accountsrepo.Repo{}).Save(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	return a
}

// getAccount lee una cuenta del registro.
func getAccount(t *testing.T, name string) (domain.Account, bool) {
	t.Helper()
	a, ok, err := (&accountsrepo.Repo{}).Get(context.Background(), domain.ToolClaude, name)
	if err != nil {
		t.Fatal(err)
	}
	return a, ok
}

func readToken(account string) (string, error) {
	return secret.TokenStore{}.Token(context.Background(), domain.ToolClaude, account)
}

func writeToken(t *testing.T, account, tok string) {
	t.Helper()
	if err := (secret.TokenStore{}).SetToken(context.Background(), domain.ToolClaude, account, tok); err != nil {
		t.Fatal(err)
	}
}

// encodeDir es la codificación de carpetas de proyecto de Claude Code
// (rutas cortas y ASCII).
func encodeDir(p string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, p)
}

// pipeStdin hace que las lecturas ocultas (token, frases de paso) lleguen de
// input, sin terminal.
func pipeStdin(t *testing.T, input string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	go func() { w.WriteString(input); w.Close() }()
	oldIn, oldOut := testIO.promptIn, testIO.promptOut
	testIO.promptIn, testIO.promptOut = r, &bytes.Buffer{}
	t.Cleanup(func() { testIO.promptIn, testIO.promptOut = oldIn, oldOut; r.Close() })
}

// setStdin hace que `auth receive` lea data.
func setStdin(t *testing.T, data []byte) {
	t.Helper()
	old := testIO.stdin
	testIO.stdin = bytes.NewReader(data)
	t.Cleanup(func() { testIO.stdin = old })
}

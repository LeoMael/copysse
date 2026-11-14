//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/infra/launcher"
)

// e2eClaude es un `claude` falso que solo "funciona" (`-p`) si recibe la
// llave instalada por entorno y la carpeta de la cuenta tiene la marca de
// bienvenida (.claude.json con hasCompletedOnboarding); si no, pide iniciar
// sesión, como el real. Anota la llave que vio (para comprobar que la
// variable global no llega a otras cuentas).
func e2eClaude(t *testing.T, home, logs string) {
	t.Helper()
	fakeBin(t, home, "claude", `#!/bin/sh
if [ "$1" = auth ] && [ "$2" = status ]; then
  if [ -n "$CLAUDE_CODE_OAUTH_TOKEN" ]; then echo '{"loggedIn":true,"authMethod":"oauth_token"}'; exit 0; fi
  echo '{"loggedIn":false,"authMethod":"none"}'; exit 1
fi
printf '%s' "$CLAUDE_CODE_OAUTH_TOKEN" > "`+logs+`/seen-$(basename "${CLAUDE_CONFIG_DIR:-main}")"
cfg="${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json"
if [ "$CLAUDE_CODE_OAUTH_TOKEN" = "`+goodToken+`" ] && grep -q '"hasCompletedOnboarding":true' "$cfg" 2>/dev/null; then
  echo '{"type":"result","is_error":false,"result":"hola"}'; exit 0
fi
echo '{"type":"result","is_error":true,"result":"Invalid API key · Please run /login"}'; exit 1
`)
}

// runLauncher ejecuta un lanzador de copysse (como claude2) con el entorno
// heredado environ, ejecutando de verdad el claude falso.
func runLauncher(t *testing.T, cmd string, environ []string) int {
	t.Helper()
	r := launcher.Runner{Environ: func() []string { return environ },
		Exec: func(bin string, argv, env []string) int {
			c := exec.Command(bin, argv[1:]...)
			c.Env = env
			err := c.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return ee.ExitCode()
			}
			if err != nil {
				t.Fatalf("ejecutar %s: %v", bin, err)
			}
			return 0
		}}
	return r.Run(cmd, []string{"-p", "hola"})
}

// TestTokenPathEndToEnd: crear dos cuentas, instalar la llave en una y
// abrirlas por su lanzador. La que tiene llave funciona (llave por entorno
// y bienvenida ya vista); la otra no recibe nunca la llave global que
// tendría el entorno (la variable del usuario en Windows).
func TestTokenPathEndToEnd(t *testing.T) {
	home := isolate(t)
	logs := t.TempDir()
	e2eClaude(t, home, logs)
	if out, err := runOut(t, "account", "add", "--count", "2", "-y"); err != nil {
		t.Fatalf("account add --count: %v\n%s", err, out)
	}
	for _, n := range []string{"2", "3"} {
		b, err := os.ReadFile(filepath.Join(home, ".claude-"+n, ".claude.json"))
		if err != nil || !strings.Contains(string(b), `"hasCompletedOnboarding":true`) {
			t.Fatalf("marca de bienvenida de la cuenta %s: %v %q", n, err, b)
		}
	}
	pipeStdin(t, "export CLAUDE_CODE_OAUTH_TOKEN="+goodToken+"\n")
	if out, err := runOut(t, "auth", "token", "install", "--account", "2"); err != nil {
		t.Fatalf("auth token install: %v\n%s", err, out)
	}
	global := append(os.Environ(), "CLAUDE_CODE_OAUTH_TOKEN=llave-global-de-la-principal")
	if code := runLauncher(t, "claude2", global); code != 0 {
		t.Fatalf("claude2 con su llave terminó con %d", code)
	}
	if code := runLauncher(t, "claude3", global); code == 0 {
		t.Fatal("claude3 sin llave funcionó")
	}
	if b, _ := os.ReadFile(filepath.Join(logs, "seen-.claude-3")); len(b) != 0 {
		t.Fatalf("la variable global llegó a claude3: %q", b)
	}
	// La llave en el entorno del usuario (Windows) es la guardada: con ella
	// y la marca de bienvenida, la principal funciona igual.
	tok, err := readToken("2")
	if err != nil || tok != goodToken {
		t.Fatalf("llave guardada: %q %v", tok, err)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(`{"hasCompletedOnboarding":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c := exec.Command("claude", "-p", "hola")
	c.Env = append(os.Environ(), "CLAUDE_CODE_OAUTH_TOKEN="+tok, "CLAUDE_CONFIG_DIR=")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("principal con la llave del usuario: %v %s", err, out)
	}
}

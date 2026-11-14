package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/infra/secret"
)

// claudeWithEmail responde a auth status con sesión y email si hay token.
func claudeWithEmail() string {
	return `#!/bin/sh
if [ "$1 $2" = "auth status" ]; then
  if [ -n "$CLAUDE_CODE_OAUTH_TOKEN" ]; then
    echo '{"loggedIn": true, "authMethod": "oauth_token", "email": "ana@example.com"}'; exit 0
  fi
  echo '{"loggedIn": false, "authMethod": "none"}'; exit 1
fi
exit 0
`
}

// account use NOMBRE cambia lo que abre `claude` a secas; use default vuelve.
func TestAccountUseSwitches(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeWithEmail())
	w := addAccount(t, "work")
	mustMkdir(t, w.Home)
	out, err := runOut(t, "account", "use", "work")
	if err != nil || !strings.Contains(out, "`claude` a secas abre ahora la cuenta work") ||
		!strings.Contains(out, "copysse account use default") || !strings.Contains(out, "shell-init --install") {
		t.Fatalf("use work: %v\n%s", err, out)
	}
	shellBash := filepath.Join(home, ".config", "copysse", "shell.bash")
	b, _ := os.ReadFile(shellBash)
	if !strings.Contains(string(b), "function claude {") || !strings.Contains(string(b), "CLAUDE_CONFIG_DIR='"+w.Home+"'") {
		t.Fatalf("shell.bash sin la función de la activa:\n%s", b)
	}
	if a, _ := getAccount(t, "work"); !a.Active {
		t.Fatal("work no quedó activa en el registro")
	}
	writeToken(t, "work", "sk-secreto")
	if out, err = runOut(t, "account", "list"); err != nil || !strings.Contains(out, "claude (activa)") ||
		!strings.Contains(out, "ana@example.com") || !strings.Contains(out, "EMAIL") || strings.Contains(out, "sk-secreto") {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if out, err = runOut(t, "account", "use", "default"); err != nil || !strings.Contains(out, "vuelve a abrir la cuenta principal") {
		t.Fatalf("use default: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(shellBash); strings.Contains(string(b), "function claude {") {
		t.Fatalf("la función claude sigue tras volver a la principal:\n%s", b)
	}
	// Sin nombre no cambia nada.
	if out, err = runOut(t, "account", "use"); err != nil || strings.Contains(out, "a secas") {
		t.Fatalf("use sin nombre: %v\n%s", err, out)
	}
}

// account list sin -t lista también las herramientas con cuentas que se
// usan aquí (Codex con ~/.codex).
func TestAccountListAllTools(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeWithEmail())
	fakeBin(t, home, "codex", "#!/bin/sh\nexit 1\n")
	out, err := runOut(t, "account", "list")
	if err != nil || strings.Contains(out, "codex") || !strings.Contains(out, "HERRAMIENTA") {
		t.Fatalf("sin ~/.codex: %v\n%s", err, out)
	}
	mustMkdir(t, filepath.Join(home, ".codex"))
	if out, err = runOut(t, "account", "list"); err != nil || !strings.Contains(out, "codex ") {
		t.Fatalf("con ~/.codex: %v\n%s", err, out)
	}
	if out, err = runOut(t, "account", "list", "-t", "codex"); err != nil || strings.Contains(out, "claude ") {
		t.Fatalf("-t codex: %v\n%s", err, out)
	}
}

func TestAccountAddReservedAndCopyValidation(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeWithEmail())
	mustMkdir(t, filepath.Join(home, ".claude"))
	for _, c := range []struct{ args, want string }{
		{"x --command copysse", "reservado"},
		{"x --command codex", "herramienta codex"},
		{"x --copy settings,credenciales", "opciones: settings,hooks"},
		{"x -t opencode", "cuentas de opencode"},
		{"x -t vim", "herramienta desconocida \"vim\""},
	} {
		args := append([]string{"account", "add"}, append(strings.Fields(c.args), "-y")...)
		if _, err := runOut(t, args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", c.args, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude-x")); err == nil {
		t.Fatal("creó la carpeta pese al error")
	}
}

func TestUsageFromRegistry(t *testing.T) {
	out, err := runOut(t, "help")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"claude (por defecto), codex, opencode o agy", "claude: ", "CLAUDE_CONFIG_DIR", "codex: ", "CODEX_HOME"} {
		if !strings.Contains(out, w) {
			t.Errorf("ayuda sin %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "{{") {
		t.Errorf("quedaron marcadores:\n%s", out)
	}
	if h := copyHelp(); !strings.Contains(h, "claude: settings,hooks,claude-md,skills,agents,commands") ||
		!strings.Contains(h, "codex: config,agents-md") {
		t.Errorf("--copy: %s", h)
	}
}

// Ctrl+C en una entrada oculta: "cancelado" y código 130.
func TestInterruptedExit130(t *testing.T) {
	commands["test-interrumpido"] = func(*cli, context.Context, []string) error {
		return fmt.Errorf("leer el token: %w", secret.ErrInterrupted)
	}
	t.Cleanup(func() { delete(commands, "test-interrumpido") })
	var out, errOut bytes.Buffer
	if code := realMain([]string{"test-interrumpido"}, &out, &errOut); code != 130 || strings.TrimSpace(errOut.String()) != "cancelado" {
		t.Fatalf("código %d, stderr %q", code, errOut.String())
	}
}

func TestAuthUsageFromRegistry(t *testing.T) {
	out, err := runOut(t, "auth", "help")
	if err != nil || !strings.Contains(out, "claude (por defecto), codex o opencode") ||
		!strings.Contains(out, "codex y opencode solo admiten --mode creds") || strings.Contains(out, "{{") {
		t.Fatalf("%v\n%s", err, out)
	}
}

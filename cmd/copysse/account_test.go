package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// claudeLogger es un `claude` falso que anota argv y entorno y responde a
// auth status según el token recibido por entorno.
func claudeLogger(log string) string {
	return `#!/bin/sh
echo "$* DIR=${CLAUDE_CONFIG_DIR-} TOK=${CLAUDE_CODE_OAUTH_TOKEN-}" >> '` + log + `'
if [ "$1 $2" = "auth status" ]; then
  if [ -n "$CLAUDE_CODE_OAUTH_TOKEN" ]; then
    echo '{"loggedIn": true, "authMethod": "oauth_token"}'; exit 0
  fi
  echo '{"loggedIn": false, "authMethod": "none"}'; exit 1
fi
exit 0
`
}

// TestAccountCommands recorre add, list, use, shell-init y remove con un
// HOME temporal y un `claude` falso en el PATH.
func TestAccountCommands(t *testing.T) {
	home := isolate(t)
	log := filepath.Join(home, "claude.log")
	fakeBin(t, home, "claude", claudeLogger(log))

	src := filepath.Join(home, ".claude")
	mustMkdir(t, filepath.Join(src, "hooks"))
	os.WriteFile(filepath.Join(src, "settings.json"), []byte(`{"hooks":{"x":"bash \"$HOME/.claude/hooks/block-claude-coauthor.sh\""},"attribution":{}}`), 0o644)
	os.WriteFile(filepath.Join(src, "hooks", "block-claude-coauthor.sh"), []byte("#!/bin/sh\n"), 0o755)
	os.WriteFile(filepath.Join(src, ".credentials.json"), []byte("{}"), 0o600)

	out, err := runOut(t, "account", "add", "cuenta2", "--command", "claude2", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, w := range []string{"se reescriben rutas", "$HOME/.claude-cuenta2/hooks", "attribution", "shell-init --install",
		"auth token setup --account cuenta2", "/login", "--account cuenta2", "nunca se copian credenciales"} {
		if !strings.Contains(out, w) {
			t.Errorf("salida de add sin %q:\n%s", w, out)
		}
	}
	dst := filepath.Join(home, ".claude-cuenta2")
	if _, err := os.Stat(filepath.Join(dst, ".credentials.json")); err == nil {
		t.Fatal("copió credenciales")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "settings.json")); !strings.Contains(string(b), ".claude-cuenta2/hooks") {
		t.Fatalf("settings.json sin reescribir: %s", b)
	}
	shellZsh := filepath.Join(home, ".config", "copysse", "shell.zsh")
	if b, err := os.ReadFile(shellZsh); err != nil || !strings.Contains(string(b), "function claude2 {") {
		t.Fatalf("shell.zsh: %s %v", b, err)
	}

	// Comando repetido o igual a una herramienta: rechazado sin crear nada.
	for _, args := range [][]string{{"account", "add", "otra", "--command", "claude2", "-y"},
		{"account", "add", "otra", "--command", "codex", "-y"}, {"account", "add", "cuenta2", "-y"}} {
		if out, err := runOut(t, args...); err == nil {
			t.Errorf("%v: se esperaba error\n%s", args, out)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude-otra")); err == nil {
		t.Fatal("creó la carpeta pese al error")
	}

	// Token instalado para cuenta2: list lo ve por el entorno, no por argv.
	writeToken(t, "cuenta2", "sk-secreto")
	out, err = runOut(t, "account", "list")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "NOMBRE") || !strings.Contains(out, "default") || !strings.Contains(out, "sin sesión") ||
		!strings.Contains(out, "claude2") || !strings.Contains(out, "oauth_token") || strings.Contains(out, "sk-secreto") {
		t.Fatalf("list:\n%s", out)
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "auth status --json DIR="+dst+" TOK=sk-secreto") {
		t.Fatalf("entorno de claude:\n%s", b)
	}
	if out, err = runOut(t, "account", "use", "cuenta2"); err != nil || !strings.Contains(out, "claude2") ||
		!strings.Contains(out, "export CLAUDE_CONFIG_DIR=") {
		t.Fatalf("use: %v\n%s", err, out)
	}

	shellInitAndRemove(t, home, dst, src, log, shellZsh)
}

func shellInitAndRemove(t *testing.T, home, dst, src, log, shellZsh string) {
	t.Helper()
	// shell-init sin --install no toca el rc.
	out, err := runOut(t, "shell-init")
	if err != nil || !strings.Contains(out, "claude2 → "+dst) || !strings.Contains(out, "copysse shell-init --install") {
		t.Fatalf("shell-init: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".bashrc")); err == nil {
		t.Fatal("shell-init sin --install escribió el rc")
	}
	// Sin -y y sin terminal: cancelado.
	if _, err := runOut(t, "shell-init", "--install"); err == nil || !strings.Contains(err.Error(), "cancelado") {
		t.Fatalf("sin -y: %v", err)
	}
	if out, err = runOut(t, "shell-init", "--install", "-y"); err != nil || !strings.Contains(out, "Listo.") {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".bashrc")); !strings.Contains(string(b), "shell.bash") {
		t.Fatalf(".bashrc: %s", b)
	}
	if out, _ = runOut(t, "shell-init", "--install", "-y"); !strings.Contains(out, "no cambio nada") {
		t.Fatalf("segunda vez:\n%s", out)
	}

	// remove: mueve a respaldo, borra el token, quita la función.
	out, err = runOut(t, "account", "remove", "cuenta2", "--logout", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(dst); err == nil {
		t.Fatal("la carpeta sigue ahí")
	}
	if m, _ := filepath.Glob(filepath.Join(home, ".local", "state", "copysse", "backups", "*", ".claude-cuenta2", "settings.json")); len(m) != 1 {
		t.Fatalf("respaldo: %v\n%s", m, out)
	}
	if _, err := readToken("cuenta2"); err == nil {
		t.Fatal("el token sigue ahí")
	}
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "auth logout DIR="+dst) {
		t.Fatalf("logout no se ejecutó con la cuenta:\n%s", b)
	}
	if b, _ := os.ReadFile(shellZsh); strings.Contains(string(b), "claude2") {
		t.Fatal("la función sigue en shell.zsh")
	}
	if _, ok := getAccount(t, "cuenta2"); ok {
		t.Fatal("sigue registrada")
	}
	if _, err := runOut(t, "account", "remove", "default", "-y"); err == nil {
		t.Fatal("no debe quitar la principal")
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatal("tocó la cuenta principal")
	}
}

// Dentro de otra cuenta (CLAUDE_CONFIG_DIR apunta a ella), account list no
// falla: muestra la principal en ~/.claude.
func TestAccountListInsideAccount(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeLogger(filepath.Join(home, "log")))
	a := addAccount(t, "work")
	t.Setenv("CLAUDE_CONFIG_DIR", a.Home)
	out, err := runOut(t, "account", "list")
	if err != nil || !strings.Contains(out, filepath.Join(home, ".claude")+" ") || !strings.Contains(out, "work") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Herramientas sin cuentas ni credenciales: error claro.
func TestAccountUnsupportedTools(t *testing.T) {
	isolate(t)
	if _, err := runOut(t, "account", "add", "x", "-t", "opencode", "-y"); err == nil {
		t.Error("account add con opencode sin error")
	}
	if _, err := runOut(t, "account", "creds", "list", "-t", "claude"); err == nil {
		t.Error("creds con claude sin error")
	}
	if _, err := runOut(t, "account", "creds", "switch", "solo-uno"); err == nil {
		t.Error("creds switch con un argumento sin error")
	}
}

// Sin NOMBRE, account add crea la siguiente cuenta numerada (saltando los
// números cuyo comando ya está ocupado) y dice con qué comando se abre.
func TestAccountAddNumbered(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeLogger(filepath.Join(home, "claude.log")))
	addAccount(t, "trabajo") // claude-trabajo: no ocupa ningún número
	if out, err := runOut(t, "account", "add", "otra", "--command", "claude2", "--copy", "none", "-y"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := runOut(t, "account", "add", "--copy", "none", "-y")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "Cuenta 3: se abre con `claude3`") {
		t.Errorf("falta la cuenta numerada:\n%s", out)
	}
	if fi, err := os.Stat(filepath.Join(home, ".claude-3")); err != nil || !fi.IsDir() {
		t.Fatalf("carpeta de la cuenta 3: %v", err)
	}
	if acc, ok := getAccount(t, "3"); !ok || acc.Command != "claude3" {
		t.Errorf("registro: %+v %v", acc, ok)
	}
	if _, err := runOut(t, "account", "add", "a", "b", "-y"); err == nil {
		t.Error("dos nombres sin error")
	}
}

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// goodToken tiene la forma de una llave real (sk-ant-oat01- y más de 80
// caracteres); el claude falso solo acepta esta.
const goodToken = "sk-ant-oat01-good-token-AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_-AbCdEfGhIjKlMnOpQrStUvWxYz0123456789AA"

// otherToken tiene la forma correcta, pero el claude falso la rechaza.
const otherToken = "sk-ant-oat01-other-token-ZyXwVuTsRqPoNmLkJiHgFeDcBa9876543210_-ZyXwVuTsRqPoNmLkJiHgFeDcBa9876543210AA"

const testCreds = `{"claudeAiOauth":{"accessToken":"at-secreto","refreshToken":"rt-secreto","expiresAt":1790000000000,"scopes":["user:inference"]}}`

// authEnv aísla el entorno y pone en PATH un `claude` falso (con el token
// bueno responde oauth_token; con .credentials.json en su carpeta,
// claude.ai; si no, none con código 1) y un ssh falso. Deja argv, token
// recibido por entorno, carpeta y la entrada de ssh en logDir.
func authEnv(t *testing.T) (home, logDir string) {
	t.Helper()
	home = isolate(t)
	logDir = t.TempDir()
	fakeBin(t, home, "claude", `#!/bin/sh
printf '%s\n' "$@" >> "`+logDir+`/argv"
printf '%s\n' "$CLAUDE_CODE_OAUTH_TOKEN" >> "`+logDir+`/env-token"
printf '%s\n' "${CLAUDE_CONFIG_DIR-<unset>}" >> "`+logDir+`/env-config"
if [ "$CLAUDE_CODE_OAUTH_TOKEN" = "`+goodToken+`" ]; then
  echo '{"loggedIn":true,"authMethod":"oauth_token"}'; exit 0
fi
if [ -f "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/.credentials.json" ]; then
  echo '{"loggedIn":true,"authMethod":"claude.ai"}'; exit 0
fi
echo '{"loggedIn":false,"authMethod":"none"}'; exit 1
`)
	fakeBin(t, home, "ssh", `#!/bin/sh
printf '%s\n' "$@" > "`+logDir+`/ssh-argv"
cat > "`+logDir+`/ssh-stdin"
echo "remoto: ok"
`)
	return home, logDir
}

func noSecrets(t *testing.T, s string) {
	t.Helper()
	for _, sec := range []string{goodToken, "at-secreto", "rt-secreto"} {
		if strings.Contains(s, sec) {
			t.Fatalf("la salida contiene un secreto (%s):\n%s", sec, s)
		}
	}
}

func payload(t *testing.T, account, data string) []byte {
	t.Helper()
	b, err := secret.MarshalPayload(domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude,
		Mode: domain.AuthToken, Account: account, CreatedAt: time.Now(), SourceHost: "equipo\x1b[31mrojo", Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAuthTokenInstallDefault(t *testing.T) {
	home, logs := authEnv(t)
	pipeStdin(t, goodToken+"\n")
	out, err := runOut(t, "auth", "token", "install")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	noSecrets(t, out)
	// Con la llave por entorno, `claude auth status` no habla con el
	// servidor: nunca se dice "Verificado".
	if !strings.Contains(out, "Claude Code acepta el formato; no se comprobó contra el servidor") ||
		strings.Contains(out, "Verificado") || !strings.Contains(out, "--live") || !strings.Contains(out, "Siguientes pasos") {
		t.Errorf("verificación mal dicha:\n%s", out)
	}
	if got, _ := readToken(""); got != goodToken {
		t.Fatalf("token guardado: %q", got)
	}
	if a, ok := getAccount(t, "default"); !ok || a.AuthMode != domain.AuthToken || a.Command != "claude" {
		t.Fatalf("registro: %+v %v", a, ok)
	}
	sh, err := os.ReadFile(filepath.Join(home, ".config", "copysse", "shell.zsh"))
	if err != nil || !strings.Contains(string(sh), "function claude {") {
		t.Fatalf("shell.zsh: %v\n%s", err, sh)
	}
	if argv, _ := os.ReadFile(filepath.Join(logs, "argv")); strings.Contains(string(argv), goodToken) {
		t.Fatal("el token llegó por argv")
	}
	if env, _ := os.ReadFile(filepath.Join(logs, "env-token")); !strings.Contains(string(env), goodToken) {
		t.Fatal("el token no llegó por entorno")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", ".credentials.json")); err == nil {
		t.Error("no debía crear credenciales")
	}
	// La carpeta de la principal no se guarda en el registro y la
	// verificación no fija CLAUDE_CONFIG_DIR si no estaba.
	reg, _ := os.ReadFile(filepath.Join(home, ".config", "copysse", "accounts.json"))
	if strings.Contains(string(reg), filepath.Join(home, ".claude")+`"`) {
		t.Fatalf("se guardó la carpeta de la principal:\n%s", reg)
	}
	if cfg, _ := os.ReadFile(filepath.Join(logs, "env-config")); strings.Contains(string(cfg), home) {
		t.Fatalf("la verificación de la principal fijó CLAUDE_CONFIG_DIR: %q", cfg)
	}
}

func TestAuthTokenInstallWarnsAndRejects(t *testing.T) {
	authEnv(t)
	// Texto sin llave (el usuario pegó otra cosa): error claro, nada guardado.
	pipeStdin(t, "otro-formato\n")
	_, err := runOut(t, "auth", "token", "install")
	if err == nil || !strings.Contains(err.Error(), "no encontré ninguna llave") || strings.Contains(err.Error(), "otro-formato") {
		t.Fatalf("texto sin llave: %v", err)
	}
	if got, _ := readToken(""); got != "" {
		t.Fatalf("se guardó algo sin forma de llave: %q", got)
	}
	// Con forma de llave pero rechazada por Claude.
	pipeStdin(t, otherToken+"\n")
	_, err = runOut(t, "auth", "token", "install")
	if err == nil || !strings.Contains(err.Error(), "no acepta el token") || strings.Contains(err.Error(), otherToken) {
		t.Fatalf("token malo: %v", err)
	}
	pipeStdin(t, goodToken+"\n")
	if _, err = runOut(t, "auth", "token", "install", "--account", "nueva"); err == nil || !strings.Contains(err.Error(), "copysse account add") {
		t.Fatalf("cuenta inexistente: %v", err)
	}
	if _, err = runOut(t, "auth", "token", "setup"); err == nil || !strings.Contains(err.Error(), "terminal") {
		t.Fatalf("setup sin terminal: %v", err)
	}
	if _, err = runOut(t, "auth", "token", "setup", "-t", "codex"); err == nil {
		t.Fatal("setup con codex sin error")
	}
}

func TestAuthTokenAccountStatusForget(t *testing.T) {
	home, logs := authEnv(t)
	addAccount(t, "work")
	pipeStdin(t, goodToken+"\n")
	if out, err := runOut(t, "auth", "token", "install", "--account", "work"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if a, _ := getAccount(t, "work"); a.AuthMode != domain.AuthToken || a.Command != "claude-work" {
		t.Fatalf("registro: %+v", a)
	}
	if p, _ := (secret.TokenStore{}).Path(domain.ToolClaude, "work"); !strings.HasPrefix(p, filepath.Join(home, ".config", "copysse", "tokens")) {
		t.Fatalf("ruta del token: %s", p)
	}
	out, err := runOut(t, "auth", "status", "--all")
	if err != nil {
		t.Fatal(err)
	}
	noSecrets(t, out)
	if !strings.Contains(out, "work") || !strings.Contains(out, "oauth_token") {
		t.Errorf("status:\n%s", out)
	}
	if _, err := runOut(t, "auth", "status", "--all", "--account", "work"); err == nil {
		t.Error("--all y --account a la vez sin error")
	}

	// Dentro de la cuenta work: la principal no se puede usar sin --account.
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude-work"))
	if _, err := runOut(t, "auth", "status"); err == nil || !strings.Contains(err.Error(), "estás dentro de la cuenta work; usa --account work") {
		t.Fatalf("status dentro de work: %v", err)
	}
	if _, err := runOut(t, "auth", "status", "--account", "work"); err != nil {
		t.Fatal(err)
	}
	// Con un CLAUDE_CONFIG_DIR propio, la principal sí lo pasa.
	own := filepath.Join(home, "cfg-propia")
	t.Setenv("CLAUDE_CONFIG_DIR", own)
	os.Remove(filepath.Join(logs, "env-config"))
	if _, err := runOut(t, "auth", "status"); err != nil {
		t.Fatal(err)
	}
	if cfg, _ := os.ReadFile(filepath.Join(logs, "env-config")); strings.TrimSpace(string(cfg)) != own {
		t.Fatalf("CLAUDE_CONFIG_DIR propio: %q", cfg)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")

	if out, err = runOut(t, "auth", "forget", "--account", "work", "-y"); err != nil || !strings.Contains(out, "Token borrado") {
		t.Fatalf("forget: %v\n%s", err, out)
	}
	if _, err := readToken("work"); err == nil {
		t.Error("el token sigue ahí")
	}
	if a, _ := getAccount(t, "work"); a.AuthMode != domain.AuthLogin {
		t.Errorf("modo tras forget: %q", a.AuthMode)
	}
	if _, err := runOut(t, "auth", "forget", "--account", "work", "-y"); err == nil {
		t.Error("forget sin token sin error")
	}
}

// El aviso de auth status sobre el token heredado: las funciones lo quitan.
func TestAuthStatusInheritedTokenMessage(t *testing.T) {
	authEnv(t)
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "sk-heredado")
	t.Setenv("ANTHROPIC_API_KEY", "sk-clave")
	out, err := runOut(t, "auth", "status")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "la quitan") || strings.Contains(out, "sk-heredado") || strings.Contains(out, "sk-clave") ||
		!strings.Contains(out, "ANTHROPIC_API_KEY está definida") {
		t.Fatalf("aviso:\n%s", out)
	}
}

// Reemplazar un token distinto lo respalda (0600) y avisa.
func TestAuthTokenReplaceBacksUp(t *testing.T) {
	home, _ := authEnv(t)
	writeToken(t, "", "sk-ant-oat01-viejo")
	pipeStdin(t, goodToken+"\n")
	out, err := runOut(t, "auth", "token", "install")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	backups, _ := filepath.Glob(filepath.Join(home, ".local", "state", "copysse", "backups", "*", "claude-default.token"))
	if len(backups) != 1 || !strings.Contains(out, "ya tenía otro token") {
		t.Fatalf("respaldos %v\n%s", backups, out)
	}
	b, _ := os.ReadFile(backups[0])
	fi, _ := os.Stat(backups[0])
	if strings.TrimSpace(string(b)) != "sk-ant-oat01-viejo" || fi.Mode().Perm() != 0o600 {
		t.Fatalf("respaldo: %q %v", b, fi.Mode())
	}
	pipeStdin(t, goodToken+"\n")
	if out, err = runOut(t, "auth", "token", "install"); err != nil || strings.Contains(out, "ya tenía otro token") {
		t.Fatalf("mismo token: %v\n%s", err, out)
	}
}

func TestAuthRevokeHelpAndUsage(t *testing.T) {
	home, _ := authEnv(t)
	// La carpeta personal de la prueba puede llevar «claude» en su ruta.
	other := func(out string) bool { return strings.Contains(strings.ReplaceAll(out, home, "~"), "claude") }
	out, err := runOut(t, "auth", "revoke-help")
	if err != nil || !strings.Contains(out, "NO está documentado") || !strings.Contains(out, "claude auth logout") {
		t.Errorf("revoke-help: %v\n%s", err, out)
	}
	// -t elige la guía de cada herramienta (antes se ignoraba).
	out, err = runOut(t, "auth", "revoke-help", "-t", "codex")
	if err != nil || !strings.Contains(out, "codex logout") || other(out) {
		t.Errorf("revoke-help -t codex: %v\n%s", err, out)
	}
	out, err = runOut(t, "auth", "revoke-help", "--tool", "opencode")
	if err != nil || !strings.Contains(out, "opencode auth logout") || other(out) {
		t.Errorf("revoke-help -t opencode: %v\n%s", err, out)
	}
	if _, err = runOut(t, "auth", "revoke-help", "-t", "agy"); err == nil {
		t.Error("revoke-help -t agy debería decir que no está soportado")
	}
	out, _ = runOut(t, "auth")
	if strings.Contains(out, "receive") || !strings.Contains(out, "auth token setup") {
		t.Errorf("ayuda:\n%s", out)
	}
	var b bytes.Buffer
	if err := run([]string{"auth", "help"}, &b); err != nil || b.String() != out {
		t.Errorf("auth help: %v", err)
	}
}

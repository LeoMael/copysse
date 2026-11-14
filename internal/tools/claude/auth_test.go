package claude

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
)

const sampleCreds = `{"claudeAiOauth":{"accessToken":"at-123","refreshToken":"rt-456","expiresAt":1790000000000,"scopes":["user:inference"]}}`

// fakeClaude instala en PATH un `claude` falso que deja constancia de su
// argv y de su entorno, y responde según el caso:
//   - token "good-token"           → oauth_token, código 0
//   - $CLAUDE_CONFIG_DIR con creds → claude.ai, código 0
//   - FAKE_CLAUDE_MODE=crash       → código 3 y basura en stderr con el token
//   - si no                        → none, código 1
func fakeClaude(t testing.TB) (logDir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el claude falso es un script de shell")
	}
	bin := t.TempDir()
	logDir = t.TempDir()
	script := `#!/bin/sh
printf '%s\n' "$@" > "` + logDir + `/argv"
printf '%s' "$CLAUDE_CODE_OAUTH_TOKEN" > "` + logDir + `/env-token"
printf '%s' "${CLAUDE_CONFIG_DIR-unset}" > "` + logDir + `/env-config"
printf '%s' "$ANTHROPIC_API_KEY" > "` + logDir + `/env-apikey"
if [ "$FAKE_CLAUDE_MODE" = crash ]; then
  echo "boom $CLAUDE_CODE_OAUTH_TOKEN" >&2
  exit 3
fi
if [ "$CLAUDE_CODE_OAUTH_TOKEN" = good-token ] || [ "$CLAUDE_CODE_OAUTH_TOKEN" = "` + fakeTok + `" ]; then
  printf '{"loggedIn":true,"authMethod":"oauth_token"}\n'
  exit 0
fi
if [ -f "$CLAUDE_CONFIG_DIR/.credentials.json" ]; then
  printf '{"loggedIn":true,"authMethod":"claude.ai","email":"ana@example.com"}\n'
  exit 0
fi
printf '{"loggedIn":false,"authMethod":"none"}\n'
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_CLAUDE_MODE", "")
	return logDir
}

func readLog(t *testing.T, dir, name string) string {
	t.Helper()
	return read(t, filepath.Join(dir, name))
}

func TestVerifyTokenOnlyByEnv(t *testing.T) {
	isolate(t)
	logs := fakeClaude(t)
	tool, cfg := newTestTool(t, nil), t.TempDir()
	m, ok, err := tool.verify(context.Background(), cfg, "good-token")
	if err != nil || !ok || m != MethodOAuthToken {
		t.Fatalf("verify = %q %v %v", m, ok, err)
	}
	if argv := readLog(t, logs, "argv"); argv != "auth\nstatus\n--json\n" {
		t.Errorf("argv inesperado: %q", argv)
	}
	if readLog(t, logs, "env-token") != "good-token" || readLog(t, logs, "env-config") != cfg {
		t.Error("el token o la carpeta no llegaron por entorno")
	}
}

func TestVerifyStripsInheritedSecrets(t *testing.T) {
	isolate(t)
	logs := fakeClaude(t)
	t.Setenv(EnvToken, "good-token")
	t.Setenv(EnvConfigDir, "/no/existe")
	t.Setenv("ANTHROPIC_API_KEY", "clave-heredada")
	cfg := t.TempDir()
	m, ok, err := newTestTool(t, nil).verify(context.Background(), cfg, "")
	if err != nil || ok || m != MethodNone {
		t.Fatalf("verify = %q %v %v", m, ok, err)
	}
	if readLog(t, logs, "env-token") != "" || readLog(t, logs, "env-config") != cfg || readLog(t, logs, "env-apikey") != "" {
		t.Error("se heredaron secretos o CLAUDE_CONFIG_DIR")
	}
	if got := envOverrideVars(); len(got) != 1 || got[0] != "ANTHROPIC_API_KEY" {
		t.Errorf("envOverrideVars = %v", got)
	}
	if ws := newTestTool(t, nil).EnvOverrides(); len(ws) != 1 || !strings.Contains(ws[0].Text, "ANTHROPIC_API_KEY está definida") {
		t.Errorf("EnvOverrides = %v", ws)
	}
}

func TestVerifyErrorsRedactToken(t *testing.T) {
	isolate(t)
	fakeClaude(t)
	t.Setenv("FAKE_CLAUDE_MODE", "crash")
	_, _, err := newTestTool(t, nil).verify(context.Background(), t.TempDir(), "bad-token-xyz")
	if err == nil || strings.Contains(err.Error(), "bad-token-xyz") {
		t.Fatalf("crash: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, _, err := newTestTool(t, nil).verify(context.Background(), t.TempDir(), ""); err == nil || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("sin claude: %v", err)
	}
}

// La principal nunca fija CLAUDE_CONFIG_DIR si no estaba definida, y solo
// usa el token guardado en modo token; las registradas siempre.
func TestStatusAccountEnv(t *testing.T) {
	base := isolate(t)
	logs := fakeClaude(t)
	t.Setenv(EnvConfigDir, "")
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	def := account(filepath.Join(base, "home", ".claude"))
	_ = tokens.SetToken(ctx, domain.ToolClaude, "default", "good-token")
	st, err := tool.Status(ctx, def)
	if err != nil || !st.Verified || st.LoggedIn || !st.HasToken {
		t.Fatalf("principal sin modo token: %+v %v", st, err)
	}
	if readLog(t, logs, "env-config") != "unset" || readLog(t, logs, "env-token") != "" {
		t.Error("la principal no debe fijar CLAUDE_CONFIG_DIR ni usar el token fuera del modo token")
	}
	def.AuthMode = domain.AuthToken
	if st, err = tool.Status(ctx, def); err != nil || !st.LoggedIn || st.Method != MethodOAuthToken {
		t.Fatalf("principal en modo token: %+v %v", st, err)
	}
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "good-token")
	if st, err = tool.Status(ctx, w); err != nil || !st.LoggedIn || readLog(t, logs, "env-config") != w.Home {
		t.Fatalf("registrada: %+v %v", st, err)
	}
	t.Setenv("PATH", t.TempDir())
	if st, err = tool.Status(ctx, w); err == nil || st.Verified || !st.HasToken {
		t.Fatalf("sin claude: %+v %v", st, err)
	}
}

func TestTokenExportImport(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	if _, _, err := tool.Export(ctx, w, domain.AuthToken); err == nil || !strings.Contains(err.Error(), "--account w") {
		t.Fatalf("sin token: %v", err)
	}
	// Una llave sin la forma correcta no se instala (ni se toca nada).
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken, Account: "w", Data: "good-token"}
	if res, err := tool.Import(ctx, w, p); err == nil || res != nil || !strings.Contains(err.Error(), "no la instalo") {
		t.Fatalf("llave mal formada: %+v %v", res, err)
	}
	if has, _ := tokens.HasToken(ctx, domain.ToolClaude, "w"); has {
		t.Fatal("se guardó una llave mal formada")
	}
	p.Data = fakeTok
	res, err := tool.Import(ctx, w, p)
	if err != nil || res.Mode != domain.AuthToken || res.Backup != "" || len(res.Warnings) != 0 {
		t.Fatalf("importar: %+v %v", res, err)
	}
	got, warns, err := tool.Export(ctx, w, domain.AuthToken)
	if err != nil || len(warns) != 0 || got.Data != fakeTok || got.Account != "w" || got.SourceHost != "" || got.Validate() != nil {
		t.Fatalf("exportar: %v %v", got, err)
	}
	// Otra llave bien formada: se respalda la anterior (0600) y Claude la
	// rechaza → error.
	p.Data = "sk-ant-oat01-" + strings.Repeat("Z", 90)
	res, err = tool.Import(ctx, w, p)
	if err == nil || !strings.Contains(err.Error(), "no acepta el token") || res == nil || res.Backup == "" {
		t.Fatalf("token rechazado: %+v %v", res, err)
	}
	if b := read(t, res.Backup); b != fakeTok+"\n" {
		t.Errorf("respaldo del token = %q", b)
	}
	if fi, _ := os.Stat(res.Backup); fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos del respaldo: %o", fi.Mode().Perm())
	}
	// Una llave guardada mal formada (de antes) no se exporta.
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "347 caracteres de otra cosa\nsegunda línea")
	if _, _, err := tool.Export(ctx, w, domain.AuthToken); err == nil || !strings.Contains(err.Error(), "no la exporto") ||
		strings.Contains(err.Error(), "otra cosa") {
		t.Fatalf("exportar llave mal formada: %v", err)
	}
}

// Solo claudeAiOauth sale del equipo, y al importar se fusiona conservando
// las demás claves del destino (mcpOAuth). Cada escritura deja su respaldo.
func TestCredsOnlyOAuthAndMerge(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tool, ctx := newTestTool(t, nil), context.Background()
	src := account(filepath.Join(base, "home", ".claude"))
	full := `{"claudeAiOauth":{"accessToken":"at-1","refreshToken":"rt-1"},"mcpOAuth":{"srv":"secreto-mcp-origen"}}`
	write(t, credentialsPath(src.Home), full)
	exp, warns, err := tool.Export(ctx, src, domain.AuthCreds)
	if err != nil || len(warns) != 1 || warns[0].Code != domain.WarnCredsShared || strings.Contains(exp.Data, "mcpOAuth") || !strings.Contains(exp.Data, "at-1") {
		t.Fatalf("exportado: %v %v", exp, err)
	}
	dst := domain.Account{Tool: domain.ToolClaude, Name: "d", Home: filepath.Join(base, "home", ".claude-d")}
	write(t, credentialsPath(dst.Home), `{"claudeAiOauth":{"accessToken":"viejo","refreshToken":"rv"},"mcpOAuth":{"srv":"destino"}}`)
	payload := exp
	payload.Data = full // una carga antigua con más claves: solo se usa claudeAiOauth
	res, err := tool.Import(ctx, dst, payload)
	if err != nil || res.Backup == "" || len(res.Written) != 1 || res.Written[0] != credentialsPath(dst.Home) {
		t.Fatalf("importar: %+v %v", res, err)
	}
	var got map[string]map[string]string
	cur := read(t, credentialsPath(dst.Home))
	if err := json.Unmarshal([]byte(cur), &got); err != nil {
		t.Fatal(err)
	}
	if got["claudeAiOauth"]["accessToken"] != "at-1" || got["mcpOAuth"]["srv"] != "destino" || len(got) != 2 {
		t.Fatalf("fusión: %s", cur)
	}
	if fi, _ := os.Stat(credentialsPath(dst.Home)); fi.Mode().Perm() != 0o600 {
		t.Errorf("permisos: %o", fi.Mode().Perm())
	}
	res2, err := tool.Import(ctx, dst, exp)
	if err != nil || res2.Backup == "" || res2.Backup == res.Backup || !strings.Contains(read(t, res.Backup), "viejo") {
		t.Fatalf("segundo respaldo: %+v %v", res2, err)
	}
}

func TestCredsValidationNoSecrets(t *testing.T) {
	base := isolate(t)
	tool, ctx := newTestTool(t, nil), context.Background()
	if err := ValidateCredentials([]byte(sampleCreds)); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{``, `{}`, `{"claudeAiOauth":{}}`, `{"claudeAiOauth":{"accessToken":"secreto-at"}}`, `[1]`} {
		if err := ValidateCredentials([]byte(s)); err == nil || strings.Contains(err.Error(), "secreto-at") {
			t.Errorf("%q: %v", s, err)
		}
	}
	acc := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	p := domain.SecretPayload{Format: 1, Tool: domain.ToolClaude, Mode: domain.AuthCreds, Data: `{"x":1}`}
	if _, err := tool.Import(ctx, acc, p); err == nil || exists(acc.Home) {
		t.Fatalf("forma inválida: %v (no debe crear nada)", err)
	}
	if _, _, err := tool.Export(ctx, acc, domain.AuthCreds); err == nil {
		t.Fatal("sin credenciales: se esperaba error")
	}
	if g := tool.LoginGuide(acc); !strings.Contains(g, "--account w") || !strings.Contains(g, "/login") {
		t.Errorf("LoginGuide: %s", g)
	}
}

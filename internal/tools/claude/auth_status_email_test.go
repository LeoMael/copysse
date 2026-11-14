package claude

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/domain"
)

// fakeTokenClaude es un `claude` que imita a Claude Code con un token de
// solo inferencia: con CLAUDE_CODE_OAUTH_TOKEN da oauth_token sin email y,
// como en la realidad, sin storedClaudeAiLogin (FAKE_STORED_FIELD lo añade
// con ese valor, aunque mienta); sin él, la sesión de claude.ai guardada con
// su email o, con FAKE_PLAIN, otro método (apiKeyHelper) con email. Anota
// cada llamada (token, carpeta y ANTHROPIC_API_KEY) en calls.
func fakeTokenClaude(t *testing.T) (calls string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("el claude falso es un script de shell")
	}
	bin, logDir := t.TempDir(), t.TempDir()
	calls = filepath.Join(logDir, "calls")
	script := `#!/bin/sh
printf 'token=%s config=%s apikey=%s\n' "$CLAUDE_CODE_OAUTH_TOKEN" "${CLAUDE_CONFIG_DIR-unset}" "$ANTHROPIC_API_KEY" >> "` + calls + `"
if [ -n "$CLAUDE_CODE_OAUTH_TOKEN" ]; then
  extra=""
  [ -n "$FAKE_STORED_FIELD" ] && extra=",\"storedClaudeAiLogin\":$FAKE_STORED_FIELD"
  printf '{"loggedIn":true,"authMethod":"oauth_token","email":"","configDirectory":"x"%s}\n' "$extra"
  exit 0
fi
if [ -n "$FAKE_PLAIN" ]; then
  printf '{"loggedIn":true,"authMethod":"api_key_helper","email":"otro@example.com"}\n'
  exit 0
fi
if [ -f "$CLAUDE_CONFIG_DIR/.credentials.json" ]; then
  printf '{"loggedIn":true,"authMethod":"claude.ai","email":"%s","storedClaudeAiLogin":true}\n' "$FAKE_EMAIL"
  exit 0
fi
printf '{"loggedIn":false,"authMethod":"none"}\n'
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_EMAIL", "ana@example.com")
	t.Setenv("FAKE_STORED_FIELD", "")
	t.Setenv("FAKE_PLAIN", "")
	return calls
}

// Con token el estado no da email; se toma el de la sesión de claude.ai
// guardada en la misma carpeta, consultada sin el token ni ANTHROPIC_*.
func TestStatusTokenFallsBackToStoredLogin(t *testing.T) {
	base := isolate(t)
	calls := fakeTokenClaude(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	write(t, filepath.Join(w.Home, CredentialsFile), sampleCreds)
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "tok-secreto")
	t.Setenv("ANTHROPIC_API_KEY", "clave-que-no-debe-llegar")
	st, err := tool.Status(ctx, w)
	if err != nil || !st.LoggedIn || st.Method != MethodOAuthToken || !st.ViaToken ||
		st.Email != "ana@example.com" || st.EmailSource != domain.EmailFromStored {
		t.Fatalf("Status = %+v %v", st, err)
	}
	want := "token=tok-secreto config=" + w.Home + " apikey=\ntoken= config=" + w.Home + " apikey=\n"
	if got := read(t, calls); got != want {
		t.Fatalf("llamadas:\n%s\nquería:\n%s", got, want)
	}
	// No depende de storedClaudeAiLogin, ni aunque diga false.
	for _, field := range []string{"false", "true"} {
		t.Setenv("FAKE_STORED_FIELD", field)
		if st, err = tool.Status(ctx, w); err != nil || st.Email != "ana@example.com" || st.EmailSource != domain.EmailFromStored {
			t.Fatalf("storedClaudeAiLogin=%s: %+v %v", field, st, err)
		}
	}
}

// Sin sesión de claude.ai en la carpeta, o si allí la sesión es de otro
// método, el email queda vacío; sin token, el email es el del estado y no
// hay segunda consulta.
func TestStatusTokenWithoutStoredLogin(t *testing.T) {
	base := isolate(t)
	calls := fakeTokenClaude(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	mkdir(t, w.Home)
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "tok-secreto")
	st, err := tool.Status(ctx, w)
	if err != nil || !st.LoggedIn || !st.ViaToken || st.Email != "" || st.EmailSource != domain.EmailNone {
		t.Fatalf("Status = %+v %v", st, err)
	}
	t.Setenv("FAKE_PLAIN", "1")
	if st, err = tool.Status(ctx, w); err != nil || st.Email != "" || st.EmailSource != domain.EmailNone {
		t.Fatalf("otro método sin token: %+v %v", st, err)
	}
	t.Setenv("FAKE_PLAIN", "")
	if err := os.Remove(calls); err != nil {
		t.Fatal(err)
	}
	def := account(filepath.Join(base, "home", ".claude"))
	write(t, filepath.Join(def.Home, CredentialsFile), sampleCreds)
	t.Setenv(EnvConfigDir, def.Home) // el script mira la carpeta de esta variable
	st, err = tool.Status(ctx, def)
	if err != nil || !st.LoggedIn || st.ViaToken || st.Email != "ana@example.com" || st.EmailSource != domain.EmailFromStatus {
		t.Fatalf("principal sin token: %+v %v", st, err)
	}
	if n := strings.Count(read(t, calls), "\n"); n != 1 {
		t.Fatalf("%d llamadas sin token, quería 1", n)
	}
}

// El email de la sesión guardada nunca lleva el token.
func TestStatusStoredEmailRedacted(t *testing.T) {
	base := isolate(t)
	fakeTokenClaude(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	write(t, filepath.Join(w.Home, CredentialsFile), sampleCreds)
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "tok-secreto")
	t.Setenv("FAKE_EMAIL", "tok-secreto@x.y")
	st, err := tool.Status(ctx, w)
	if err != nil || strings.Contains(st.Email, "tok-secreto") {
		t.Fatalf("Status = %+v %v", st, err)
	}
}

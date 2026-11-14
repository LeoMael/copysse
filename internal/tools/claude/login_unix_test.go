//go:build !windows

package claude

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeLoginClaude escribe un `claude` falso (nunca el real): `auth login`
// muestra la URL, pide el código y, si es el bueno, crea
// .credentials.json en CLAUDE_CONFIG_DIR; `auth status` dice claude.ai con
// esas credenciales. Anota el entorno en logs.
func fakeLoginClaude(t *testing.T, logs string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
dir="${CLAUDE_CONFIG_DIR:-$HOME/.claude}"
if [ "$1 $2" = "auth login" ]; then
  printf '%s|%s|%s' "${CLAUDE_CONFIG_DIR-unset}" "${CLAUDE_CODE_OAUTH_TOKEN-unset}" "$(pwd)" > "` + logs + `/login-env"
  ` + fakeSetupPrompt + `
  read code
  [ "$code" = "CODIGO-LOGIN" ] || { echo "OAuth error: Invalid code"; exit 1; }
  mkdir -p "$dir" && echo '{}' > "$dir/.credentials.json"
  echo "Login successful."
  exit 0
fi
if [ "$1 $2" = "auth status" ]; then
  if [ -f "$dir/.credentials.json" ]; then
    echo '{"loggedIn":true,"authMethod":"claude.ai","email":"ana@example.com"}'; exit 0
  fi
  echo '{"loggedIn":false,"authMethod":"none"}'; exit 1
fi
exit 9
`
	if err := os.WriteFile(p, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoginAuto(t *testing.T) {
	logs := t.TempDir()
	tool := autoTool(t, fakeLoginClaude(t, logs))
	t.Setenv(EnvToken, "heredado-no-debe-llegar")
	home := filepath.Join(t.TempDir(), ".claude-2")
	acc := domain.Account{Tool: domain.ToolClaude, Name: "2", Home: home, Command: "claude2"}
	ui := &fakeFlowUI{code: "CODIGO-LOGIN"}
	email, err := tool.LoginAuto(context.Background(), acc, ui)
	if err != nil || email != "ana@example.com" {
		t.Fatalf("LoginAuto = %q, %v\n%s", email, err, ui.shown())
	}
	env := read(t, filepath.Join(logs, "login-env"))
	if !strings.HasPrefix(env, home+"|unset|") {
		t.Errorf("entorno de auth login = %q", env)
	}
	if len(ui.urls) != 1 || len(ui.prompts) != 1 || strings.Contains(ui.shown(), "CODIGO-LOGIN") {
		t.Errorf("UI: %q %q", ui.urls, ui.prompts)
	}
}

func TestLoginAutoFails(t *testing.T) {
	logs := t.TempDir()
	tool := autoTool(t, fakeLoginClaude(t, logs))
	acc := domain.Account{Tool: domain.ToolClaude, Name: "2", Home: filepath.Join(t.TempDir(), ".claude-2"), Command: "claude2"}
	_, err := tool.LoginAuto(context.Background(), acc, &fakeFlowUI{code: "MALO"})
	if !errors.Is(err, app.ErrFallback) || strings.Contains(err.Error(), "Invalid code") || !strings.Contains(err.Error(), "/login") {
		t.Fatalf("código malo: %v", err)
	}
	// Termina bien pero sin sesión: no es un éxito.
	ok := filepath.Join(t.TempDir(), "claude")
	script := "#!/bin/sh\n[ \"$1 $2\" = \"auth login\" ] && exit 0\necho '{\"loggedIn\":false,\"authMethod\":\"none\"}'; exit 1\n"
	if err := os.WriteFile(ok, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	tool.opt.Bin = ok
	if _, err := tool.LoginAuto(context.Background(), acc, &fakeFlowUI{}); !errors.Is(err, app.ErrFallback) ||
		!strings.Contains(err.Error(), "no quedó con sesión") {
		t.Fatalf("sin sesión: %v", err)
	}
}

// fakeLiveClaude imita `claude -p`: con la llave buena responde JSON de
// éxito; con otra, un error de autenticación. Anota argv, entorno y carpeta.
func fakeLiveClaude(t *testing.T, logs string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
printf '%s\n' "$@" > "` + logs + `/argv"
printf '%s|%s|%s' "${CLAUDE_CONFIG_DIR-unset}" "$CLAUDE_CODE_OAUTH_TOKEN" "$(pwd)" > "` + logs + `/env"
if [ "$CLAUDE_CODE_OAUTH_TOKEN" = "` + fakeTok + `" ]; then
  echo '{"type":"result","subtype":"success","is_error":false,"result":"OK secreto-de-respuesta"}'; exit 0
fi
echo '{"type":"result","subtype":"success","is_error":true,"result":"Invalid API key · Please run /login"}'; exit 1
`
	if err := os.WriteFile(p, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProbeLive(t *testing.T) {
	logs := t.TempDir()
	base := isolate(t)
	tokens := newTokens()
	tool := newTestTool(t, tokens)
	tool.opt.Bin = fakeLiveClaude(t, logs)
	ctx := context.Background()
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", fakeTok)
	p, err := tool.ProbeLive(ctx, w)
	if err != nil || p.Outcome != app.LiveOK {
		t.Fatalf("ProbeLive = %+v, %v", p, err)
	}
	argv := read(t, filepath.Join(logs, "argv"))
	for _, a := range []string{"-p", "--max-turns", "--no-session-persistence"} {
		if !strings.Contains(argv, a+"\n") {
			t.Errorf("falta %s en argv:\n%s", a, argv)
		}
	}
	if strings.Contains(argv, fakeTok) {
		t.Error("la llave llegó por argv")
	}
	if env := read(t, filepath.Join(logs, "env")); !strings.HasPrefix(env, w.Home+"|"+fakeTok+"|") ||
		!strings.HasSuffix(env, filepath.Clean(os.TempDir())) && !strings.Contains(env, "|/") {
		t.Errorf("entorno = %q", env)
	}
	_ = tokens.SetToken(ctx, domain.ToolClaude, "w", "sk-ant-oat01-"+strings.Repeat("Z", 90))
	if p, err = tool.ProbeLive(ctx, w); err != nil || p.Outcome != app.LiveRejected {
		t.Fatalf("llave rechazada: %+v, %v", p, err)
	}
	tool.opt.Bin = "copysse-claude-no-existe"
	if _, err := tool.ProbeLive(ctx, w); err == nil || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("sin claude: %v", err)
	}
}

func TestLiveOutcome(t *testing.T) {
	tests := []struct {
		code           int
		stdout, stderr string
		want           app.LiveOutcome
	}{
		{0, `{"is_error":false}`, "", app.LiveOK},
		{0, `{"is_error":true,"subtype":"error_max_turns"}`, "", app.LiveOK},
		{1, `{"is_error":true,"result":"OAuth token has expired"}`, "", app.LiveRejected},
		{1, "", "API Error: 401 Unauthorized", app.LiveRejected},
		{1, "", "API Error: 529 Overloaded", app.LiveUnknown},
		{0, "no es json", "", app.LiveUnknown},
	}
	for _, tt := range tests {
		if got := liveOutcome(tt.code, []byte(tt.stdout), []byte(tt.stderr)); got.Outcome != tt.want {
			t.Errorf("liveOutcome(%d, %q, %q) = %v; quiero %v", tt.code, tt.stdout, tt.stderr, got.Outcome, tt.want)
		}
	}
}

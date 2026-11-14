package claude

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

func TestToolPorts(t *testing.T) {
	base := isolate(t)
	tool := newTestTool(t, nil)
	if tool.TokenEnvVar() != EnvToken {
		t.Errorf("TokenEnvVar = %q", tool.TokenEnvVar())
	}
	acc := domain.Account{Name: "x", Home: filepath.Join(base, "h")}
	if got := tool.SecretFiles(acc); len(got) != 1 || got[0] != filepath.Join(base, "h", CredentialsFile) {
		t.Errorf("SecretFiles = %v", got)
	}
	if got := tool.SecretFiles(domain.Account{}); got != nil {
		t.Errorf("SecretFiles sin carpeta = %v", got)
	}
	t.Setenv(EnvConfigDir, filepath.Join(base, "otra"))
	home, _ := os.UserHomeDir()
	if m, err := tool.Layout().MainHome(); err != nil || m != filepath.Join(home, ".claude") {
		t.Errorf("MainHome = %q %v (debe ignorar CLAUDE_CONFIG_DIR)", m, err)
	}
}

func TestGenerateToken(t *testing.T) {
	isolate(t)
	tool := newTestTool(t, nil)
	var got []string
	tool.interactive = func(_ context.Context, c sys.Cmd) error {
		got = append([]string{c.Bin}, c.Args...)
		return nil
	}
	if err := tool.GenerateToken(context.Background(), domain.Account{}); err != nil || strings.Join(got, " ") != "claude setup-token" {
		t.Fatalf("GenerateToken: %v %v", got, err)
	}
	tool.interactive = func(context.Context, sys.Cmd) error { return fmt.Errorf("claude: %w", sys.ErrNotInstalled) }
	if err := tool.GenerateToken(context.Background(), domain.Account{}); err == nil || !strings.Contains(err.Error(), "PATH") {
		t.Fatalf("sin claude: %v", err)
	}
	boom := errors.New("boom")
	tool.interactive = func(context.Context, sys.Cmd) error { return boom }
	if err := tool.GenerateToken(context.Background(), domain.Account{}); !errors.Is(err, boom) {
		t.Fatalf("fallo: %v", err)
	}
}

func TestToolTexts(t *testing.T) {
	tool := newTestTool(t, nil)
	intro := tool.TokenSetupIntro(domain.Account{Name: "w", Home: "/h"})
	if !strings.Contains(intro, "Requiere plan Pro, Max") || !strings.Contains(intro, "claude setup-token") ||
		strings.Contains(intro, "/h") || strings.HasPrefix(intro, " ") {
		t.Errorf("TokenSetupIntro = %q", intro)
	}
	tool.goos = "linux"
	modes := tool.AuthModes()
	if !strings.HasPrefix(modes, "  token  recomendado") || !strings.Contains(modes, "\n  creds ") {
		t.Errorf("AuthModes = %q", modes)
	}
	main := domain.Account{Name: domain.DefaultAccount, IsDefault: true}
	if got := tool.PreferredAuthModes(main); got[0] != domain.AuthToken {
		t.Errorf("Linux: %v", got)
	}
	// En Windows la principal recomienda creds: el `claude` normal (CMD, IDE)
	// no recibe la llave. Las cuentas extra, token (sus lanzadores la leen).
	tool.goos = "windows"
	if modes := tool.AuthModes(); !strings.HasPrefix(modes, "  creds  recomendado en Windows") || !strings.Contains(modes, "\n  token ") {
		t.Errorf("AuthModes en Windows = %q", modes)
	}
	if got := tool.PreferredAuthModes(main); got[0] != domain.AuthCreds {
		t.Errorf("Windows principal: %v", got)
	}
	if got := tool.PreferredAuthModes(domain.Account{Name: "w"}); got[0] != domain.AuthToken {
		t.Errorf("Windows extra: %v", got)
	}
}

// BareStatus es el estado sin el token de copysse (el del `claude` a secas)
// y RunningSessions cuenta las sesiones vivas de la carpeta.
func TestBareStatusAndRunning(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tool := newTestTool(t, nil)
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	write(t, filepath.Join(w.Home, CredentialsFile), sampleCreds)
	st, err := tool.BareStatus(context.Background(), w)
	if err != nil || !st.Verified || !st.LoggedIn || st.Email != "ana@example.com" || st.ViaToken {
		t.Fatalf("BareStatus = %+v %v", st, err)
	}
	if n := tool.RunningSessions(w); n != 0 {
		t.Errorf("RunningSessions sin sesiones = %d", n)
	}
	write(t, filepath.Join(w.Home, "sessions", fmt.Sprintf("%d.json", os.Getpid())),
		fmt.Sprintf(`{"pid":%d,"sessionId":"s1"}`, os.Getpid()))
	if n := tool.RunningSessions(w); n != 1 {
		t.Errorf("RunningSessions = %d", n)
	}
	if n := tool.RunningSessions(domain.Account{}); n != 0 {
		t.Errorf("sin carpeta = %d", n)
	}
}

func TestStatusEmail(t *testing.T) {
	base := isolate(t)
	fakeClaude(t)
	tool := newTestTool(t, nil)
	w := domain.Account{Tool: domain.ToolClaude, Name: "w", Home: filepath.Join(base, "home", ".claude-w")}
	write(t, filepath.Join(w.Home, CredentialsFile), sampleCreds)
	st, err := tool.Status(context.Background(), w)
	if err != nil || !st.LoggedIn || st.Email != "ana@example.com" {
		t.Fatalf("Status = %+v %v", st, err)
	}
}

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
		strings.Contains(intro, "/h") || strings.HasPrefix(intro, " ") ||
		!strings.HasPrefix(intro, "Se abre el navegador EN ESTE EQUIPO, una sola vez, para autorizar la llave") ||
		!strings.Contains(intro, "En el otro equipo no hará falta navegador:\nsolo importarás el archivo.") ||
		strings.Contains(strings.ToLower(intro), "inicia sesión") {
		t.Errorf("TokenSetupIntro = %q", intro)
	}
	// En todos los sistemas: Copiar mi sesión (creds, sin navegador) primero y,
	// como opciones avanzadas con navegador, la llave (token) e iniciar sesión allí.
	for _, goos := range []string{"linux", "windows"} {
		tool.goos = goos
		modes := tool.AuthModes()
		login, tok, creds := strings.Index(modes, "account login"), strings.Index(modes, "  token  Llave"),
			strings.Index(modes, "  creds  Copiar mi sesión (recomendado y por defecto)")
		if creds < 0 || tok < creds || login < tok || !strings.Contains(modes, "Sin navegador ni email en ningún equipo") ||
			!strings.Contains(modes, "Opciones avanzadas (requieren navegador)") || !strings.Contains(modes, "requiere abrir el navegador") {
			t.Errorf("AuthModes en %s = %q", goos, modes)
		}
		for _, acc := range []domain.Account{{Name: domain.DefaultAccount, IsDefault: true}, {Name: "w"}} {
			if got := tool.PreferredAuthModes(acc); got[0] != domain.AuthCreds || got[1] != domain.AuthToken {
				t.Errorf("%s %s: %v", goos, acc.Name, got)
			}
		}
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

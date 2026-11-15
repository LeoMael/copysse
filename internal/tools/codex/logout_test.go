package codex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeLogout es un `codex` falso que solo entiende `logout`: borra
// $CODEX_HOME/auth.json, dice "Not logged in" si no estaba y falla si hay un
// archivo "roto".
func fakeLogout(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "codex")
	script := `#!/bin/sh
[ "$1" = "logout" ] || exit 2
if [ -f "$CODEX_HOME/roto" ]; then echo "Error: boom" >&2; exit 3; fi
if [ -f "$CODEX_HOME/auth.json" ]; then rm "$CODEX_HOME/auth.json"; echo "Successfully logged out"; exit 0; fi
echo "Not logged in" >&2; exit 1
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestLogout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script de shell")
	}
	env(t)
	var _ app.AuthLogout = (*Tool)(nil)
	tool, home, ctx := &Tool{Bin: fakeLogout(t)}, t.TempDir(), context.Background()
	acc := account("trabajo", home)
	write(t, authPath(home), authChatGPT)
	if err := tool.Logout(ctx, acc); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := os.Stat(authPath(home)); !os.IsNotExist(err) {
		t.Error("`codex logout` no se ejecutó con CODEX_HOME de la cuenta")
	}
	if err := tool.Logout(ctx, acc); err != nil {
		t.Errorf("sin sesión no es un error: %v", err)
	}
	write(t, filepath.Join(home, "roto"), "")
	if err := tool.Logout(ctx, acc); err == nil || !strings.Contains(err.Error(), "código 3") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("fallo de codex: %v", err)
	}
	if err := tool.Logout(ctx, account("x", filepath.Join(home, "no-existe"))); !errors.Is(err, ErrNoHome) {
		t.Errorf("sin carpeta: %v", err)
	}
}

func TestRevokeGuide(t *testing.T) {
	var _ app.RevokeGuider = (*Tool)(nil)
	g := (&Tool{}).RevokeGuide(domain.Account{Tool: domain.ToolCodex, Name: "x", Home: "/h/.codex-x"})
	for _, want := range []string{"CODEX_HOME=/h/.codex-x codex logout", "Copiar mi sesión", "codex login --device-auth"} {
		if !strings.Contains(g, want) {
			t.Errorf("falta %q en:\n%s", want, g)
		}
	}
	if strings.Contains(g, "claude") {
		t.Errorf("la guía de Codex no habla de Claude:\n%s", g)
	}
}

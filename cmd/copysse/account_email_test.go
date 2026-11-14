package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/domain"
	"copysse/internal/infra/accountsrepo"
)

// claudeTokenNoEmail imita a Claude Code con un token de solo inferencia:
// con CLAUDE_CODE_OAUTH_TOKEN, oauth_token sin email ni storedClaudeAiLogin
// (como la salida real); sin él, la sesión de claude.ai guardada (si existe
// $HOME/stored) con su email.
func claudeTokenNoEmail() string {
	return `#!/bin/sh
if [ "$1 $2" = "auth status" ]; then
  stored=false
  [ -f "$HOME/stored" ] && stored=true
  if [ -n "$CLAUDE_CODE_OAUTH_TOKEN" ]; then
    echo '{"loggedIn": true, "authMethod": "oauth_token", "email": ""}'; exit 0
  fi
  if [ "$stored" = true ]; then
    echo '{"loggedIn": true, "authMethod": "claude.ai", "email": "ana@example.com", "storedClaudeAiLogin": true}'; exit 0
  fi
  echo '{"loggedIn": false, "authMethod": "none"}'; exit 1
fi
exit 0
`
}

// La principal en modo token: account list muestra el email de la sesión
// guardada y, cuando ya no está, el último conocido, con "(vía llave de
// acceso)"; el email queda en el registro.
func TestAccountListEmailViaToken(t *testing.T) {
	home := isolate(t)
	fakeBin(t, home, "claude", claudeTokenNoEmail())
	mustMkdir(t, filepath.Join(home, ".claude"))
	main := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, Command: "claude", AuthMode: domain.AuthToken}
	if err := (&accountsrepo.Repo{}).Save(context.Background(), main); err != nil {
		t.Fatal(err)
	}
	writeToken(t, domain.DefaultAccount, "sk-ant-oat01-secreto")
	if err := os.WriteFile(filepath.Join(home, "stored"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runOut(t, "account", "list")
	if err != nil || !strings.Contains(out, "ana@example.com (vía llave de acceso)") || strings.Contains(out, "secreto") {
		t.Fatalf("con la sesión guardada: %v\n%s", err, out)
	}
	if a, _ := getAccount(t, domain.DefaultAccount); a.Email != "ana@example.com" || a.AuthMode != domain.AuthToken {
		t.Fatalf("registro: %+v", a)
	}
	if err := os.Remove(filepath.Join(home, "stored")); err != nil {
		t.Fatal(err)
	}
	if out, err = runOut(t, "account", "list"); err != nil || !strings.Contains(out, "ana@example.com (vía llave de acceso)") {
		t.Fatalf("recordado: %v\n%s", err, out)
	}
}

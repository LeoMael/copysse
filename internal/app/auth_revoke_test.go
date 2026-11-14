package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// revokeTool añade RevokeGuider al fullTool.
type revokeTool struct{ *fullTool }

func (revokeTool) RevokeGuide(acc domain.Account) string { return "revocar " + acc.Name }

func TestAuthRevokeGuide(t *testing.T) {
	e := newAuthEnv()
	ctx := context.Background()
	if _, err := e.svc.RevokeGuide(ctx, Target{Tool: domain.ToolClaude}); !errors.Is(err, ErrUnsupported) {
		t.Errorf("sin RevokeGuider: %v", err)
	}
	e.svc.d.Tools = apptest.Source[Tool]{revokeTool{e.tool}}
	if g, err := e.svc.RevokeGuide(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}); err != nil || g != "revocar trabajo" {
		t.Errorf("guía = %q, %v", g, err)
	}
	if _, err := e.svc.RevokeGuide(ctx, Target{Tool: domain.ToolClaude, Account: "nadie"}); err == nil {
		t.Error("cuenta inexistente sin error")
	}
}

// La carga de una cuenta que no existe aquí: la pista de crearla sale una
// sola vez (la da el AccountResolver) y, si la herramienta no tiene cuentas
// con nombre, no se sugiere account add.
func TestImportMissingAccountHint(t *testing.T) {
	e := newAuthEnv()
	e.svc.d.Accounts = fakeResolver{err: errors.New("no hay ninguna cuenta otra (créala con copysse account add otra)")}
	e.vault.Unsealed = validPayload("otra")
	_, err := e.svc.Import(context.Background(), "f", Target{}, e.cf)
	if err == nil || strings.Count(err.Error(), "account add") != 1 || !strings.Contains(err.Error(), "--account") {
		t.Errorf("con cuentas: %v", err)
	}
	e.tool.layout = nil
	_, err = e.svc.Import(context.Background(), "f", Target{}, e.cf)
	if err == nil || strings.Contains(err.Error(), "account add") || !strings.Contains(err.Error(), "--account default") {
		t.Errorf("sin cuentas con nombre: %v", err)
	}
}

// SourceHost lo pone siempre app.Auth (Hostname), no el adaptador.
func TestExportFillsSourceHost(t *testing.T) {
	e := newAuthEnv()
	e.tool.payload = domain.SecretPayload{Data: "tok"}
	if _, err := e.svc.Export(context.Background(), Target{Tool: domain.ToolClaude}, domain.AuthToken, "x", e.cf); err != nil {
		t.Fatal(err)
	}
	if p := e.vault.Sealed["x"]; p.SourceHost != "portatil" {
		t.Errorf("SourceHost = %q", p.SourceHost)
	}
}

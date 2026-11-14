package opencode

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestAuthStatus(t *testing.T) {
	setupFake(t)
	tool := New(nil)
	st, err := tool.Status(bg, defaultAcc)
	if err != nil || !st.Verified || !st.LoggedIn || st.Method != "anthropic (key), anthropic (oauth)" ||
		!strings.Contains(st.Detail, "2 credenciales") {
		t.Fatalf("Status = %+v, %v", st, err)
	}
	t.Setenv("FAKE_EMPTY", "1")
	if st, err = tool.Status(bg, defaultAcc); err != nil || !st.Verified || st.LoggedIn {
		t.Fatalf("sin credenciales: %+v, %v", st, err)
	}
}

func TestAuthExport(t *testing.T) {
	f := setupFake(t)
	tool := New(nil)
	p, warns, err := tool.Export(bg, defaultAcc, domain.AuthCreds)
	if err != nil {
		t.Fatal(err)
	}
	if len(warns) != 2 || warns[0].Code != domain.WarnSensitive || warns[1].Code != domain.WarnCredsShared {
		t.Fatalf("avisos = %+v", warns)
	}
	if !strings.Contains(p.Data, "sk-SECRETO") || p.Tool != domain.ToolOpenCode || p.Mode != domain.AuthCreds || p.Account != "default" {
		t.Fatalf("carga = %v", p)
	}
	p.Format, p.CreatedAt = domain.SecretFormat, time.Now()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := f.lastCall(t); got != "auth export" {
		t.Fatalf("argv = %q", got)
	}
	if _, _, err := tool.Export(bg, defaultAcc, domain.AuthToken); !errors.Is(err, app.ErrUnsupported) {
		t.Fatalf("modo token: %v", err)
	}
	t.Setenv("FAKE_FAIL", "1")
	if _, _, err := tool.Export(bg, defaultAcc, domain.AuthCreds); err == nil || strings.Contains(err.Error(), "SECRETO") {
		t.Fatalf("fallo: %v", err)
	}
	t.Setenv("FAKE_EMPTY", "1")
	if _, _, err := tool.Export(bg, defaultAcc, domain.AuthCreds); !errors.Is(err, ErrNothingExported) {
		t.Fatalf("sin credenciales: %v", err)
	}
}

func TestAuthImport(t *testing.T) {
	f := setupFake(t)
	tool := New(nil)
	data := `[{"id":"cred_1","value":{"key":"sk-SECRETO"}}]`
	p := domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolOpenCode, Mode: domain.AuthCreds, Data: data}
	r, err := tool.Import(bg, defaultAcc, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Written) != 1 || len(r.Warnings) != 2 || r.Warnings[1].Code != domain.WarnPartial {
		t.Fatalf("resultado = %+v", r)
	}
	if got := f.lastCall(t); got != "auth import" {
		t.Fatalf("argv = %q (el secreto va por stdin)", got)
	}
	if got, _ := os.ReadFile(f.stdin); string(got) != data {
		t.Fatalf("stdin = %q", got)
	}
	n := len(f.calls())
	for _, bad := range []domain.SecretPayload{
		{Tool: domain.ToolOpenCode, Mode: domain.AuthCreds, Data: `{"no":"lista"} sk-SECRETO`},
		{Tool: domain.ToolOpenCode, Mode: domain.AuthToken, Data: "tok"},
		{Tool: domain.ToolClaude, Mode: domain.AuthCreds, Data: "[]"},
	} {
		_, err := tool.Import(bg, defaultAcc, bad)
		if err == nil || strings.Contains(err.Error(), "SECRETO") {
			t.Errorf("carga aceptada o error con el secreto: %v", err)
		}
	}
	if len(f.calls()) != n {
		t.Fatal("una carga no válida no debe llegar a opencode")
	}
}

func TestLoginGuide(t *testing.T) {
	g := New(nil).LoginGuide(defaultAcc)
	for _, w := range []string{"opencode auth login", "auth switch", "--mode creds"} {
		if !strings.Contains(g, w) {
			t.Errorf("la guía no menciona %q", w)
		}
	}
}

func TestSwitchAndLogout(t *testing.T) {
	f := setupFake(t)
	tool := New(nil)
	creds, err := tool.Credentials(bg, defaultAcc)
	if err != nil || len(creds) != 2 || creds[1].ID != "cred_2" || creds[1].Provider != "anthropic" {
		t.Fatalf("Credentials = %+v, %v", creds, err)
	}
	if err := tool.SwitchCredential(bg, defaultAcc, "anthropic", "Anthropic 2"); err != nil {
		t.Fatal(err)
	}
	calls := f.calls()
	if last := calls[len(calls)-1]; len(last) != 4 || last[3] != "Anthropic 2" {
		t.Fatalf("la etiqueta con espacio debe ir en un solo argumento: %q", last)
	}
	err = tool.SwitchCredential(bg, defaultAcc, "anthropic", "nope")
	if err == nil || !strings.Contains(err.Error(), "Credential not found") || strings.Contains(err.Error(), "\x1b") {
		t.Fatalf("err = %v", err)
	}
	t.Setenv("FAKE_RC", "0")
	if err := tool.LogoutCredential(bg, defaultAcc, "anthropic", "nope"); err == nil {
		t.Fatal("un logout fallido (\"Failed\" con código 0) debe dar error")
	}
	if err := tool.LogoutCredential(bg, defaultAcc, "anthropic", "cred_1"); err != nil {
		t.Fatal(err)
	}
	if got := f.lastCall(t); got != "auth logout anthropic cred_1" {
		t.Fatalf("argv = %q", got)
	}
	if err := tool.SwitchCredential(bg, defaultAcc, "anthropic", ""); err == nil {
		t.Fatal("credencial vacía aceptada (opencode abriría un selector)")
	}
	if err := tool.SwitchCredential(bg, defaultAcc, "--server", "x"); err == nil {
		t.Fatal("proveedor con '-' aceptado")
	}
}

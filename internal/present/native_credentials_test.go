package present

import (
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func hasLine(lines Lines, sub string) bool {
	for _, l := range lines {
		if strings.Contains(l.Text, sub) {
			return true
		}
	}
	return false
}

func TestAuthPreviewWarnings(t *testing.T) {
	pv := &app.AuthPreview{Action: app.AuthExportFile, Payload: app.PayloadInfo{Mode: domain.AuthToken},
		Warnings: []domain.Warning{{Text: "se omite el perfil " + evil}}}
	if out := AuthPreview(pv); !hasLine(out, "Aviso: se omite el perfil") {
		t.Errorf("sin aviso: %q", out.Strings())
	}
}

func TestNativeImportRenderers(t *testing.T) {
	pv := importPreview()
	pv.Native = &app.NativeImportPlan{}
	if out := ImportPlan(pv); !hasLine(out, "propia herramienta") {
		t.Errorf("plan nativo: %q", out.Strings())
	}
	ok := ImportResult(&app.ImportResult{Preview: pv, Native: &app.NativeImportResult{Written: []string{"s1"},
		BackupDir: "/bk", Warnings: []domain.Warning{{Text: "w"}}}}, domain.ShellSh, nil)
	if !hasLine(ok, "+ s1") || !hasLine(ok, "/bk") || !hasLine(ok, "Aviso: w") {
		t.Errorf("resultado nativo: %q", ok.Strings())
	}
	if out := ImportResult(&app.ImportResult{Preview: pv}, domain.ShellSh, errors.New("x")); !hasLine(out, "con la herramienta falló") {
		t.Errorf("fallo nativo: %q", out.Strings())
	}
}

func TestCredentialsTable(t *testing.T) {
	acc := domain.Account{Name: "trabajo"}
	if CredentialsTable(nil) != nil {
		t.Error("nil")
	}
	if out := CredentialsTable(&app.CredentialList{Account: acc}); !hasLine(out, "no tiene credenciales") {
		t.Errorf("vacía: %q", out.Strings())
	}
	out := CredentialsTable(&app.CredentialList{Account: acc, Credentials: []domain.Credential{
		{Provider: "openai", ID: "1", Label: "yo@x", Method: "oauth", Active: true}, {Provider: "anthropic", ID: "k" + evil}}})
	if len(out) != 4 || !hasLine(out, "yo@x") || !strings.HasSuffix(strings.TrimSpace(out[2].Text), "*") {
		t.Errorf("tabla: %q", out.Strings())
	}
	for _, l := range out.Strings() {
		if l != san(l) {
			t.Errorf("línea sin sanear: %q", l)
		}
	}
}

package present

import (
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// present no añade un aviso genérico de credenciales (cada adaptador da el
// suyo) y no repite avisos del mismo código WarnCredsShared ni idénticos.
func TestAuthPreviewWarningsFromAdapter(t *testing.T) {
	acc := domain.Account{Name: "trabajo", Home: "/h"}
	pv := &app.AuthPreview{Action: app.AuthExportFile, Account: acc, Dest: "f",
		Payload: app.PayloadInfo{Tool: domain.ToolCodex, Mode: domain.AuthCreds},
		Warnings: []domain.Warning{
			{Code: domain.WarnCredsShared, Text: "sesión compartida de codex"},
			{Code: domain.WarnCredsShared, Text: "otra forma de decirlo"},
			{Code: domain.WarnTokenOverride, Text: "A"}, {Code: domain.WarnTokenOverride, Text: "B"},
			{Code: domain.WarnGeneric, Text: "x"}, {Code: domain.WarnGeneric, Text: "x"},
		}}
	out := strings.Join(AuthPreview(pv).Strings(), "\n")
	if strings.Contains(out, "--mode token") || strings.Contains(out, "vía recomendada") {
		t.Errorf("aviso genérico de Claude en una carga de Codex:\n%s", out)
	}
	for want, n := range map[string]int{"sesión compartida de codex": 1, "otra forma": 0, "Aviso: A": 1, "Aviso: B": 1, "Aviso: x": 1} {
		if got := strings.Count(out, want); got != n {
			t.Errorf("%q aparece %d veces, quiero %d:\n%s", want, got, n, out)
		}
	}
}

// Concordancia: «Credenciales recibidas … (creadas …)», «Token instalado».
func TestAuthInstallGrammar(t *testing.T) {
	acc := domain.Account{Name: "w", Home: "/h"}
	creds := app.PayloadInfo{Tool: domain.ToolClaude, Mode: domain.AuthCreds, Account: "w", CreatedAt: time.Now(), SourceHost: "pc"}
	out := strings.Join(AuthPreview(&app.AuthPreview{Action: app.AuthImportFile, Account: acc, Payload: creds}).Strings(), "\n")
	if !strings.Contains(out, "Credenciales recibidas de la cuenta w en pc (creadas ") || strings.Contains(out, "Recibido") {
		t.Errorf("credenciales:\n%s", out)
	}
	tok := creds
	tok.Mode = domain.AuthToken
	out = strings.Join(AuthPreview(&app.AuthPreview{Action: app.AuthReceive, Account: acc, Payload: tok}).Strings(), "\n")
	if !strings.Contains(out, "Token recibido de la cuenta w en pc (creado ") {
		t.Errorf("token:\n%s", out)
	}
	res := AuthInstallResult(&app.AuthInstallResult{Preview: &app.AuthPreview{Account: acc},
		Result: &app.AuthImportResult{Mode: domain.AuthCreds, Warnings: []domain.Warning{
			{Code: domain.WarnCredsShared, Text: "uno"}, {Code: domain.WarnCredsShared, Text: "dos"}}}})
	out = strings.Join(res.Strings(), "\n")
	if !strings.HasPrefix(out, "Credenciales instaladas en la cuenta w.") || strings.Contains(out, "dos") {
		t.Errorf("resultado:\n%s", out)
	}
}

package present

import (
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

func kindOf(lines Lines, sub string) (Kind, bool) {
	for _, l := range lines {
		if l.Text != "" && hasLine(Lines{l}, sub) {
			return l.Kind, true
		}
	}
	return 0, false
}

func TestLineKinds(t *testing.T) {
	if Lines(nil).Strings() != nil || len(info("a", "b").Strings()) != 2 {
		t.Error("Strings")
	}
	if c := Check(KindError, "x"+evil); c.Text != "✗ x"+san(evil) || c.Kind != KindError {
		t.Errorf("Check = %+v", c)
	}
	if Check(KindOK, "a").Text != "✓ a" || Check(KindWarn, "a").Text != "! a" {
		t.Error("símbolos de Check")
	}
	pv := importPreview()
	pv.Plan.Summary.DestFromManifest = true
	plan := ImportPlan(pv)
	if k, ok := kindOf(plan, "No indicaste --cwd"); !ok || k != KindDanger {
		t.Errorf("destino del paquete: %v %v", k, ok)
	}
	tui := PreviewWith(pv, PlanOptions{NoCLIHints: true})
	if hasLine(tui, "--cwd DIR") || !hasLine(tui, "la decide el paquete") {
		t.Errorf("sin pistas de la CLI: %q", tui.Strings())
	}
	// Ya preguntado y aceptado (ConfirmDestCwd): el plan no lo repite, salvo
	// con -y, que no muestra las preguntas.
	pv.DestConfirmed = true
	if hasLine(ImportPlan(pv), "decide el paquete") || !hasLine(PreviewWith(pv, PlanOptions{AssumeYes: true}), "No indicaste --cwd") {
		t.Errorf("destino ya confirmado: %q", ImportPlan(pv).Strings())
	}
	if k, _ := kindOf(ImportResult(&app.ImportResult{Preview: pv, Install: &fsplan.Result{}}, domain.ShellSh, nil), "Importado."); k != KindOK {
		t.Error("Importado no es OK")
	}
	if k, _ := kindOf(ImportResult(nil, domain.ShellSh, errors.New("x")), "Error:"); k != KindError {
		t.Error("error no es Error")
	}
}

func TestExportOutputExists(t *testing.T) {
	pv := &app.ExportPreview{Output: "x.copysse", OutputExists: true, Plan: &app.ExportPlan{Sessions: sessions()}}
	if k, ok := kindOf(ExportPlan(pv), "ya existe"); !ok || k != KindError {
		t.Errorf("salida existente: %q", ExportPlan(pv).Strings())
	}
}

func TestAuthAndAccountRenderers(t *testing.T) {
	acc := domain.Account{Tool: domain.ToolClaude, Name: "trabajo", Home: "/h/.claude-trabajo", Command: "claude-trabajo"}
	st := domain.AuthStatus{Verified: true, LoggedIn: true, Method: "oauth_token", Warnings: []domain.Warning{{Text: "VAR definida"}}}
	rows := []app.AccountAuth{{Account: acc, Status: st}, {Account: acc, Status: st}}
	if out := AuthStatusTable(rows); len(out) != 5 || !hasLine(out, "Aviso: VAR definida") {
		t.Errorf("avisos sin repetir: %q", out.Strings())
	}
	ov := AccountsOverview([]app.OverviewRow{
		{Account: acc, HomeExists: true, Status: &st, Sessions: 3},
		{Account: acc, Sessions: -1},
		{Account: domain.Account{Name: "default", IsDefault: true}, HomeExists: true, Status: &domain.AuthStatus{Verified: true}, Sessions: 0},
		{Account: acc, HomeExists: true, Status: &domain.AuthStatus{}, StatusErr: errors.New("x"), Sessions: 0},
	})
	for _, w := range []string{"oauth_token", "sin carpeta", "sin sesión", "?"} {
		if !hasLine(ov, w) {
			t.Errorf("overview sin %q: %q", w, ov.Strings())
		}
	}
	inst := AuthInstallResult(&app.AuthInstallResult{Preview: &app.AuthPreview{Account: acc}, ShellFiles: []string{"/s.zsh"},
		Status: &st, Result: &app.AuthImportResult{Mode: domain.AuthToken}})
	if !hasLine(inst, "Verificado") || !hasLine(inst, "/s.zsh") {
		t.Errorf("instalado: %q", inst.Strings())
	}
	if out := TokenNextSteps(acc, false); !hasLine(out, "auth send HOST --account trabajo") {
		t.Errorf("pasos: %q", out.Strings())
	}
	if out := TokenNextSteps(acc, true); hasLine(out, "auth send") {
		t.Errorf("pasos en destino: %q", out.Strings())
	}
	if out := ForgetResult(&app.ForgetResult{TokenPath: "/t", ShellFiles: []string{"/s"}}); !hasLine(out, "(/t)") || ForgetResult(nil) != nil {
		t.Errorf("forget: %q", out.Strings())
	}
	if !hasLine(RemindDelete("/u/x", true), "Borrado /u/x") || !hasLine(RemindDelete("/u/x", false), "Recuerda borrar") {
		t.Error("RemindDelete")
	}
	if !hasLine(TokenSetupIntro(&app.TokenSetup{Account: acc, Intro: "ejecuta setup-token"}), "  ejecuta setup-token") ||
		TokenSetupIntro(nil) != nil || !hasLine(TokenInstallIntro(acc), "trabajo") {
		t.Error("intros")
	}
	// La llave automática dice primero que el navegador se abre AQUÍ, una vez, y
	// que el otro equipo no lo necesitará; «autoriza», nunca «inicia sesión».
	auto := TokenAutoIntro(&app.TokenSetup{Account: acc}).Strings()
	if len(auto) < 3 || !strings.HasPrefix(auto[1], "  Se abre el navegador EN ESTE EQUIPO, una sola vez, para autorizar") ||
		!hasLine(TokenAutoIntro(&app.TokenSetup{Account: acc}), "En el otro equipo no hará falta navegador") ||
		strings.Contains(strings.ToLower(strings.Join(auto, " ")), "inicia sesión") || TokenAutoIntro(nil) != nil {
		t.Errorf("TokenAutoIntro: %q", auto)
	}
	if AddAccountFailure(nil) != nil || !hasLine(AddAccountFailure(&app.AddAccountResult{Discarded: "/bk"}), "/bk") {
		t.Error("AddAccountFailure")
	}
	if !hasLine(CredentialDone("Activada", "p", "1"), "Activada p/1.") {
		t.Error("CredentialDone")
	}
}

func TestShellRenderers(t *testing.T) {
	plan := &app.RCPlan{RC: "/h/.bashrc", Line: ". x", Shell: "bash"}
	if !hasLine(RCPreview(&app.RCPreview{Plan: plan}), "Se añadirá al final de /h/.bashrc") {
		t.Error("RCPreview nuevo")
	}
	plan.Present = true
	if !hasLine(Preview(&app.RCPreview{Plan: plan}), "Se reemplazará") || RCPreview(nil) != nil {
		t.Error("RCPreview reemplazo")
	}
	res := &app.ShellInitResult{Files: []string{"/s.zsh"}, Plan: plan,
		Functions: []app.ShellFunction{{Command: "claude-x", Home: "/h/.claude-x"}}, Warnings: []domain.Warning{{Text: "tapa"}}}
	if out := ShellInit(res); !hasLine(out, "claude-x → /h/.claude-x") || !hasLine(out, "shell-init --install") || !hasLine(out, "! tapa") {
		t.Errorf("ShellInit: %q", out.Strings())
	}
	res.Install, plan.Current = true, true
	if !hasLine(ShellInit(res), "no cambio nada") {
		t.Error("ya instalado")
	}
	res.Install = false
	if !hasLine(ShellInit(res), "ya las carga") || !hasLine(ShellInit(&app.ShellInitResult{RCErr: errors.New("sin $SHELL")}), "sin $SHELL") {
		t.Error("estado del rc")
	}
	if out := RCInstalled(&app.RCPlan{RC: "/p.ps1", Shell: "pwsh"}, &app.RCResult{Backup: "/bk"}); !hasLine(out, "Set-ExecutionPolicy") || !hasLine(out, "Respaldo: /bk") {
		t.Errorf("RCInstalled: %q", out.Strings())
	}
	if RCInstalled(nil, nil) != nil || ShellInit(nil) != nil {
		t.Error("nil")
	}
}

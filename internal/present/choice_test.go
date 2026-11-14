package present

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestChoiceRenderers(t *testing.T) {
	ch := domain.Choice{ID: "x", Text: "¿Qué?\x1b[2J", Options: []domain.ChoiceOption{
		{ID: "a", Label: "Uno", Detail: "det\x07"}, {ID: "b", Label: "Dos", Recommended: true}}}
	menu := Join(ChoiceMenu(ch))
	for _, w := range []string{"  1) Uno\n", "     det", "  2) Dos (recomendada)"} {
		if !strings.Contains(menu, w) {
			t.Errorf("falta %q en:\n%s", w, menu)
		}
	}
	if strings.ContainsAny(menu, "\x1b\x07") {
		t.Errorf("menú sin sanear: %q", menu)
	}
	if p := ChoicePrompt(ch); p != "Elige una opción [1-2] (Intro = 2):" {
		t.Errorf("prompt = %q", p)
	}
	s := SanitizeChoice(ch)
	if strings.Contains(s.Text, "\x1b") || strings.Contains(s.Options[0].Detail, "\x07") || !s.Options[1].Recommended || s.Options[1].ID != "b" {
		t.Errorf("saneada = %+v", s)
	}
}

func TestFileDetectionLines(t *testing.T) {
	conv := &app.FileDetection{Kind: app.FileConversations, Manifest: &app.Manifest{Tool: "claude",
		Source: app.SourceHost{Hostname: "mac\x1b"}, Project: domain.Project{Cwd: "/r"},
		Sessions: []domain.Session{{ID: "a"}, {ID: "b"}}},
		Warnings: []domain.Warning{{Code: domain.WarnToolMissing, Text: "no sé"}}}
	got := Join(FileDetection(conv))
	for _, w := range []string{"Paquete de conversaciones de claude: 2 conversaciones.", "Proyecto: /r", "no sé"} {
		if !strings.Contains(got, w) {
			t.Errorf("falta %q en:\n%s", w, got)
		}
	}
	if strings.Contains(got, "\x1b") {
		t.Errorf("sin sanear: %q", got)
	}
	if got := Join(FileDetection(&app.FileDetection{Kind: app.FileAccount})); !strings.Contains(got, "frase de paso") {
		t.Errorf("cuenta: %s", got)
	}
	unk := FileDetection(&app.FileDetection{Kind: app.FileUnknown, Reason: "vacío"})
	if unk[0].Kind != KindWarn || !strings.Contains(unk[0].Text, "no es de copysse (vacío)") {
		t.Errorf("desconocido: %+v", unk)
	}
	if FileDetection(nil) != nil {
		t.Error("nil")
	}
}

func TestAuthNewAccountLines(t *testing.T) {
	next := domain.Account{Tool: "claude", Name: "2", Command: "claude2", Home: "/h/.claude-2"}
	added := &app.AddAccountResult{Preview: &app.AccountPreview{Account: next,
		Provision: &app.ProvisionPlan{Items: []string{"settings", "hooks"}}}}
	added.Install = nil
	pv := &app.AuthPreview{Action: app.AuthImportFile, Account: domain.Account{Name: "default", Home: "/h/.claude"},
		Payload:  app.PayloadInfo{Mode: domain.AuthToken, Account: "default", Email: "yo@x"},
		Existing: &app.ExistingLogin{Email: "otro@x"}}
	got := Join(AuthPreview(pv))
	for _, w := range []string{"Cuenta que traes: yo@x", "Destino: cuenta default", "ya tiene un inicio de sesión (otro@x)"} {
		if !strings.Contains(got, w) {
			t.Errorf("falta %q en:\n%s", w, got)
		}
	}
	pv.NewAccount, pv.Account = added.Preview, next
	if got := Join(AuthPreview(pv)); !strings.Contains(got, "Destino: cuenta nueva 2 (`claude2`, carpeta /h/.claude-2)") {
		t.Errorf("destino nuevo:\n%s", got)
	}
	r := &app.AuthInstallResult{Preview: pv, Choice: domain.OptionNew, NewAccount: added,
		Result: &app.AuthImportResult{Mode: domain.AuthToken}}
	got = Join(AuthInstallResult(r))
	for _, w := range []string{"Cuenta nueva creada: 2 (`claude2`", "Token instalado en la cuenta 2.", "Usa `claude2` para abrir esta cuenta."} {
		if !strings.Contains(got, w) {
			t.Errorf("falta %q en:\n%s", w, got)
		}
	}
	// Si falló la instalación tras crear la cuenta, se dice igual cuál se creó.
	r.Result = nil
	if got := Join(AuthInstallResult(r)); !strings.Contains(got, "Cuenta nueva creada") || strings.Contains(got, "Usa `") {
		t.Errorf("sin resultado:\n%s", got)
	}
}

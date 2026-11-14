package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func authChoice() domain.Choice {
	return domain.Choice{ID: domain.ChoiceAuthTarget, Text: "La cuenta `claude` (yo@x\x1b[31m) ya tiene sesión.",
		Options: []domain.ChoiceOption{
			{ID: domain.OptionNew, Label: "Agregar como cuenta nueva", Detail: "crea claude2", Recommended: true},
			{ID: domain.OptionReplace, Label: "Reemplazar la de `claude`"},
			{ID: domain.OptionCancel, Label: "Cancelar"}}}
}

// chooseImport hace que la importación de cuenta pregunte authChoice y
// devuelva la opción elegida en Choice.
func chooseImport(h *harness) {
	h.auth.imp = func(ctx context.Context, c app.Confirmer) (*app.AuthInstallResult, error) {
		id, err := c.(app.Chooser).Choose(ctx, authChoice())
		if err != nil {
			return nil, err
		}
		if id == domain.OptionCancel {
			return nil, app.ErrCanceled
		}
		acc := domain.Account{Tool: "claude", Name: "2", Command: "claude2", Home: "/h/.claude-2"}
		return &app.AuthInstallResult{Choice: id, Preview: &app.AuthPreview{Account: acc},
			NewAccount: &app.AddAccountResult{Preview: &app.AccountPreview{Account: acc}},
			Result:     &app.AuthImportResult{Mode: domain.AuthToken}}, nil
	}
}

// op:choose llega con los textos saneados; Choose valida la opción y la
// operación sigue (aquí, con la pregunta de borrar el archivo).
func TestAuthImportChooseFlow(t *testing.T) {
	h := newHarness(t)
	chooseImport(h)
	id, err := h.api.StartAuthImport("/a.copysse-auth", "", "", "frase de paso")
	if err != nil {
		t.Fatal(err)
	}
	ev := h.ev.next(t, EventChoose).payload.(ChooseEvent)
	if ev.OpID != id || ev.ChooseID == "" || len(ev.Options) != 3 || !ev.Options[0].Recommended ||
		ev.Options[1].ID != domain.OptionReplace || strings.Contains(ev.Question.Text, "\x1b") || ev.Question.Kind != "info" {
		t.Fatalf("op:choose = %+v", ev)
	}
	if js := jsonOf(t, ev); !strings.Contains(js, `"chooseId"`) || !strings.Contains(js, `"recommended":true`) {
		t.Errorf("JSON = %s", js)
	}
	if err := h.api.Choose(id, ev.ChooseID, "otra"); err == nil {
		t.Error("opción inexistente sin error")
	}
	if err := h.api.Choose(id, "ch-99", domain.OptionNew); err == nil {
		t.Error("elección inexistente sin error")
	}
	if err := h.api.Choose("op-99", ev.ChooseID, domain.OptionNew); err == nil {
		t.Error("operación inexistente sin error")
	}
	if err := h.api.Choose(id, ev.ChooseID, domain.OptionNew); err != nil {
		t.Fatal(err)
	}
	if err := h.api.Choose(id, ev.ChooseID, domain.OptionNew); err == nil {
		t.Error("contestar dos veces sin error")
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	_ = h.api.Answer(id, q.ConfirmID, false)
	js := jsonOf(t, h.ev.next(t, EventDone).payload)
	if !strings.Contains(js, "Usa `claude2`") || !strings.Contains(js, "Cuenta nueva creada") {
		t.Errorf("op:done = %s", js)
	}
	h.ev.none(t)
}

// Sin respuesta no se elige nada: Cancel termina con op:error canceled, y
// elegir "Cancelar" también.
func TestAuthImportChooseCancel(t *testing.T) {
	h := newHarness(t)
	chooseImport(h)
	id, _ := h.api.StartAuthImport("/a.copysse-auth", "", "", "frase de paso")
	h.ev.next(t, EventChoose)
	if err := h.api.Cancel(id); err != nil {
		t.Fatal(err)
	}
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
		t.Fatalf("error: %+v", e)
	}
	h.ev.none(t)

	h = newHarness(t)
	chooseImport(h)
	id, _ = h.api.StartAuthImport("/a.copysse-auth", "", "", "frase de paso")
	ev := h.ev.next(t, EventChoose).payload.(ChooseEvent)
	_ = h.api.Choose(id, ev.ChooseID, domain.OptionCancel)
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Canceled {
		t.Fatalf("cancelar con la opción: %+v", e)
	}
}

// La cuenta que elige el usuario ("Elegir la cuenta") llega tal cual a
// ImportOrMain, que con ella recomienda reemplazar (app.installOpts.explicit);
// "Según el archivo" la deja vacía y la recomendada sigue siendo agregar.
func TestAuthImportPassesExplicitAccount(t *testing.T) {
	for _, acc := range []string{"work", ""} {
		h := newHarness(t)
		if _, err := h.api.StartAuthImport("/a.copysse-auth", "claude", acc, "frase de paso"); err != nil {
			t.Fatal(err)
		}
		h.ev.next(t, EventError) // imp nil: ErrUnsupported
		if got := h.auth.gotImport; len(got) != 1 || got[0].Account != acc || got[0].Tool != "claude" {
			t.Errorf("cuenta %q: destino = %+v", acc, got)
		}
	}
}

func TestDetectFile(t *testing.T) {
	h := newHarness(t)
	if _, err := h.api.DetectFile(""); err == nil {
		t.Error("ruta vacía sin error")
	}
	h.files.det = &app.FileDetection{Kind: app.FileConversations, Manifest: &app.Manifest{Tool: "claude",
		Sessions: []domain.Session{{ID: "a"}}}}
	k, err := h.api.DetectFile("/x.copysse-auth")
	if err != nil || k.Kind != "conversations" || !strings.Contains(jsonOf(t, k.Detail), "1 conversación") {
		t.Errorf("paquete: %+v %v", k, err)
	}
	h.files.det = &app.FileDetection{Kind: app.FileUnknown, Reason: "vacío"}
	if k, _ := h.api.DetectFile("/x"); k.Kind != "unknown" || len(k.Detail) == 0 || k.Detail[0].Kind != "warn" {
		t.Errorf("desconocido: %+v", k)
	}
	h.files.det, h.files.err = nil, errors.New("leer /x: permiso denegado")
	if _, err := h.api.DetectFile("/x"); err == nil {
		t.Error("error al leer sin rechazar")
	}
}

package desktop

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeAutoTool es una herramienta que sabe generar la llave sola.
type fakeAutoTool struct{ fakeTool }

func (fakeAutoTool) GenerateTokenAuto(context.Context, domain.Account, app.TokenFlowUI) (string, error) {
	return "", app.ErrUnsupported
}

func autoHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.api.d.Tools = fakeTools{tools: []app.Tool{fakeAutoTool{fakeTool{id: "claude"}}, fakeTool{id: "agy"}}}
	return h
}

// TestTokenSetupFlow: op:open_url solo con https, op:input y la respuesta
// por Input llegan al caso de uso; ni el token ni el código quedan en el
// puente ni salen en los eventos.
func TestTokenSetupFlow(t *testing.T) {
	const token, code = "sk-ant-oat01-SECRETO-generado-xxxxxxxxxxxxxxxx", "CODIGO-SECRETO-del-navegador"
	h := autoHarness(t)
	got := make(chan string, 1)
	release := make(chan struct{})
	h.auth.auto = func(ctx context.Context, ui app.TokenFlowUI) (*app.AuthInstallResult, error) {
		if err := ui.OpenURL(ctx, "http://claude.ai/oauth"); err == nil {
			return nil, fmt.Errorf("aceptó una URL http")
		}
		if err := ui.OpenURL(ctx, "https://claude.ai/oauth/authorize?code=true"); err != nil {
			return nil, err
		}
		ui.Progress(ctx, "Abriendo el navegador…")
		v, err := ui.Input(ctx, "Paste code here if prompted >", true)
		if err != nil {
			return nil, err
		}
		got <- v
		h.auth.gotToken = token // lo "generó" la herramienta y lo instaló la app
		<-release
		return &app.AuthInstallResult{Preview: &app.AuthPreview{Action: app.AuthInstallToken,
			Account: domain.Account{Tool: "claude", Name: domain.DefaultAccount}}}, nil
	}
	id, err := h.api.StartTokenSetup("claude", "")
	if err != nil {
		t.Fatal(err)
	}
	var seen []event
	ou := h.ev.next(t, EventOpenURL)
	if p := ou.payload.(OpenURLEvent); p.OpID != id || p.URL != "https://claude.ai/oauth/authorize?code=true" {
		t.Errorf("op:open_url = %+v", p)
	}
	in := h.ev.next(t, EventInput)
	p := in.payload.(InputEvent)
	if p.OpID != id || !p.Secret || p.Prompt.Text != "Paste code here if prompted >" || p.Prompt.Kind != "info" {
		t.Errorf("op:input = %+v", p)
	}
	if err := h.api.Input(id, "no-existe", "x"); err == nil {
		t.Error("Input aceptó una pregunta que no existe")
	}
	if err := h.api.Input(id, p.InputID, code); err != nil {
		t.Fatal(err)
	}
	if v := <-got; v != code {
		t.Fatalf("el caso de uso recibió %q", v)
	}
	// Con la operación aún en curso: nada del puente guarda los secretos.
	h.assertNoSecrets(t, token, code)
	if err := h.api.Input(id, p.InputID, code); err == nil {
		t.Error("Input contestó dos veces la misma pregunta")
	}
	close(release)
	seen = append(seen, ou, in, h.ev.next(t, EventDone))
	h.assertNoSecrets(t, token, code)
	for _, e := range seen {
		if js := jsonOf(t, e.payload); strings.Contains(js, token) || strings.Contains(js, code) {
			t.Errorf("un secreto sale en %s: %s", e.name, js)
		}
	}
	if err := h.api.Input(id, p.InputID, code); err == nil {
		t.Error("Input tras terminar no falló")
	}
}

func TestTokenSetupFallbackAndCancel(t *testing.T) {
	h := autoHarness(t)
	h.auth.auto = func(context.Context, app.TokenFlowUI) (*app.AuthInstallResult, error) {
		return nil, fmt.Errorf("no apareció la llave en 10 minutos: %w", app.ErrFallback)
	}
	if _, err := h.api.StartTokenSetup("claude", "trabajo"); err != nil {
		t.Fatal(err)
	}
	e := h.ev.next(t, EventError).payload.(ErrorEvent)
	if !e.Fallback || e.Canceled {
		t.Errorf("op:error = %+v", e)
	}
	if js := jsonOf(t, e); !strings.Contains(js, `"fallback":true`) {
		t.Errorf("JSON sin fallback: %s", js)
	}
	h.auth.auto = func(ctx context.Context, ui app.TokenFlowUI) (*app.AuthInstallResult, error) {
		_, err := ui.Input(ctx, "Código:", true)
		return nil, err
	}
	id, err := h.api.StartTokenSetup("claude", "")
	if err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventInput)
	_ = h.api.Cancel(id)
	e = h.ev.next(t, EventError).payload.(ErrorEvent)
	if !e.Canceled || e.Fallback {
		t.Errorf("cancelado: %+v", e)
	}
}

func TestTokenSetupValidation(t *testing.T) {
	h := autoHarness(t)
	if _, err := h.api.StartTokenSetup("agy", ""); err == nil || !strings.Contains(err.Error(), "manual") {
		t.Errorf("agy: %v", err)
	}
	if _, err := h.api.StartTokenSetup("nada", ""); err == nil {
		t.Error("herramienta desconocida aceptada")
	}
	h.ev.none(t)
}

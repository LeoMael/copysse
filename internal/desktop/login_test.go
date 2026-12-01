package desktop

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeLoginTool sabe iniciar sesión sola y comprobarla contra el servidor.
type fakeLoginTool struct{ fakeTool }

func (fakeLoginTool) LoginAuto(context.Context, domain.Account, app.TokenFlowUI) (string, error) {
	return "", app.ErrUnsupported
}
func (fakeLoginTool) ProbeLive(context.Context, domain.Account) (app.LiveProbe, error) {
	return app.LiveProbe{}, app.ErrUnsupported
}

func loginHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.api.d.Tools = fakeTools{tools: []app.Tool{fakeLoginTool{fakeTool{id: "claude"}}, fakeTool{id: "agy"}}}
	h.api.d.Accounts = h.accts
	return h
}

// Caps.Login y Caps.LiveCheck dicen si Gestión → Cuentas puede ofrecer «Iniciar
// sesión» y «Comprobar con el servicio» con esa herramienta.
func TestCapsLoginAndLiveCheck(t *testing.T) {
	ts, err := loginHarness(t).api.Tools()
	if err != nil || len(ts) != 2 || !ts[0].Caps.Login || !ts[0].Caps.LiveCheck || ts[1].Caps.Login || ts[1].Caps.LiveCheck {
		t.Fatalf("%v %+v", err, ts)
	}
	if js := jsonOf(t, ts[0].Caps); !strings.Contains(js, `"login":true`) || !strings.Contains(js, `"liveCheck":true`) {
		t.Errorf("caps = %s", js)
	}
}

func TestStartAccountLogin(t *testing.T) {
	const code = "CODIGO-SECRETO-login"
	h := loginHarness(t)
	if _, err := h.api.StartAccountLogin("agy", ""); err == nil {
		t.Error("aceptó una herramienta sin AccountLoginer")
	}
	h.accts.login = func(ctx context.Context, ui app.TokenFlowUI) (*app.LoginResult, error) {
		if err := ui.OpenURL(ctx, "https://claude.ai/oauth/authorize"); err != nil {
			return nil, err
		}
		v, err := ui.Input(ctx, "Paste code here if prompted >", true)
		if err != nil || v != code {
			return nil, fmt.Errorf("código %q: %v", v, err)
		}
		return &app.LoginResult{Account: domain.Account{Tool: "claude", Name: "2", Command: "claude2"},
			Email: "a@b.c"}, nil
	}
	id, err := h.api.StartAccountLogin("claude", "2")
	if err != nil {
		t.Fatal(err)
	}
	if p := h.ev.next(t, EventOpenURL).payload.(OpenURLEvent); p.OpID != id {
		t.Errorf("op:open_url = %+v", p)
	}
	in := h.ev.next(t, EventInput).payload.(InputEvent)
	if err := h.api.Input(id, in.InputID, code); err != nil {
		t.Fatal(err)
	}
	done := h.ev.next(t, EventDone).payload.(DoneEvent)
	if js := jsonOf(t, done); !strings.Contains(js, "Sesión iniciada") || strings.Contains(js, code) {
		t.Errorf("op:done = %s", js)
	}
	h.accts.login = func(context.Context, app.TokenFlowUI) (*app.LoginResult, error) {
		return nil, fmt.Errorf("no terminó: %w", app.ErrFallback)
	}
	if _, err := h.api.StartAccountLogin("claude", "2"); err != nil {
		t.Fatal(err)
	}
	if e := h.ev.next(t, EventError).payload.(ErrorEvent); !e.Fallback {
		t.Errorf("op:error sin fallback: %+v", e)
	}
}

func TestStartLiveCheck(t *testing.T) {
	h := loginHarness(t)
	if _, err := h.api.StartLiveCheck("agy", ""); err == nil {
		t.Error("aceptó una herramienta sin LiveProber")
	}
	acc := domain.Account{Tool: "claude", Name: domain.DefaultAccount}
	h.auth.live = &app.LiveCheck{Account: acc, Probe: app.LiveProbe{Outcome: app.LiveOK}}
	if _, err := h.api.StartLiveCheck("claude", ""); err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "cuota") ||
		!strings.Contains(js, "Comprobado contra el servidor") {
		t.Errorf("op:done = %s", js)
	}
	h.auth.live = &app.LiveCheck{Account: acc, Probe: app.LiveProbe{Outcome: app.LiveRejected, ExitCode: 1}}
	if _, err := h.api.StartLiveCheck("claude", ""); err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventError).payload); !strings.Contains(js, "rechazó") {
		t.Errorf("op:error = %s", js)
	}
}

func TestStartAddAccounts(t *testing.T) {
	h := loginHarness(t)
	if _, err := h.api.StartAddAccounts("claude", 0); err == nil {
		t.Error("aceptó 0 cuentas")
	}
	if _, err := h.api.StartAddAccounts("claude", app.MaxAddMany+1); err == nil {
		t.Error("aceptó demasiadas cuentas")
	}
	asked := 0
	h.accts.addMany = func(ctx context.Context, n int, c app.Confirmer) (*app.AddManyResult, error) {
		ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmCreate, Text: "¿Crear las cuentas?"})
		asked++
		if err != nil || !ok {
			return nil, app.ErrCanceled
		}
		res := &app.AddManyResult{}
		for i := 2; i < 2+n; i++ {
			acc := domain.Account{Tool: "claude", Name: fmt.Sprint(i), Command: fmt.Sprint("claude", i)}
			res.Items = append(res.Items, app.AddManyItem{Result: &app.AddAccountResult{
				Preview: &app.AccountPreview{Action: app.AccountAdd, Account: acc}}})
		}
		return res, nil
	}
	id, err := h.api.StartAddAccounts("claude", 2)
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if err := h.api.Answer(id, q.ConfirmID, true); err != nil {
		t.Fatal(err)
	}
	js := jsonOf(t, h.ev.next(t, EventDone).payload)
	if !strings.Contains(js, "claude2") || !strings.Contains(js, "claude3") || asked != 1 {
		t.Errorf("op:done = %s (preguntas: %d)", js, asked)
	}
}

func TestSetupBindings(t *testing.T) {
	h := newHarness(t)
	h.setup.first = true
	h.setup.items = []app.SetupItem{{ID: app.FixUserPathID, Title: "PATH", Needed: true},
		{ID: app.FixExecPolicyID, Title: "PowerShell", Needed: true, Blocked: "directiva de grupo"}}
	if first, err := h.api.FirstRun(); err != nil || !first {
		t.Errorf("FirstRun = %v, %v", first, err)
	}
	items, err := h.api.SetupPlan()
	if err != nil || len(items) != 2 || items[1].Blocked == "" || items[0].NeedsAdmin {
		t.Fatalf("SetupPlan = %+v, %v", items, err)
	}
	id, err := h.api.StartSetup([]string{app.FixUserPathID})
	if err != nil {
		t.Fatal(err)
	}
	q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
	if err := h.api.Answer(id, q.ConfirmID, true); err != nil {
		t.Fatal(err)
	}
	if js := jsonOf(t, h.ev.next(t, EventDone).payload); !strings.Contains(js, "Equipo preparado") {
		t.Errorf("op:done = %s", js)
	}
	if len(h.setup.got) != 1 || h.setup.got[0] != app.FixUserPathID {
		t.Errorf("Apply recibió %v", h.setup.got)
	}
}

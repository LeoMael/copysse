package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

type authEnv struct {
	tool  *fullTool
	vault *apptest.Vault
	tr    *fakeTransport
	conf  *fakeConfirmer
	cf    Confirmer
	deps  AuthDeps
	svc   *Auth
}

func newAuthEnv() *authEnv {
	e := &authEnv{tool: newFullTool(), vault: &apptest.Vault{}, tr: &fakeTransport{}, conf: &fakeConfirmer{}}
	e.tool.payload = domain.SecretPayload{Data: "tok-123"}
	e.cf = reviewingConfirmer{fakeConfirmer: e.conf}
	e.deps = AuthDeps{Tools: apptest.Source[Tool]{e.tool}, Accounts: defaultResolver(), Vault: e.vault, Transport: e.tr,
		Modes: noModes{}, Tokens: &apptest.Tokens{Has: map[string]bool{}}, TokenPaths: noPaths{}, Files: &fakeFiles{},
		Clock: apptest.Clock, Hostname: func() string { return "portatil" }}
	e.rebuild()
	return e
}

// rebuild vuelve a construir el servicio tras cambiar e.deps.
func (e *authEnv) rebuild() {
	svc, err := NewAuth(e.deps)
	if err != nil {
		panic(err)
	}
	e.svc = svc
}

// noModes no guarda el modo (sin cuentas propias).
type noModes struct{}

func (noModes) RecordAuthMode(context.Context, domain.Account, domain.AuthMode) ([]string, error) {
	return nil, nil
}

// noPaths no sabe dónde están los tokens.
type noPaths struct{}

func (noPaths) Path(domain.ToolID, string) (string, error) { return "", errFake }

func validPayload(account string) domain.SecretPayload {
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolClaude, Mode: domain.AuthToken,
		Account: account, CreatedAt: apptest.T0, SourceHost: "otro", Data: "tok-xyz"}
}

func TestAuthStatus(t *testing.T) {
	e := newAuthEnv()
	e.tool.status = map[string]domain.AuthStatus{"default": {Verified: true, LoggedIn: true}}
	e.tool.statusErr = map[string]error{"trabajo": errFake}
	ctx := context.Background()
	one, err := e.svc.Status(ctx, Target{Tool: domain.ToolClaude}, false)
	if err != nil || len(one) != 1 || !one[0].Status.LoggedIn {
		t.Errorf("una = %+v, %v", one, err)
	}
	all, err := e.svc.Status(ctx, Target{Tool: domain.ToolClaude}, true)
	if err != nil || len(all) != 2 || !errors.Is(all[1].Err, errFake) {
		t.Errorf("todas = %+v, %v", all, err)
	}
	if _, err := e.svc.Status(ctx, Target{Tool: domain.ToolClaude, Account: "x"}, true); err == nil {
		t.Error("cuenta y todas a la vez sin error")
	}
	if g, err := e.svc.LoginGuide(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}); err != nil || g != "guía trabajo" {
		t.Errorf("guía = %q, %v", g, err)
	}
}

func TestAuthExport(t *testing.T) {
	e := newAuthEnv()
	res, err := e.svc.Export(context.Background(), Target{Tool: domain.ToolClaude, Account: "trabajo"}, domain.AuthToken, "", e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if want := "cuenta-claude-trabajo-20261113-1030.copysse-auth"; res.Path != want {
		t.Errorf("ruta = %q", res.Path)
	}
	p := e.vault.Sealed[res.Path]
	if p.Format != domain.SecretFormat || p.Tool != domain.ToolClaude || p.Mode != domain.AuthToken ||
		p.Account != "trabajo" || !p.CreatedAt.Equal(apptest.T0) || p.SourceHost != "portatil" || p.Data != "tok-123" {
		t.Errorf("carga = %#v", p)
	}
	if res.Preview.Payload.Account != "trabajo" || res.Preview.Dest != res.Path {
		t.Errorf("preview = %+v", res.Preview)
	}
	if len(e.conf.Asked) != 1 || e.conf.Asked[0].Danger {
		t.Errorf("preguntas = %+v", e.conf.Asked)
	}
}

func TestAuthExportRejects(t *testing.T) {
	ctx := context.Background()
	e := newAuthEnv()
	if _, err := e.svc.Export(ctx, Target{Tool: domain.ToolClaude}, domain.AuthLogin, "x", e.cf); err == nil {
		t.Error("modo login sin error")
	}
	e.tool.payload = domain.SecretPayload{Data: "con espacio"}
	if _, err := e.svc.Export(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, "x", e.cf); err == nil {
		t.Error("carga inválida sin error")
	}
	e = newAuthEnv()
	e.tool.payloadErr = errFake
	if _, err := e.svc.Export(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, "x", e.cf); !errors.Is(err, errFake) {
		t.Errorf("error del adaptador: %v", err)
	}
	e = newAuthEnv()
	e.conf.Deny = map[string]bool{domain.ConfirmCreate: true}
	if _, err := e.svc.Export(ctx, Target{Tool: domain.ToolClaude}, domain.AuthCreds, "x", e.cf); !errors.Is(err, ErrCanceled) {
		t.Errorf("cancelar: %v", err)
	}
	if len(e.vault.Sealed) != 0 || !e.conf.Asked[0].Danger {
		t.Error("guardó tras cancelar o creds sin marcar como peligrosa")
	}
}

func TestAuthSend(t *testing.T) {
	ctx := context.Background()
	e := newAuthEnv()
	res, err := e.svc.Send(ctx, Target{Tool: domain.ToolClaude, Account: "trabajo"}, domain.AuthToken, Remote{Host: "pc.local", Bin: "copysse"}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.tr.sent) != 1 || e.tr.sent[0].Account != "trabajo" || e.tr.payload[0].Data != "tok-123" {
		t.Errorf("enviado = %+v", e.tr.sent)
	}
	if res.Preview.Command != "ssh pc.local -- copysse" {
		t.Errorf("comando = %q", res.Preview.Command)
	}
	bad := []Remote{{Host: "-oProxyCommand=x", Bin: "c"}, {Host: "a b", Bin: "c"}, {Host: "h", Bin: ""}, {Host: "h", Bin: "c", Account: "Mal"}}
	for _, r := range bad {
		if _, err := e.svc.Send(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, r, e.cf); err == nil {
			t.Errorf("destino %+v sin error", r)
		}
	}
	e.tr.sendErr = errFake
	if _, err := e.svc.Send(ctx, Target{Tool: domain.ToolClaude}, domain.AuthToken, Remote{Host: "h", Bin: "c"}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("error de transporte: %v", err)
	}
}

func TestAuthImport(t *testing.T) {
	ctx := context.Background()
	e := newAuthEnv()
	e.vault.Unsealed = validPayload("trabajo")
	res, err := e.svc.Import(ctx, "x.copysse-auth", Target{}, e.cf)
	if err != nil {
		t.Fatal(err)
	}
	if e.tool.installTo[0].Name != "trabajo" || res.Result.Mode != domain.AuthToken || len(e.conf.Asked) != 1 {
		t.Errorf("instalado en %+v, res %+v", e.tool.installTo, res)
	}
	if res.Preview.Payload.SourceHost != "otro" {
		t.Errorf("preview = %+v", res.Preview)
	}
	e = newAuthEnv()
	e.vault.Unsealed = validPayload("desconocida")
	if _, err := e.svc.Import(ctx, "x", Target{}, e.cf); err == nil || !strings.Contains(err.Error(), "desconocida") {
		t.Errorf("cuenta de origen inexistente: %v", err)
	}
	if _, err := e.svc.Import(ctx, "x", Target{Account: "default"}, e.cf); err != nil {
		t.Errorf("con cuenta explícita: %v", err)
	}
	// ImportOrMain (escritorio): la cuenta de origen sin registrar va a la principal.
	if res, err := e.svc.ImportOrMain(ctx, "x", Target{}, e.cf); err != nil || res.Preview.Account.Name != "default" {
		t.Errorf("ImportOrMain sin la cuenta de origen: %v %+v", err, res)
	}
	e.vault.Unsealed = validPayload("trabajo")
	if res, err := e.svc.ImportOrMain(ctx, "x", Target{}, e.cf); err != nil || res.Preview.Account.Name != "trabajo" {
		t.Errorf("ImportOrMain con la cuenta de origen registrada: %v %+v", err, res)
	}
	e.vault.Unsealed = validPayload("Mal")
	if _, err := e.svc.ImportOrMain(ctx, "x", Target{}, e.cf); err == nil {
		t.Error("ImportOrMain: nombre de origen inválido sin error")
	}
	e.vault.Unsealed = validPayload("Mal")
	if _, err := e.svc.Import(ctx, "x", Target{}, e.cf); err == nil {
		t.Error("nombre de origen inválido sin error")
	}
	e.vault.Unsealed = validPayload("")
	if _, err := e.svc.Import(ctx, "x", Target{Tool: domain.ToolCodex}, e.cf); err == nil {
		t.Error("herramienta distinta sin error")
	}
	e.vault.Unsealed.Format = 9
	if _, err := e.svc.Import(ctx, "x", Target{}, e.cf); err == nil {
		t.Error("formato desconocido sin error")
	}
	e.vault.UnsealErr = errFake
	if _, err := e.svc.Import(ctx, "x", Target{}, e.cf); !errors.Is(err, errFake) {
		t.Errorf("error al descifrar: %v", err)
	}
}

func TestAuthReceiveDoesNotAsk(t *testing.T) {
	e := newAuthEnv()
	e.tr.recv = validPayload("")
	res, err := e.svc.Receive(context.Background(), Target{})
	if err != nil {
		t.Fatal(err)
	}
	if len(e.conf.Asked) != 0 || len(e.conf.reviewed) != 0 || res.Preview.Account.Name != "default" {
		t.Errorf("preguntas=%v revisiones=%d cuenta=%q", e.conf.Asked, len(e.conf.reviewed), res.Preview.Account.Name)
	}
	e.deps.Transport = nil
	if _, err := NewAuth(e.deps); !errors.Is(err, ErrMisconfig) || !strings.Contains(err.Error(), "Transport") {
		t.Errorf("sin Transport: %v", err)
	}
}

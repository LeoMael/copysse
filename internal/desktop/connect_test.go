package desktop

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestStartServerConnect: uno nuevo se registra y uno que ya está solo se
// usa; la contraseña llega al caso de uso y no sale en ningún evento.
func TestStartServerConnect(t *testing.T) {
	const pass = "contraseña-SECRETA"
	h := newHarness(t)
	var got app.ServerAddRequest
	var gotPass, gotKey string
	h.srv.add = func(ctx context.Context, r app.ServerAddRequest) (*app.ServerAddResult, error) {
		got = r
		gotPass, _ = h.phrases.Passphrase(ctx, app.PassSSH, false)
		gotKey, _ = h.phrases.Passphrase(ctx, app.PassSSHKey, false)
		return &app.ServerAddResult{Server: r.Server, Auth: app.AuthByPassword}, nil
	}
	id, err := h.api.StartServerConnect(ServerConnectReq{Name: " vps ", Target: " mael@vps ", Port: 2222, Identity: " /home/mael/.ssh/vps "}, pass)
	if err != nil {
		t.Fatal(err)
	}
	in := h.ev.next(t, EventInput).payload.(InputEvent)
	if !in.Secret {
		t.Fatalf("la frase de la llave se pide como secreto: %+v", in)
	}
	_ = h.api.Input(id, in.InputID, "frase-de-llave")
	h.ev.next(t, EventDone)
	if s := got.Server; s.Name != "vps" || s.Target != "mael@vps" || s.Port != 2222 || s.Identity != "/home/mael/.ssh/vps" ||
		!got.Password || !got.AskKeyPass || got.OpenPersonal {
		t.Errorf("registro: %+v", got)
	}
	if gotPass != pass || gotKey != "frase-de-llave" {
		t.Errorf("contraseñas: %q %q", gotPass, gotKey)
	}
	h.assertNoSecrets(t, pass, "frase-de-llave")

	h.srv.list = []app.ServerEntry{{Server: domain.Server{Name: "vps", Target: "mael@vps"}, LastUsed: true, Conn: domain.ConnClosed}}
	var used app.ServerUseRequest
	h.srv.use = func(_ context.Context, r app.ServerUseRequest, _ app.Confirmer) (*app.ServerUseResult, error) {
		used = r
		return nil, app.ErrNeedsPassword
	}
	if _, err := h.api.StartServerConnect(ServerConnectReq{Name: "vps"}, ""); err != nil {
		t.Fatal(err)
	}
	if ev := h.ev.next(t, EventError).payload.(ErrorEvent); !ev.NeedsPassword || used.Name != "vps" || used.Password || used.NoConnect {
		t.Errorf("pide contraseña: %+v %+v", ev, used)
	}
	for name, bad := range map[string]ServerConnectReq{
		"llave pública":    {Name: "x", Target: "mael@vps", Identity: "/home/mael/.ssh/vps.pub"},
		"llave relativa":   {Name: "x", Target: "mael@vps", Identity: "~/.ssh/vps"},
		"destino inválido": {Name: "x", Target: "a b"},
		"sin destino":      {Name: "x"},
		"nombre de otro":   {Name: "vps", Target: "otro@equipo"},
	} {
		if _, err := h.api.StartServerConnect(bad, ""); err == nil {
			t.Errorf("%s: se esperaba un rechazo", name)
		}
	}
	if _, err := h.api.StartServerConnect(ServerConnectReq{Name: "vps"}, "a\nb"); err == nil {
		t.Error("contraseña con salto de línea")
	}
	h.ev.none(t)
}

func TestConnectQueries(t *testing.T) {
	h := newHarness(t)
	h.srv.list = []app.ServerEntry{{Server: domain.Server{Name: "vps", Target: "vps", Port: 22}, LastUsed: true, Conn: domain.ConnConnected,
		Resolved: &domain.SSHHost{User: "leo", HostName: "10.0.0.1", Port: 22}}}
	h.srv.sshKeys = []domain.LocalKey{{Path: "/h/.ssh/id", Name: "id", Type: "ssh-ed25519", Dedicated: true}}
	h.srv.hosts = []app.SSHHostLine{{Host: domain.SSHHost{Alias: "vps", User: "leo"}, Registered: "vps"}}
	l, err := h.api.Servers()
	if err != nil || !l[0].LastUsed || l[0].Connection != "connected" || l[0].Resolved == nil || l[0].Resolved.Host != "10.0.0.1" {
		t.Fatalf("Servers: %+v %v", l, err)
	}
	if ks, err := h.api.LocalSSHKeys(); err != nil || len(ks) != 1 || !ks[0].Dedicated {
		t.Errorf("LocalSSHKeys: %+v %v", ks, err)
	}
	if hs, err := h.api.SSHHosts(); err != nil || hs[0].Registered != "vps" || hs[0].Identity == nil {
		t.Errorf("SSHHosts: %+v %v", hs, err)
	}
	if p, err := h.api.PickSSHKey(); err != nil || p != "/home/u/.ssh/elegido" {
		t.Errorf("PickSSHKey: %q %v", p, err)
	}
	h.srv.use = func(_ context.Context, r app.ServerUseRequest, _ app.Confirmer) (*app.ServerUseResult, error) {
		if !r.NoConnect || r.Name != "vps" {
			t.Errorf("SelectServer conecta: %+v", r)
		}
		return &app.ServerUseResult{}, nil
	}
	if err := h.api.SelectServer("vps"); err != nil {
		t.Error(err)
	}
	if err := h.api.ServerDisconnect("vps"); err != nil || len(h.srv.closed) != 1 {
		t.Errorf("ServerDisconnect: %v %v", h.srv.closed, err)
	}
	h.sum.res = app.ServerSummary{Server: domain.Server{Name: "vps"}, Conn: domain.ConnConnected, Errors: map[string]error{"sessions": app.ErrConnect}}
	s, err := h.api.ServerSummary("")
	if js := jsonOf(t, s); err != nil || s.Errors["sessions"] == "" || !strings.Contains(js, `"workspaces":[]`) || !strings.Contains(js, `"status":null`) {
		t.Errorf("ServerSummary: %s %v", js, err)
	}
}

func TestInstallKeyAndForget(t *testing.T) {
	h := newHarness(t)
	h.srv.instKey = func(ctx context.Context, r app.ServerInstallKeyRequest, c app.Confirmer) (*app.ServerInstallKeyResult, error) {
		if p, _ := h.phrases.Passphrase(ctx, app.PassSSH, false); p != "clave-SECRETA" || !r.Password {
			t.Errorf("contraseña: %q %+v", p, r)
		}
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmInstallKey, Text: "¿Añadirla?"}); !ok || err != nil {
			return nil, app.ErrCanceled
		}
		return &app.ServerInstallKeyResult{Server: domain.Server{Name: "vps"}, KeyAdded: true, Verified: true}, nil
	}
	id, err := h.api.StartServerInstallKey("vps", "clave-SECRETA")
	if err != nil {
		t.Fatal(err)
	}
	_ = h.api.Answer(id, h.ev.next(t, EventConfirm).payload.(ConfirmEvent).ConfirmID, true)
	h.ev.next(t, EventDone)
	h.assertNoSecrets(t, "clave-SECRETA")

	h.srv.forget = func(_ context.Context, r app.ServerForgetRequest, _ app.Confirmer) (*app.ServerForgetResult, error) {
		if r.Keys != "" {
			t.Errorf("lo elige la persona: %+v", r)
		}
		return &app.ServerForgetResult{Name: r.Name, Keys: app.ForgetKeysKeep}, nil
	}
	if _, err := h.api.StartServerForget("vps"); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventDone)
	if _, err := h.api.StartServerForget(""); err == nil {
		t.Error("sin nombre")
	}
}

// TestNeedsPasswordText: la app reconoce que un servidor pide la contraseña
// por este texto (asksPassword en desktop/frontend/src/lib/server.ts); al
// cambiarlo hay que cambiarlo en los dos sitios.
func TestNeedsPasswordText(t *testing.T) {
	const text = "el servidor pide la contraseña"
	for _, err := range []error{app.ErrNeedsPassword, fmt.Errorf("vps: %w", app.ErrNeedsPassword), app.ErrNeedsKeyPassphrase} {
		if got := userMessage(err); !strings.Contains(got, text) {
			t.Errorf("userMessage(%v) = %q: la app no sabría que pide la contraseña", err, got)
		}
	}
}

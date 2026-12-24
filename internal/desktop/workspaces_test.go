package desktop

import (
	"context"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestWorkspacesBridge(t *testing.T) {
	const phrase = "una frase SECRETA larga"
	h := newHarness(t)
	n := 3
	h.ws.list = app.WorkspaceListResult{Server: domain.Server{Name: "vps"}, Last: "trabajo", Loose: domain.LooseInfo{Objects: 2, Creds: 1, Size: 9},
		Workspaces: []app.WorkspaceLine{{WorkspaceInfo: domain.WorkspaceInfo{Name: "trabajo", Kind: "workspace", Encrypted: true}, Open: true, Chats: &n},
			{WorkspaceInfo: domain.WorkspaceInfo{Name: "notas"}, Downgraded: true, Err: app.ErrSpaceDowngrade}}}
	l, err := h.api.Workspaces("vps", true)
	if err != nil || !l.Workspaces[0].LastUsed || *l.Workspaces[0].Chats != 3 || l.Loose.Items != 3 || !l.Workspaces[1].Downgraded ||
		l.Workspaces[1].Error == "" {
		t.Fatalf("Workspaces: %s %v", jsonOf(t, l), err)
	}
	var got string
	h.ws.make = func(ctx context.Context, r app.WorkspaceNewRequest, _ app.Confirmer) (*app.WorkspaceResult, error) {
		got, _ = h.phrases.Passphrase(ctx, app.PassSpace, true)
		return &app.WorkspaceResult{Server: "vps", Name: r.Name, Encrypted: r.Encrypted, Created: true}, nil
	}
	h.ws.open = func(ctx context.Context, r app.WorkspaceOpenRequest) (*app.WorkspaceResult, error) {
		got, _ = h.phrases.Passphrase(ctx, app.PassSpace, false)
		return &app.WorkspaceResult{Server: "vps", Name: r.Name, Encrypted: true, Opened: true}, nil
	}
	starts := map[string]func() (string, error){
		"crear": func() (string, error) { return h.api.StartWorkspaceNew("vps", "nuevo", true, phrase) },
		"abrir": func() (string, error) { return h.api.StartWorkspaceOpen("vps", "nuevo", phrase) },
	}
	for name, start := range starts {
		got = ""
		if _, err := start(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if js := jsonOf(t, h.ev.next(t, EventDone).payload); got != phrase || strings.Contains(js, "copysse space") {
			t.Errorf("%s: frase %q, %s", name, got, js)
		}
	}
	h.assertNoSecrets(t, phrase)
	for name, start := range map[string]func() (string, error){
		"nombre":            func() (string, error) { return h.api.StartWorkspaceNew("vps", "copysse-x", false, "") },
		"frase sin cifrar":  func() (string, error) { return h.api.StartWorkspaceNew("vps", "x", false, phrase) },
		"sin frase":         func() (string, error) { return h.api.StartWorkspaceNew("vps", "x", true, "") },
		"abrir sin nombre":  func() (string, error) { return h.api.StartWorkspaceOpen("vps", "", phrase) },
		"borrar sin nombre": func() (string, error) { return h.api.StartWorkspaceRemove("vps", "") },
		"suelto sin nada":   func() (string, error) { return h.api.StartLoosePush(LoosePushReq{Kind: "chat", Plain: true}, "") },
		"cuenta sin cifrar": func() (string, error) {
			return h.api.StartLoosePush(LoosePushReq{Kind: "account", Plain: true, Mode: "token"}, "")
		},
		"suelto sin frase": func() (string, error) {
			return h.api.StartLoosePush(LoosePushReq{Kind: "chat", IDs: []string{"a"}}, "")
		},
		"frase y sin cifrar": func() (string, error) {
			return h.api.StartLoosePush(LoosePushReq{Kind: "chat", IDs: []string{"a"}, Plain: true}, phrase)
		},
		"id":          func() (string, error) { return h.api.StartLoosePull(LoosePullReq{ID: "x"}, "") },
		"borrar nada": func() (string, error) { return h.api.StartLooseRemove("vps", nil) },
	} {
		if _, err := start(); err == nil {
			t.Errorf("%s: se esperaba un rechazo", name)
		}
	}
	h.ev.none(t)
}

func TestLooseBridge(t *testing.T) {
	const phrase = "una frase SECRETA larga"
	h := newHarness(t)
	exp := time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)
	h.loose.items = []domain.LooseItem{{ID: "l-000000000001", Kind: domain.LooseAccount, Mode: domain.LoosePass, Label: "la\x1b[31m mía", ExpiresAt: &exp}}
	l, err := h.api.LooseList("vps")
	if err != nil || l[0].ExpiresAt == "" || strings.Contains(l[0].Label, "\x1b") {
		t.Fatalf("LooseList: %+v %v", l, err)
	}
	done := &app.LoosePushResult{Server: "vps", Items: h.loose.items}
	var pass string
	var acc app.AccountPushRequest
	h.loose.push = func(ctx context.Context, r app.LoosePushRequest, _ app.Confirmer) (*app.LoosePushResult, error) {
		pass, _ = h.phrases.Passphrase(ctx, app.PassLoose, true)
		if len(r.IDs) != 1 || r.Label != "uno" || r.Plain {
			t.Errorf("petición: %+v", r)
		}
		return done, nil
	}
	h.loose.account = func(ctx context.Context, r app.AccountPushRequest, label string) (*app.LoosePushResult, error) {
		pass, _ = h.phrases.Passphrase(ctx, app.PassDelivery, true)
		acc = r
		return done, nil
	}
	h.loose.pull = func(ctx context.Context, r app.LoosePullRequest, _ app.Confirmer) (*app.LoosePullResult, error) {
		pass, _ = h.phrases.Passphrase(ctx, app.PassLoose, false)
		return &app.LoosePullResult{Server: "vps", Item: h.loose.items[0], Chat: &app.ImportResult{}}, nil
	}
	for name, start := range map[string]func() (string, error){
		"chat": func() (string, error) {
			return h.api.StartLoosePush(LoosePushReq{Kind: "chat", IDs: []string{"a"}, Label: "uno"}, phrase)
		},
		"cuenta": func() (string, error) {
			return h.api.StartLoosePush(LoosePushReq{Kind: "account", Mode: "creds"}, phrase)
		},
		"traer": func() (string, error) { return h.api.StartLoosePull(LoosePullReq{ID: "l-000000000001"}, phrase) },
	} {
		pass = ""
		if _, err := start(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if h.ev.next(t, EventDone); pass != phrase {
			t.Errorf("%s: frase %q", name, pass)
		}
	}
	if acc.TTL != domain.DefaultDeliveryTTL || acc.NoPassphrase {
		t.Errorf("cuenta: %+v", acc)
	}
	h.assertNoSecrets(t, phrase)
}

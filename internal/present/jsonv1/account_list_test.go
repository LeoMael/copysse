package jsonv1

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestAccountList: los estados, el número y que nunca sale un secreto,
// aunque la herramienta lo meta en el detalle o en un error.
func TestAccountList(t *testing.T) {
	const tok = "sk-ant-oat01-SECRETO"
	st := func(s domain.AuthStatus) *domain.AuthStatus { s.Detail, s.HasToken = tok, true; return &s }
	in := &domain.AuthStatus{}
	rows := []app.OverviewRow{
		{Account: domain.Account{Tool: "claude", Name: "default", IsDefault: true, Home: "/h/.claude"}, HomeExists: true, Sessions: 3,
			Status: st(domain.AuthStatus{Verified: true, LoggedIn: true, Method: "claude.ai", Email: "yo@x.invalid", EmailSource: domain.EmailFromStatus})},
		{Account: domain.Account{Tool: "claude", Name: "2", Command: "claude2", Home: "/h/.claude-2", Active: true, AuthMode: domain.AuthToken},
			HomeExists: true, Status: st(domain.AuthStatus{Verified: true, LoggedIn: true, Method: "oauth_token", FormatOnly: true})},
		{Account: domain.Account{Tool: "claude", Name: "03", AuthMode: domain.AuthCreds}, HomeExists: true, Status: st(domain.AuthStatus{Verified: true})},
		{Account: domain.Account{Tool: "codex", Name: "x"}, HomeExists: true, Status: st(domain.AuthStatus{Verified: true})},
		{Account: domain.Account{Tool: "codex", Name: "y"}, HomeExists: true, Status: in, StatusErr: errors.New(tok)},
		{Account: domain.Account{Tool: "codex", Name: "z"}, Sessions: -1},
		{Account: domain.Account{Tool: "opencode", Name: "default"}, HomeExists: true},
	}
	m := encode(t, Envelope{OK: true, Cmd: "account ls", Data: AccountList(rows)})
	b, _ := json.Marshal(m)
	if strings.Contains(string(b), "SECRETO") {
		t.Fatalf("sale un secreto: %s", b)
	}
	list := m["data"].(map[string]any)["accounts"].([]any)
	for i, want := range []string{AccountLoggedIn, AccountLoggedIn, AccountSessionClosed, AccountLoggedOut, AccountUnknown,
		AccountNoHome, AccountNoStatus} {
		if got := list[i].(map[string]any)["state"]; got != want {
			t.Errorf("cuenta %d: %v, se esperaba %s", i, got, want)
		}
	}
	first, two := list[0].(map[string]any), list[1].(map[string]any)
	if first["email"] != "yo@x.invalid" || first["main"] != true || first["command"] != "claude" || first["sessions"] != 3.0 || first["number"] != nil {
		t.Errorf("principal: %v", first)
	}
	if two["number"] != 2.0 || two["active"] != true || two["mode"] != "token" || two["format_only"] != true || two["home"] != "/h/.claude-2" ||
		list[2].(map[string]any)["number"] != nil {
		t.Errorf("cuenta 2: %v", two)
	}
	if empty := encode(t, Envelope{OK: true, Cmd: "account ls", Data: AccountList(nil)}); empty["data"].(map[string]any)["accounts"] == nil {
		t.Error("sin cuentas debe ser un array vacío")
	}
}

// TestSessionExport: lo tapado y los posibles secretos (solo el recuento) en
// el resultado y en la vista previa del código 3.
func TestSessionExport(t *testing.T) {
	pv := &app.ExportPreview{Tool: "claude", Account: domain.Account{Name: "default"}, Output: "s.copysse", ForOther: true,
		Plan:    &app.ExportPlan{Sessions: []domain.Session{{ID: "a", Title: "t\x1b", Size: 5}}, Warnings: []domain.Warning{{Code: domain.WarnShare, Text: "x"}}},
		Share:   &app.ShareStats{Memory: 2, Identity: 1, Other: map[string]int{"tipo": 3}},
		Secrets: []domain.SecretCount{{Kind: domain.SecretAWS, Count: 4}}}
	d, ws := SessionExport(&app.ExportResult{Preview: pv, Bundle: &app.BundleInfo{Path: "/x/s.copysse", Size: 9}})
	if d.Path != "/x/s.copysse" || d.Size != 9 || !d.Share || d.Hidden.Memory != 2 || d.Hidden.Other["tipo"] != 3 || d.Chats[0].Title != "t?" ||
		len(d.Secrets) != 1 || len(ws) != 1 {
		t.Errorf("%+v %+v", d, ws)
	}
	nc := &app.NeedsConfirmation{Preview: pv, Missing: []domain.Confirmation{{ID: domain.ConfirmCreate}}}
	p := encode(t, Failure("session export", nc))["preview"].(map[string]any)
	if p["kind"] != "export" || p["export"].(map[string]any)["hidden"].(map[string]any)["identity"] != 1.0 || p["warnings"] == nil {
		t.Errorf("vista previa: %v", p)
	}
	pv.Share = &app.ShareStats{Unchecked: true}
	if d := exportOf(pv); !d.Unchecked || d.Hidden != nil {
		t.Errorf("sin revisar: %+v", d)
	}
	if d := exportOf(&app.ExportPreview{Plan: pv.Plan}); d.Share || d.Hidden != nil || d.Secrets != nil {
		t.Errorf("para los propios equipos: %+v", d)
	}
}

package jsonv1

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestServerShowJSON fija la forma de server show, --versions y chat rm, y
// que todo lo que viene del servidor va saneado.
func TestServerShowJSON(t *testing.T) {
	at := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	me := domain.Member{Name: "mael", Device: "pc"}
	ch := app.HubStoredChat{Tool: "claude", ID: "x", Title: "T\x1b[2J", Project: domain.HubProject{Name: "web"}, Author: me, By: me,
		Rev: 2, Versions: 2, Size: 1, StoredSize: 3, PushedAt: at, Status: app.SyncUpToDate, LocalAccount: "default", CanRead: true,
		Keep: errors.New("de otro")}
	enc := func(data any) string {
		var b bytes.Buffer
		if err := Encode(&b, Envelope{OK: true, Cmd: "c", Data: data}); err != nil || strings.Contains(b.String(), "\x1b") {
			t.Fatalf("%v %s", err, b.String())
		}
		return b.String()
	}
	const chat = `{"tool":"claude","id":"x","title":"T?[2J","project":{"name":"web"},"author":"mael@pc","by":"mael@pc","parent":null,` +
		`"rev":2,"ref":"claude:x@2","versions":2,"size":1,"stored_size":3,"pushed_at":"2026-11-29T10:00:00Z","status":"up_to_date","local_account":"default","can_read":true,"can_remove":false,"keep":"de otro"}`
	got := enc(ServerShow(&app.ServerShowResult{Server: domain.Server{Name: "vps", Target: "u@h"}, Spaces: []app.HubSpaceContent{
		{Server: "vps", Space: "personal", Rev: 4, Size: 3, Chats: []app.HubStoredChat{ch}},
		{Server: "g", Space: "acme", Team: true, Err: app.ErrNotConnected}}}))
	want := `"data":{"server":"vps","target":"u@h","working":{"handoffs":[]},"stored":[{"server":"vps","space":"personal","team":false,"encrypted":true,` +
		`"rev":4,"size":3,"chats":[` + chat + `]},{"server":"g","space":"acme","team":true,"encrypted":true,"rev":0,"size":0,"chats":[],` +
		`"error":{"code":"not_connected","text":"este equipo no está conectado a ese espacio"}}],"accounts":{"deliveries":[]}}`
	if !strings.Contains(got, want) {
		t.Fatalf("server show:\n%s\nquiero\n%s", got, want)
	}
	bad := ch
	bad.Status, bad.Note, bad.Parent = app.SyncUnknown, "n\x1b", &domain.ChatParent{ID: "p", Rev: 1}
	got = enc(ChatVersions(&app.HubChatVersions{Server: "vps", Space: "personal", Chat: bad,
		Versions: []app.HubChatVersion{{N: 2, PushedAt: at, By: me, Size: 1, ToolVersion: "2.1"}}}))
	if !strings.Contains(got, `"versions":[{"n":2,"pushed_at":"2026-11-29T10:00:00Z","by":"mael@pc","size":1,"tool_version":"2.1","with_memory":false}]`) ||
		!strings.Contains(got, `"parent":{"id":"p","rev":1}`) || !strings.Contains(got, `"status":"unknown","note":"n`) {
		t.Fatalf("versiones: %s", got)
	}
	d, ws := ChatRemove(&app.ChatRemoveResult{Server: "vps", Space: "personal", Rev: 5, DryRun: true, Freed: 3, Preview: &app.ChatRemovePreview{
		Space: "acme", Team: true, Chats: []app.HubStoredChat{ch}, Freed: 3, Warnings: []domain.Warning{{Code: domain.WarnOnlyCopy, Text: "x"}}}})
	if got = enc(d); !strings.Contains(got, `"removed":[],"freed":3,"dry_run":true,"preview":{"kind":"server_chat_rm"`) ||
		!strings.Contains(got, `"team":"acme","stored":[`) || len(ws) != 1 {
		t.Fatalf("chat rm: %s", got)
	}
	for err, code := range map[error]string{app.ErrChatChanged: "chat_changed", app.ErrChatHandedOff: "chat_handed_off", app.ErrNotMine: "not_mine"} {
		if ErrorCode(err) != code || ExitCode(err) != ExitError {
			t.Errorf("%v: %s", err, ErrorCode(err))
		}
	}
	if !errors.Is(app.ErrObjectGone, app.ErrIntegrity) {
		t.Fatal("un objeto que falta sigue siendo de integridad")
	}
}

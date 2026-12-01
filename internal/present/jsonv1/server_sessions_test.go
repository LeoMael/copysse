package jsonv1

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestServerSessionsJSON: las listas salen siempre ([]), los textos saneados y
// el proceso con su referencia solo si se puede atar.
func TestServerSessionsJSON(t *testing.T) {
	empty := asJSON(t, ServerSessions(&app.ServerSessionsResult{Missing: app.MissingCopysse, Copysse: app.CopysseThere{State: app.CopysseMissing}}))
	for _, want := range []string{`"handoffs":[]`, `"sessions":[]`, `"processes":[]`, `"missing":"no_copysse"`, `"installed":false`, `"outdated":false`} {
		if !strings.Contains(empty, want) {
			t.Errorf("falta %s en %s", want, empty)
		}
	}
	at := time.Unix(1764500000, 0).UTC()
	r := &app.ServerSessionsResult{Server: domain.Server{Name: "vps"}, Copysse: app.CopysseThere{State: app.CopysseUnknown},
		Handoffs:  []app.RemoteHandoff{{HandoffThere: domain.HandoffThere{ID: "h", From: "a@b\x1b[0m"}}},
		Sessions:  []app.RemoteChat{{RemoteSession: domain.RemoteSession{ID: "x", Title: "\x1b[1mt", Open: &domain.RemoteProc{PID: 77, Cwd: "/w"}}}},
		Processes: []domain.RemoteProc{{Tool: "codex", PID: 78, Started: at}}, HandoffsErr: app.ErrRemoteOld}
	s := asJSON(t, ServerSessions(r))
	for _, want := range []string{`"outdated":null`, `"state":"unknown"`, `"here":false`, `"ref":"codex:78@1764500000"`, `"open":{"pid":77,"cwd":"/w"}`,
		`"handoffs_error":{"code":"env_incomplete"`} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %s en %s", want, s)
		}
	}
	if strings.Contains(s, `\u001b`) {
		t.Fatalf("sin sanear: %s", s)
	}
	p := r.Processes[0]
	stop := PreviewOf(&app.ServerStopPreview{Proc: &p})
	if stop == nil || stop.Kind != "server_stop" || stop.ServerSession.Ref != "codex:78@1764500000" {
		t.Fatalf("%+v", stop)
	}
	if rm := PreviewOf(&app.ServerSessionRmPreview{Chat: r.Sessions[0]}); rm == nil || rm.Kind != "server_session_rm" || rm.ServerSession.Session == nil {
		t.Fatalf("%+v", rm)
	}
	if h := PreviewOf(&app.ServerStopPreview{Handoff: &r.Handoffs[0], Chat: &r.Sessions[0]}); h.ServerSession.Handoff == nil {
		t.Fatalf("%+v", h)
	}
}

// TestServerCheckJSON: los datos van también en el fallo de server check, y no
// en el de otra orden que no lo miró todo.
func TestServerCheckJSON(t *testing.T) {
	st := &app.ServerStatus{User: "copysse", Dedicated: true, Copysse: app.CopysseThere{Path: "/x", Version: "v0.3.1", Here: "v0.4.0",
		State: app.CopysseOutdated}, Agents: map[string]string{"claude": "2.1", "codex": ""}, Tmux: "tmux 3.4", FreeKB: 2}
	s := asJSON(t, Failure("server check", &app.CheckFailed{First: "x", Status: st}))
	for _, want := range []string{`"copysse":{"installed":true,"path":"/x","version":"v0.3.1","here":"v0.4.0","outdated":true,"state":"outdated"}`,
		`"user":{"name":"copysse","dedicated":true,"can_root":false}`, `"agents":{"claude":"2.1","codex":""}`, `"tmux":"tmux 3.4"`, `"git":""`, `"free":2048`} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %s en %s", want, s)
		}
	}
	st.FreeKB = -1
	if s := asJSON(t, ServerCheck(&app.ServerCheckResult{Status: st})); strings.Contains(s, `"free"`) {
		t.Fatalf("no se sabe: %s", s)
	}
	if s := asJSON(t, Failure("handoff", &app.CheckFailed{First: "x"})); strings.Contains(s, `"user"`) {
		t.Fatalf("sin datos: %s", s)
	}
	if ErrorCode(app.ErrProcessChanged) != "process_changed" || ExitCode(app.ErrRemoteOld) != ExitEnvIncomplet {
		t.Fatal("códigos")
	}
	d := asJSON(t, AccountRemove(&app.AccountRemoveResult{Server: "vps", Delivery: app.DeliveryLine{Delivery: domain.HubDelivery{ID: "dn-1"}}}))
	if !strings.Contains(d, `"passphrase":false`) {
		t.Fatal(d)
	}
	if s := asJSON(t, Device(domain.Device{Name: "pc"}, "")); !strings.Contains(s, `"aliases":[]`) {
		t.Fatal(s)
	}
}

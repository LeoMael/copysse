package jsonv1

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestHandoffJSON(t *testing.T) {
	srv := domain.Server{Name: "vps", Target: "copysse@vps"}
	pv := &app.HandoffPreview{Server: srv, Tool: domain.ToolClaude, Chat: "c", Snapshot: domain.SnapshotGit, Auth: "token",
		Work: "web-abcdef", Tmux: "copysse-claude-web-abcdef", Checks: []app.DoctorCheck{{Level: app.CheckOK, Kind: "ssh", Msg: "ok"}}}
	pv.History, pv.Ignored = true, []string{".env\x1b[0m"}
	d, _ := Handoff(&app.HandoffResult{DryRun: true, Preview: pv})
	if ig := d.Preview.Handoff.Ignored; len(ig) != 1 || !strings.HasPrefix(ig[0], ".env") || strings.Contains(ig[0], "\x1b") {
		t.Fatalf("ignored: %v", ig)
	}
	if !d.DryRun || d.Preview == nil || d.Preview.Handoff.WorkDir != "~/copysse-work/web-abcdef" || len(d.Preview.Handoff.Checks) != 1 ||
		!d.History || !d.Preview.Handoff.History {
		t.Fatalf("dry-run: %+v", d)
	}
	rec := domain.HandoffRecord{ID: "h-1", Server: "vps", Tool: domain.ToolClaude, Chat: "c", Tmux: "copysse-x", Auth: "none",
		Snapshot: domain.Snapshot{Kind: domain.SnapshotGit, Commit: strings.Repeat("a", 40)}}
	d, _ = Handoff(&app.HandoffResult{Record: rec, Attach: []string{"ssh"}, Preview: pv})
	if d.ID != "h-1" || d.Snapshot != rec.Snapshot.Commit || len(d.Attach) != 1 {
		t.Fatalf("handoff: %+v", d)
	}
	st := HandoffStatus([]app.HandoffLine{{Record: rec, Live: domain.HandoffLive{State: "running", Changes: 2}}})
	if len(st.Handoffs) != 1 || st.Handoffs[0].State != "running" || st.Handoffs[0].Changes != 2 {
		t.Fatalf("status: %+v", st)
	}
	if empty := HandoffStatus(nil); empty.Handoffs == nil {
		t.Fatal(`"handoffs" es [] si no hay`)
	}
	res := &app.HandoffBackResult{Record: rec, Merge: domain.MergeResult{Applied: 7, Conflicts: []string{"go.sum"}}, Chat: "replaced"}
	e := Failure("handoff back", &app.HandoffConflicts{Result: res})
	if e.Error.Code != "conflicts" || ExitCode(&app.HandoffConflicts{Result: res}) != ExitConflicts {
		t.Fatalf("conflictos: %+v", e)
	}
	if b, ok := e.Data.(HandoffBackData); !ok || b.Applied != 7 || b.Conflicts[0] != "go.sum" || b.Held == nil {
		t.Fatalf("datos (held es [] si no hay): %+v", e.Data)
	}
	res.Merge.Held = []string{".npmrc\x1b[31m"}
	if b := HandoffBack(res); len(b.Held) != 1 || strings.Contains(b.Held[0], "\x1b") {
		t.Fatalf("held: %+v", b.Held)
	}
	res.Merge.Written, res.Merge.HeldDir = "refs/copysse/escrito/h-1/2", "/estado/retenidos/h-1"
	res.Merge.SensitiveRef = "refs/copysse/sensibles/h-1"
	if b := HandoffBack(res); b.WrittenRef != res.Merge.Written || b.HeldDir != res.Merge.HeldDir ||
		b.SensitiveRef != res.Merge.SensitiveRef {
		t.Fatalf("written_ref, held_dir y sensitive_ref: %+v", b)
	}
	if ErrorCode(app.ErrChatOpen) != "chat_open" || ExitCode(&app.CheckFailed{Busy: true}) != ExitBusy {
		t.Fatal("códigos")
	}
	checkFailureJSON(t)
	bp := PreviewOf(&app.HandoffBackPreview{Record: rec, Server: srv, Clean: true})
	if bp.Kind != "handoff_back" || !*bp.Handoff.Cleanup {
		t.Fatalf("vista previa de back: %+v", bp)
	}
}

// checkFailureJSON: el fallo de una comprobación de handoff trae lo que no
// viajaría y, en fix, la pista entera para la terminal; ya en marcha y con
// otro fallo, es el código 6.
func checkFailureJSON(t *testing.T) {
	t.Helper()
	checks := []app.DoctorCheck{{Level: app.CheckFail, Kind: "tmux", Msg: "hace falta tmux 2.0"},
		{Level: app.CheckFail, Kind: app.CheckBusy, Msg: "ya hay uno", CLIHint: "tráelo de vuelta o usa --replace"},
		{Level: app.CheckWarn, Kind: "sudo", Msg: "PELIGRO", Detail: "usa un usuario dedicado sin sudo", CLIHint: ": copysse server setup ADMIN@HOST"}}
	cf := &app.CheckFailed{Checks: checks, First: checks[0].Msg, Busy: true, Ignored: []string{".env"}}
	e := Failure("handoff", cf)
	d, ok := e.Data.(ServerCheckData)
	if !ok || len(d.Ignored) != 1 || d.Checks[1].Fix != "tráelo de vuelta o usa --replace" ||
		d.Checks[2].Fix != "usa un usuario dedicado sin sudo: copysse server setup ADMIN@HOST" {
		t.Fatalf("datos del fallo: %+v", e.Data)
	}
	if ExitCode(cf) != ExitEnvIncomplet || e.Error.Code != "env_incomplete" {
		t.Fatalf("ya en marcha y con otro fallo: %d %s", ExitCode(cf), e.Error.Code)
	}
}

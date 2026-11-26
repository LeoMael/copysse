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
	d, _ := Handoff(&app.HandoffResult{DryRun: true, Preview: pv})
	if !d.DryRun || d.Preview == nil || d.Preview.Handoff.WorkDir != "~/copysse-work/web-abcdef" || len(d.Preview.Handoff.Checks) != 1 {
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
	if b, ok := e.Data.(HandoffBackData); !ok || b.Applied != 7 || b.Conflicts[0] != "go.sum" {
		t.Fatalf("datos: %+v", e.Data)
	}
	if ErrorCode(app.ErrChatOpen) != "chat_open" || ExitCode(&app.CheckFailed{Busy: true}) != ExitBusy {
		t.Fatal("códigos")
	}
	bp := PreviewOf(&app.HandoffBackPreview{Record: rec, Server: srv, Clean: true})
	if bp.Kind != "handoff_back" || !*bp.Handoff.Cleanup {
		t.Fatalf("vista previa de back: %+v", bp)
	}
}

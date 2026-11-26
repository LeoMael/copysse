package present

import (
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func handoffText(l Lines) string { return strings.Join(l.Strings(), "\n") }

func TestHandoffRender(t *testing.T) {
	srv := domain.Server{Name: "vps", Target: "copysse@vps"}
	pv := &app.HandoffPreview{Server: srv, Project: "web", Root: "/p", Tool: domain.ToolClaude, Chat: "7f3c2a10-aaaa",
		Title: "Arreglar\x1b[31m", Snapshot: domain.SnapshotGit, Changes: 3, Files: []string{".env"}, Auth: domain.HandoffAuthToken,
		Account: "default", Work: "web-abcdef", Tmux: "copysse-claude-web-abcdef",
		Checks:   []app.DoctorCheck{{Level: app.CheckWarn, Kind: "ignored", Msg: "no se llevan: .env.local"}},
		Warnings: []domain.Warning{{Code: domain.WarnHandoffLogin, Text: "inicia sesión allí"}}}
	s := handoffText(Preview(pv))
	for _, want := range []string{"Pasar el trabajo a vps", "3 archivos", "~/copysse-work/web-abcdef", "Se llevan también", "llave de acceso",
		"no se llevan", "inicia sesión allí"} {
		if !strings.Contains(s, want) {
			t.Errorf("vista previa sin %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "\x1b") {
		t.Error("sin sanear")
	}
	pv.Snapshot, pv.Auth = domain.SnapshotRsync, domain.HandoffAuthNone
	if s := handoffText(HandoffPreview(pv)); !strings.Contains(s, "árbol entero") || !strings.Contains(s, "No va ninguna cuenta") {
		t.Errorf("rsync:\n%s", s)
	}
	res := &app.HandoffResult{Record: domain.HandoffRecord{ID: "h-1", Server: "vps", WorkDir: "/w"},
		Attach: []string{"ssh", "-t", "--", "copysse@vps", "tmux", "-L", "copysse", "attach", "-t", "copysse-x"}}
	if s := handoffText(HandoffResult(res)); !strings.Contains(s, "ssh -t -- copysse@vps tmux -L copysse attach") ||
		!strings.Contains(s, "handoff back --id h-1") {
		t.Errorf("resultado:\n%s", s)
	}
	if s := handoffText(HandoffResult(&app.HandoffResult{DryRun: true})); !strings.Contains(s, "simulación") {
		t.Error("dry-run")
	}
}

func TestHandoffStatusAndBack(t *testing.T) {
	now := time.Date(2026, 11, 24, 20, 0, 0, 0, time.UTC)
	rec := domain.HandoffRecord{ID: "h-1", Server: "vps", Project: "web", Tool: domain.ToolClaude, StartedAt: now.Add(-2 * time.Hour),
		Title: "t"}
	code := 3
	ls := []app.HandoffLine{
		{Record: rec, Live: domain.HandoffLive{State: domain.HandoffRunning, Changes: 5}, Attach: []string{"ssh"}},
		{Record: rec, Live: domain.HandoffLive{State: domain.HandoffStopped, ExitCode: &code}},
		{Record: rec, Live: domain.HandoffLive{State: domain.HandoffMissing}, Err: "sin conexión"},
	}
	s := handoffText(HandoffStatus(ls, now))
	for _, want := range []string{"en marcha desde hace 2 h", "5 archivos cambiados", "terminó (código 3)", "sin conexión"} {
		if !strings.Contains(s, want) {
			t.Errorf("status sin %q:\n%s", want, s)
		}
	}
	if s := handoffText(HandoffStatus(nil, now)); !strings.Contains(s, "ningún traspaso") {
		t.Error("vacío")
	}
	bp := &app.HandoffBackPreview{Record: rec, Server: domain.Server{Name: "vps"}, Live: domain.HandoffLive{Changes: 2}, Clean: true}
	if s := handoffText(Preview(bp)); !strings.Contains(s, "2 cambios") || !strings.Contains(s, "se borran del servidor") {
		t.Errorf("back:\n%s", s)
	}
	bp.Clean = false
	if s := handoffText(HandoffBackPreview(bp)); !strings.Contains(s, "keep-remote") {
		t.Errorf("keep-remote:\n%s", s)
	}
	br := &app.HandoffBackResult{Merge: domain.MergeResult{Applied: 4, Conflicts: []string{"a.txt"}, Branch: "copysse/vuelta-h-1",
		Backup: "refs/copysse/antes-de-volver/h-1"}, Chat: app.ChatForked, ForkID: "nuevo", Cleaned: true}
	s = handoffText(HandoffBackResult(br))
	for _, want := range []string{"4 archivos", "copysse/vuelta-h-1", "Conflicto: a.txt", "como nuevo", "Servidor limpio"} {
		if !strings.Contains(s, want) {
			t.Errorf("vuelta sin %q:\n%s", want, s)
		}
	}
}

// TestHandoffNoCLIHints: para la app, los planes y el resultado no nombran
// opciones ni órdenes de la CLI, y la vista previa solo trae lo que pide algo.
func TestHandoffNoCLIHints(t *testing.T) {
	o := PlanOptions{NoCLIHints: true}
	pv := &app.HandoffPreview{Server: domain.Server{Name: "vps", Target: "copysse@vps"}, Project: "web", Root: "/p",
		Tool: domain.ToolClaude, Chat: "7f3c2a10-aaaa", Title: "t", Snapshot: domain.SnapshotGit, Work: "web-abcdef",
		Checks: []app.DoctorCheck{{Level: app.CheckOK, Kind: "tmux", Msg: "tmux 3.4"},
			{Level: app.CheckWarn, Kind: "busy", Danger: true, Msg: "ya hay un traspaso: se reemplazará (--replace)"},
			{Level: app.CheckWarn, Kind: "ignored", Msg: "no se llevan: .env", Detail: "añádelos con --with-file RUTA (--accept with_file)"}}}
	s := handoffText(PreviewWith(pv, o))
	if strings.Contains(s, "--") || strings.Contains(s, "tmux 3.4") || !strings.Contains(s, "se reemplazará") ||
		!strings.Contains(s, "no se llevan: .env") {
		t.Errorf("vista previa para la app:\n%s", s)
	}
	bp := &app.HandoffBackPreview{Record: domain.HandoffRecord{ID: "h-1", RemoteAccount: "default"}, Server: domain.Server{Name: "vps"}}
	if s := handoffText(PreviewWith(bp, o)); strings.Contains(s, "keep-remote") || !strings.Contains(s, "se queda como está") {
		t.Errorf("vuelta sin limpiar:\n%s", s)
	}
	bp.Clean, bp.KeepAuth = true, true
	if s := handoffText(HandoffBackPreview(bp)); !strings.Contains(s, "llave de acceso se queda instalada en la cuenta default") ||
		strings.Contains(s, "la conversación y la llave") {
		t.Errorf("--keep-auth:\n%s", s)
	}
	res := &app.HandoffResult{Record: domain.HandoffRecord{ID: "h-1", Server: "vps"}, Attach: []string{"ssh", "vps"}}
	if s := handoffText(HandoffResultWith(res, o)); strings.Contains(s, "copysse handoff") || !strings.Contains(s, "Inicio → En el servidor") {
		t.Errorf("resultado para la app:\n%s", s)
	}
	if got := WithoutCLIFlags("se subirá al pasar el trabajo (--install-copysse)"); got != "se subirá al pasar el trabajo" {
		t.Errorf("WithoutCLIFlags = %q", got)
	}
}

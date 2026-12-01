package present

import (
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// TestServerSessionsText: dice de qué equipo es cada traspaso, qué falta y
// nunca deja pasar secuencias de control; en la app, sin órdenes de la CLI.
func TestServerSessionsText(t *testing.T) {
	at := time.Unix(1764500000, 0)
	r := &app.ServerSessionsResult{Server: domain.Server{Name: "vps", Target: "c@vps"},
		Handoffs: []app.RemoteHandoff{{HandoffThere: domain.HandoffThere{ID: "h-20261130-1200-abcd", Tool: "claude", Work: "web-0a1b2c",
			From: "mael@\x1b[31mportátil", Live: domain.HandoffLive{State: domain.HandoffRunning, Changes: 1}}, Attach: []string{"ssh"}}},
		Sessions: []app.RemoteChat{{RemoteSession: domain.RemoteSession{Tool: "claude", Account: "dos", ID: "7f3c2a10-1b2c-4d3e-8f40-5a6b7c8d9e0f",
			Title: "x\x1b]0;y\x07", Open: &domain.RemoteProc{Tool: "claude", PID: 77, Started: at}}}},
		Processes: []domain.RemoteProc{{Tool: "codex", PID: 78, Cwd: "/w", Started: at}}, Truncated: true}
	s := hubText(ServerSessions(r, PlanOptions{}))
	for _, want := range []string{"solo se trae desde él", "server session attach h-20261130-1200-abcd", "1 cambio", "ref claude:77@1764500000",
		"cuenta dos", "codex · pid 78", "Hay más"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en:\n%s", want, s)
		}
	}
	if strings.ContainsAny(s, "\x1b\x07") {
		t.Fatalf("sin sanear: %q", s)
	}
	if s := hubText(ServerSessions(r, PlanOptions{NoCLIHints: true, Hints: HintDesktop})); strings.Contains(s, "copysse server") {
		t.Fatalf("la app no nombra la CLI:\n%s", s)
	}
	for missing, want := range map[string]string{app.MissingCopysse: "no está en el servidor", app.OldCopysse: "es antiguo"} {
		s := hubText(ServerSessions(&app.ServerSessionsResult{Missing: missing, SessionsErr: errors.New("x")}, PlanOptions{}))
		if !strings.Contains(s, want) || !strings.Contains(s, "--install-copysse") {
			t.Errorf("%s: %s", missing, s)
		}
	}
	p := r.Processes[0]
	if s := hubText(Preview(&app.ServerStopPreview{Proc: &p, Chat: &r.Sessions[0]})); !strings.Contains(s, "codex:78@1764500000") {
		t.Errorf("parar un proceso: %s", s)
	}
	if s := hubText(Preview(&app.ServerStopPreview{Handoff: &r.Handoffs[0]})); !strings.Contains(s, "h-20261130-1200-abcd") {
		t.Errorf("parar un traspaso: %s", s)
	}
	if s := hubText(Preview(&app.ServerSessionRmPreview{Chat: r.Sessions[0]})); !strings.Contains(s, "papelera") {
		t.Errorf("borrar: %s", s)
	}
	for _, ls := range []Lines{ServerStopResult(&app.ServerStopResult{Server: "vps", Ref: "r"}), ServerAttach(&r.Handoffs[0]),
		ServerSessionRmResult(&app.ServerSessionRmResult{Preview: &app.ServerSessionRmPreview{}}),
		ServerSessionRmResult(&app.ServerSessionRmResult{DryRun: true}), AccountRemoveResult(&app.AccountRemoveResult{DryRun: true}),
		AccountRemoveResult(&app.AccountRemoveResult{Server: "vps"}), DeviceLines(domain.Device{Name: "pc", Aliases: []string{"a"}}, "a")} {
		if len(ls) == 0 || ls[0].Text == "" {
			t.Errorf("vacío: %+v", ls)
		}
	}
}

// TestDeliveryText: una entrega sin frase se dice en todas partes.
func TestDeliveryText(t *testing.T) {
	d := &domain.HubDelivery{ID: domain.NewDeliveryID("1", true), Tool: "claude", ExpiresAt: time.Now().Add(time.Hour)}
	push := &app.HubAccountPreview{Action: app.AuthHubPush, Delivery: d}
	if s := hubText(Preview(push)); !strings.Contains(s, "SIN frase") || strings.Contains(s, "cifrada dos veces") {
		t.Errorf("subir: %s", s)
	}
	if s := hubText(AccountPushResult(&app.AccountPushResult{Delivery: *d})); !strings.Contains(s, "v0.4.0") {
		t.Errorf("subida: %s", s)
	}
	if s := hubText(Deliveries("vps", []app.DeliveryLine{{Delivery: *d, State: domain.DeliveryPending}})); !strings.Contains(s, "sin frase") {
		t.Errorf("registro: %s", s)
	}
	if s := hubText(Preview(&app.HubAccountPreview{Action: app.AuthHubRemove, Delivery: d})); !strings.Contains(s, "se borra la entrega") {
		t.Errorf("borrar: %s", s)
	}
	show := &app.ServerShowResult{Server: domain.Server{Name: "vps"}, Accounts: app.ServerAccounts{Deliveries: []app.DeliveryLine{{Delivery: *d}}},
		Skills: app.ServerSkills{List: &app.HubExtList{Exts: []app.HubExtLine{{Name: "revisar", RunsCode: true}}}}}
	if s := hubText(ServerShow(show, time.Now(), PlanOptions{})); !strings.Contains(s, "Cuentas:") || !strings.Contains(s, "revisar") ||
		!strings.Contains(s, "ejecuta código") {
		t.Errorf("show: %s", s)
	}
}

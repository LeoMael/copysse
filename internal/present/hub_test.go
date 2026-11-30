package present

import (
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func hubText(l Lines) string { return strings.Join(l.Strings(), "\n") }

func TestHubLines(t *testing.T) {
	srv := domain.Server{Name: "vps", Target: "u@h"}
	line := app.HubChatLine{Tool: "claude", ID: "0123456789", Title: "T\x1b]", Status: app.SyncDiverged, Project: domain.HubProject{Name: "web"}}
	pv := &app.HubPushPreview{Server: srv, Chats: []app.HubChatLine{line}, Behind: []app.HubChatLine{{Status: app.SyncServerNewer}}, Unchanged: 2}
	if s := hubText(Preview(pv)); !strings.Contains(s, "copia aparte") || strings.Contains(s, "\x1b") || !strings.Contains(s, "(sin título)") {
		t.Fatalf("push: %s", s)
	}
	if s := hubText(Preview(&app.HubPushPreview{Server: srv})); !strings.Contains(s, "al día") {
		t.Fatal(s)
	}
	pl := &app.HubPullPreview{Server: srv, Chats: []app.HubChatLine{line}, LocalNewer: []app.HubChatLine{line}}
	if s := hubText(Preview(pl)); !strings.Contains(s, "Se instalarán") || !strings.Contains(s, "push") {
		t.Fatal(s)
	}
	if s := hubText(Preview(&app.HubPullPreview{Server: srv})); !strings.Contains(s, "Nada") && !strings.Contains(s, "nada") {
		t.Fatal(s)
	}
	// R7: lo que se salta se ve, antes y después, con el motivo (saneado).
	sk := []app.HubSkippedChat{{Chat: line, Reason: "trae una subcarpeta que no es válida (\"x:y\")\x1b[2J"}}
	for _, s := range []string{hubText(Preview(&app.HubPullPreview{Server: srv, Skipped: sk})),
		hubText(PullResult(&app.PullResult{Skipped: sk}, domain.ShellSh))} {
		if !strings.Contains(s, "Se salta 01234567") || !strings.Contains(s, `"x:y"`) || strings.Contains(s, "\x1b") {
			t.Fatalf("saltadas: %s", s)
		}
	}
	fk := []app.ForkedChat{{ID: "0123456789", NewID: "n"}}
	if s := hubText(PushResult(&app.PushResult{Pushed: []app.PushedChat{{ID: "abc", Rev: 2}}, Forked: fk})); !strings.Contains(s, "✓ Subida abc") || strings.Contains(s, "versión 2") || !strings.Contains(s, "sigue entero") {
		t.Fatal(s)
	}
	res := &app.PullResult{Installed: []app.PulledChat{{ID: "x", Resume: []app.ResumeHint{{Argv: []string{"claude", "--resume", "x"}}}}}}
	if s := hubText(PullResult(res, domain.ShellSh)); !strings.Contains(s, "claude --resume x") {
		t.Fatal(s)
	}
	for _, s := range []string{hubText(PushResult(&app.PushResult{})), hubText(PullResult(&app.PullResult{}, "")),
		hubText(PushResult(&app.PushResult{DryRun: true})), hubText(PullResult(&app.PullResult{DryRun: true}, "")),
		hubText(HubList(&app.HubListResult{})), hubText(HubList(&app.HubListResult{Chats: []app.HubChatLine{line}}))} {
		if s == "" {
			t.Fatal("vacío")
		}
	}
	nc := &app.NeedsConfirmation{Missing: []domain.Confirmation{{ID: "purge", Danger: true}, {ID: "hub_push"}}}
	if s := hubText(NeedsConfirmation(nc)); !strings.Contains(s, "--accept purge") || !strings.Contains(s, "-y") {
		t.Fatal(s)
	}
}

func TestServerLines(t *testing.T) {
	srv := domain.Server{Name: "vps", Target: "copysse@h", Default: true}
	if s := hubText(ServerAddResult(&app.ServerAddResult{Server: srv, Created: true})); !strings.Contains(s, "no se guarda") {
		t.Fatal(s)
	}
	if s := hubText(ServerList(nil)); !strings.Contains(s, "server setup") || !strings.Contains(s, "server add") {
		t.Fatal(s)
	}
	if s := hubText(ServerList([]app.ServerEntry{{Server: srv, Spaces: []string{"personal"}}})); !strings.Contains(s, "por defecto") {
		t.Fatal(s)
	}
	if s := hubText(ServerRemoveResult(&app.ServerRemoveResult{Name: "vps", Purged: true, KeysFound: 1})); !strings.Contains(s, "borrado") {
		t.Fatal(s)
	}
	chk := &app.ServerCheckResult{Fixed: true, Checks: []app.DoctorCheck{{Level: app.CheckWarn, Danger: true, Msg: "PELIGRO", Detail: "arreglo"}}}
	if s := hubText(ServerChecks(chk)); !strings.Contains(s, "arreglo") || !strings.Contains(s, "corregidos") {
		t.Fatal(s)
	}
	if s := hubText(Preview(&app.ServerPreview{Server: srv, Purge: true})); !strings.Contains(s, "BORRARÁ") {
		t.Fatal(s)
	}
	if s := hubText(Preview(&app.ServerPreview{Checks: chk.Checks})); s == "" {
		t.Fatal("check")
	}
	sp := &app.ServerSetupPreview{Admin: "admin@h", Target: "copysse@h", User: "copysse", CreateKey: true, Sudo: app.SudoPassword, Command: "sudo -S"}
	if s := hubText(Preview(sp)); !strings.Contains(s, "root") || !strings.Contains(s, "copysse_ed25519") || !strings.Contains(s, "nunca en la línea") {
		t.Fatal(s)
	}
	sp.CreateKey, sp.Key = false, &app.SSHKey{Path: "/k.pub"}
	if s := hubText(Preview(sp)); !strings.Contains(s, "/k.pub") {
		t.Fatal(s)
	}
	r := &app.ServerSetupResult{Server: srv, Preview: sp, KeyCreated: true, Key: app.SSHKey{Path: "/k.pub"},
		Facts: &app.ProvisionFacts{Created: true}, Registered: &app.ServerAddResult{Server: srv}}
	if s := hubText(ServerSetupResult(r)); !strings.Contains(s, "creado") || !strings.Contains(s, "nunca como el administrador") {
		t.Fatal(s)
	}
	r.Facts, r.Registered, r.Existing = &app.ProvisionFacts{KeyAdded: false}, nil, true
	if s := hubText(ServerSetupResult(r)); !strings.Contains(s, "ya existía") || !strings.Contains(s, "ya estaba") {
		t.Fatal(s)
	}
}

func TestAccountLines(t *testing.T) {
	d := &domain.HubDelivery{ID: "d-1", Tool: "claude", Mode: domain.AuthToken, ExpiresAt: time.Now().Add(time.Hour), Keep: true,
		Uses: []domain.DeliveryUse{{At: time.Now()}}}
	push := &app.HubAccountPreview{Action: app.AuthHubPush, Delivery: d, Payload: app.PayloadInfo{Tool: "claude", Mode: domain.AuthCreds}}
	if s := hubText(Preview(push)); !strings.Contains(s, "dos veces") || !strings.Contains(s, "--keep") {
		t.Fatal(s)
	}
	if s := hubText(Preview(&app.HubAccountPreview{Action: app.AuthHubPull, Delivery: d})); !strings.Contains(s, "Instalar") {
		t.Fatal(s)
	}
	if s := hubText(AccountPushResult(&app.AccountPushResult{Delivery: *d})); !strings.Contains(s, "pull --account") {
		t.Fatal(s)
	}
	if s := hubText(AccountPullResult(&app.AccountPullResult{Delivery: *d})); !strings.Contains(s, "--keep") {
		t.Fatal(s)
	}
	d.Keep = false
	if s := hubText(AccountPullResult(&app.AccountPullResult{Delivery: *d})); !strings.Contains(s, "borró") {
		t.Fatal(s)
	}
	lines := []app.DeliveryLine{{Delivery: *d, State: domain.DeliveryPending}, {Delivery: *d, State: domain.DeliveryConsumed},
		{Delivery: *d, State: domain.DeliveryExpired}}
	if s := hubText(Deliveries("vps", lines)); !strings.Contains(s, "pendiente") || !strings.Contains(s, "caducada") || !strings.Contains(s, "usada por") {
		t.Fatal(s)
	}
	if s := hubText(Deliveries("vps", nil)); !strings.Contains(s, "No hay") {
		t.Fatal(s)
	}
}

package jsonv1

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Los JSON del grupo (§7): team init/join/ls, la vista previa de una subida
// al grupo (con los posibles secretos por tipo y recuento), la orden de rama
// de pull y server setup --team.
func TestTeamJSON(t *testing.T) {
	srv := domain.Server{Name: "vps-acme", Target: "copysse-acme@h", Team: "acme"}
	m := encode(t, Envelope{OK: true, Cmd: "team join", Data: Team(&app.TeamResult{Team: "acme", Server: srv,
		Member: domain.Member{Name: "ana", Device: "mbp"}, Members: 3, Chats: 12})})
	d := m["data"].(map[string]any)
	if d["team"] != "acme" || d["server"] != "vps-acme" || d["members"] != float64(3) || d["chats"] != float64(12) ||
		d["member"].(map[string]any)["name"] != "ana" {
		t.Fatalf("team join: %v", d)
	}
	m = encode(t, Envelope{OK: true, Cmd: "team ls", Data: TeamList([]app.TeamEntry{{Team: "acme", Server: "vps-acme", Joined: true,
		Members: []string{"mael", "ana"}, Chats: 2, Consent: true}, {Team: "otro", Server: "vps-otro"}})})
	teams := m["data"].(map[string]any)["teams"].([]any)
	if len(teams) != 2 || teams[0].(map[string]any)["consent"] != true || len(teams[1].(map[string]any)["members"].([]any)) != 0 {
		t.Fatalf("team ls: %v", teams)
	}
	pv := &app.HubPushPreview{Server: srv, Space: "acme", Team: true, Chats: []app.HubChatLine{{Tool: "claude", ID: "x",
		Title: "t", Modified: time.Unix(1700000000, 0), FirstPrompt: "hola",
		Secrets: []domain.SecretCount{{Kind: domain.SecretAWS, Count: 2}}}},
		Warnings: []domain.Warning{{Code: domain.WarnTeamShare, Text: "rutas"}}}
	m = encode(t, Failure("push", &app.NeedsConfirmation{Preview: pv, Missing: []domain.Confirmation{{ID: domain.ConfirmHubPush}}}))
	p := m["preview"].(map[string]any)
	chat := p["chats"].([]any)[0].(map[string]any)
	if p["team"] != "acme" || chat["first_message"] != "hola" || chat["modified"] != "2023-11-14T22:13:20Z" ||
		fmt.Sprint(chat["secrets"]) != "[map[count:2 kind:aws_key]]" || p["warnings"].([]any)[0].(map[string]any)["code"] != "team_share" {
		t.Fatalf("vista previa del grupo: %v", p)
	}
	data, _ := Pull(&app.PullResult{Installed: []app.PulledChat{{Tool: "claude", ID: "x", Fork: true,
		Resume: []app.ResumeHint{{Argv: []string{"claude", "--resume", "x", "--fork-session"}}}}}})
	if !data.Installed[0].Fork || strings.Join(data.Installed[0].Resume, " ") != "claude --resume x --fork-session" {
		t.Fatalf("pull con rama: %+v", data.Installed)
	}
	setup := ServerSetup(&app.ServerSetupResult{Server: srv, Preview: &app.ServerSetupPreview{Team: "acme", Member: "ana", Remove: true},
		Facts: &app.ProvisionFacts{Removed: true, Members: 2, Dropped: 1}})
	if setup.Team != "acme" || setup.Member != "ana" || !setup.MemberRemoved || setup.Members != 2 || setup.DroppedKeys != 1 {
		t.Fatalf("server setup --team: %+v", setup)
	}
	if ExitCode(fmt.Errorf("x: %w", app.ErrNoConsent)) != 1 || ErrorCode(app.ErrNoConsent) != "no_consent" ||
		ErrorCode(app.ErrHubExists) != "exists" {
		t.Fatal("códigos del grupo")
	}
	if l := ServerList([]app.ServerEntry{{Server: srv}}); l.Servers[0].Team != "acme" {
		t.Fatalf("server ls: %+v", l)
	}
}

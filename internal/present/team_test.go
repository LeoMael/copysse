package present

import (
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// La vista previa de una subida al grupo (§4.3): cada conversación con su
// fecha, su primer mensaje y sus posibles secretos (tipo y recuento), los
// avisos y lo que no va; nunca un valor.
func TestTeamPushPreview(t *testing.T) {
	pv := &app.HubPushPreview{Server: domain.Server{Name: "vps-acme", Target: "copysse-acme@h"}, Space: "acme", Team: true,
		Chats: []app.HubChatLine{{Tool: "claude", ID: "7f3c2a10-x", Title: "Arreglar", Status: app.SyncLocalOnly,
			Modified: time.Now(), FirstPrompt: "mira [posible secreto]",
			Secrets: []domain.SecretCount{{Kind: domain.SecretAWS, Count: 2}, {Kind: domain.SecretDotEnv, Count: 1}}}},
		Warnings: []domain.Warning{{Code: domain.WarnTeamShare, Text: domain.TeamShareText}}}
	got := hubText(Preview(pv))
	for _, want := range []string{"grupo acme", "Se subirán al grupo", "empieza: «mira [posible secreto]»",
		"posibles secretos: 2 llave de AWS (AKIA), 1 lectura de un .env", "No va la memoria", "podrán leer"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en:\n%s", want, got)
		}
	}
	pv.WithMemory = true
	if !strings.Contains(hubText(HubPushPreview(pv)), "el grupo podrá leerla") {
		t.Error("con --with-memory")
	}
}

func TestTeamLines(t *testing.T) {
	srv := domain.Server{Name: "vps-acme", Target: "copysse-acme@h", Team: "acme"}
	pv := &app.TeamPreview{Action: app.TeamActionInit, Server: srv, Team: "acme", Member: domain.Member{Name: "mael", Device: "pc"}}
	if got := hubText(Preview(pv)); !strings.Contains(got, "Crear el grupo acme") || !strings.Contains(got, "mael@pc") {
		t.Fatal(got)
	}
	r := &app.TeamResult{Team: "acme", Server: srv, Member: domain.Member{Name: "mael", Device: "pc"}, Created: true, Members: 1}
	if got := hubText(TeamResult(r)); !strings.Contains(got, "Estás en el grupo acme") || !strings.Contains(got, "no se guarda") {
		t.Fatal(got)
	}
	got := hubText(TeamList([]app.TeamEntry{{Team: "acme", Server: "vps-acme", Joined: true, Members: []string{"mael"}},
		{Team: "otro", Server: "vps-otro"}}))
	if !strings.Contains(got, "sin consentimiento") || !strings.Contains(got, "copysse team join otro") {
		t.Fatal(got)
	}
	sp := &app.ServerSetupPreview{Admin: "admin@h", Target: "copysse-acme@h", User: "copysse-acme", Team: "acme", Member: "ana",
		Remove: true, Command: "ssh … setup team"}
	if got := hubText(Preview(sp)); !strings.Contains(got, "QUITAR la llave del miembro ana") || !strings.Contains(got, "puerta") {
		t.Fatal(got)
	}
	res := &app.ServerSetupResult{Server: srv, Preview: sp, Facts: &app.ProvisionFacts{Removed: true, Members: 2}}
	if got := hubText(ServerSetupResult(res)); !strings.Contains(got, "ana ya no puede entrar") || !strings.Contains(got, "2 llaves") {
		t.Fatal(got)
	}
	fork := &app.PullResult{Installed: []app.PulledChat{{ID: "x", By: domain.Member{Name: "ana", Device: "mbp"}, Fork: true,
		Resume: []app.ResumeHint{{Argv: []string{"claude", "--resume", "x", "--fork-session"}}}}}}
	if got := hubText(PullResult(fork, domain.ShellSh)); !strings.Contains(got, "Es de ana@mbp: síguela como rama tuya") ||
		!strings.Contains(got, "--fork-session") {
		t.Fatal(got)
	}
}

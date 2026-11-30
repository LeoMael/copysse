package present

import (
	"errors"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func storedFixture() app.HubStoredChat {
	me := domain.Member{Name: "mael", Device: "pc"}
	return app.HubStoredChat{Tool: "claude", ID: "0123456789ab", Title: "T\x1b[2J", Project: domain.HubProject{Name: "web"},
		Author: domain.Member{Name: "ana", Device: "mbp\x1b"}, By: me, Parent: &domain.ChatParent{ID: "ffffffff-1", Rev: 2},
		Rev: 4, Versions: 3, Size: 10, StoredSize: 2048, PushedAt: time.Now(), Status: app.SyncUnknown, Note: "está en 2 proyectos"}
}

func TestServerShowLines(t *testing.T) {
	hint := app.WithSteps(errors.New("falla: usa «copysse server add»"), "falla", app.StepServers)
	r := &app.ServerShowResult{Server: domain.Server{Name: "vps", Target: "u@h"}, Working: app.ServerWork{Err: hint},
		Spaces: []app.HubSpaceContent{{Space: "personal", Chats: []app.HubStoredChat{storedFixture(), {}}},
			{Space: "acme", Team: true, Server: "vps-acme", Err: hint}}}
	s := hubText(ServerShow(r, time.Now(), PlanOptions{}))
	for _, want := range []string{"Trabajando allí", "Tu espacio personal: 2 conversaciones", "3 versiones · 2 KB", "rama de ffffffff",
		"la creó ana@mbp", "No se pudo comparar", "está en 2 proyectos", "Grupo acme (vps-acme)", "✗ No se pudo leer", "(sin título)"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en\n%s", want, s)
		}
	}
	if strings.Contains(s, "\x1b") || !strings.Contains(s, "copysse server add") {
		t.Fatal(s)
	}
	if s := hubText(ServerShow(r, time.Now(), PlanOptions{Hints: HintDesktop, NoCLIHints: true})); strings.Contains(s, "copysse ") {
		t.Fatalf("la app no nombra la CLI:\n%s", s)
	}
	if s := hubText(ServerShow(&app.ServerShowResult{Server: domain.Server{Name: "vps"}}, time.Now(), PlanOptions{})); !strings.Contains(s, "(nada)") {
		t.Fatal(s)
	}
	vs := &app.HubChatVersions{Server: "vps", Space: "personal", Chat: storedFixture(),
		Versions: []app.HubChatVersion{{N: 4, By: domain.Member{Name: "mael", Device: "pc"}, WithMemory: true}}}
	if s := hubText(ChatVersions(vs)); !strings.Contains(s, "n.º 4 (la última)") || !strings.Contains(s, "memoria") || strings.Contains(s, "\x1b") {
		t.Fatal(s)
	}
}

func TestChatRemoveLines(t *testing.T) {
	pv := &app.ChatRemovePreview{Server: domain.Server{Name: "vps", Target: "u@h"}, Space: "acme", Team: true, Freed: 2048,
		Chats: []app.HubStoredChat{storedFixture()}, Warnings: []domain.Warning{{Code: domain.WarnOnlyCopy, Text: "única\x1b copia"}}}
	s := hubText(Preview(pv))
	for _, want := range []string{"Se borrarán del servidor", "grupo acme", "Se liberan 2 KB", "personas del grupo", "única"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en\n%s", want, s)
		}
	}
	if strings.Contains(s, "\x1b") || strings.Contains(s, "copysse ") || !strings.Contains(s, "referencia: claude:0123456789ab@4") {
		t.Fatal(s)
	}
	if s := hubText(PreviewWith(pv, PlanOptions{NoCLIHints: true, Hints: HintDesktop})); strings.Contains(s, "referencia:") {
		t.Fatalf("la app no necesita las referencias:\n%s", s)
	}
	nc := &app.NeedsConfirmation{Preview: pv, Missing: []domain.Confirmation{{ID: domain.ConfirmServerChatRm, Danger: true}}}
	if s := hubText(NeedsConfirmation(nc)); !strings.Contains(s, "--accept server_chat_rm y estas referencias: claude:0123456789ab@4") {
		t.Fatal(s)
	}
	done := storedFixture()
	done.Status = app.SyncLocalOnly
	r := &app.ChatRemoveResult{Server: "vps", Removed: []app.HubStoredChat{done}, Freed: 1}
	if s := hubText(ChatRemoveResult(r)); !strings.Contains(s, "Borrada del servidor 01234567") || !strings.Contains(s, "Solo aquí") {
		t.Fatal(s)
	}
	if s := hubText(ChatRemoveResult(&app.ChatRemoveResult{DryRun: true})); !strings.Contains(s, "simulación") {
		t.Fatal(s)
	}
}

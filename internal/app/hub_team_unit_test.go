package app

import (
	"strings"
	"testing"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// expTool es una herramienta del servidor experimental (como agy).
type expTool struct{ hubFullTool }

func (expTool) ID() domain.ToolID                                    { return domain.ToolAgy }
func (expTool) DisplayName() string                                  { return "Antigravity" }
func (expTool) Experimental() bool                                   { return true }
func (expTool) ForkArgs(domain.Account, string) ([]string, []string) { return nil, nil }

// forkTool es hubFullTool con la orden de rama nativa.
type forkTool struct{ hubFullTool }

func (forkTool) ForkArgs(_ domain.Account, id string) ([]string, []string) {
	return []string{"claude", "--resume", id, "--fork-session"}, []string{"X=1"}
}

// §3: una herramienta experimental se sube con WarnExperimental y, al
// bajarla, se pide antes la confirmación de peligro experimental. Sin -t no
// entra en la selección de herramientas.
func TestHubExperimental(t *testing.T) {
	exp := expTool{hubFullTool{newFullTool()}}
	h := &Hub{d: HubDeps{Tools: apptest.Source[Tool]{hubFullTool{newFullTool()}, exp}}}
	ws := h.experimentalWarnings([]domain.ToolID{domain.ToolClaude, domain.ToolAgy}, "push")
	if len(ws) != 1 || ws[0].Code != domain.WarnExperimental || !strings.Contains(ws[0].Text, "Antigravity") {
		t.Fatalf("push: %+v", ws)
	}
	if ws := h.experimentalWarnings([]domain.ToolID{domain.ToolAgy}, "pull"); !strings.Contains(ws[0].Text, "misma cuenta") {
		t.Fatalf("pull: %+v", ws)
	}
	v := &view{srv: domain.Server{Name: "vps"}}
	asks := h.pullAsks(v, &HubPullPreview{Chats: []HubChatLine{{Tool: domain.ToolAgy}, {Tool: domain.ToolAgy}}})
	if len(asks) != 2 || asks[1].ID != domain.ConfirmExperimental || !asks[1].Danger {
		t.Fatalf("pull pide experimental: %+v", asks)
	}
	if asks := h.pullAsks(v, &HubPullPreview{Chats: []HubChatLine{{Tool: domain.ToolClaude}}}); len(asks) != 1 {
		t.Fatalf("sin experimentales: %+v", asks)
	}
	if all, err := h.hubTools(""); err != nil || len(all) != 1 || all[0].ID() != domain.ToolClaude {
		t.Fatalf("sin -t no entra la experimental: %v %v", all, err)
	}
	if one, err := h.hubTools(domain.ToolAgy); err != nil || len(one) != 1 {
		t.Fatalf("con -t agy sí: %v %v", one, err)
	}
}

// §4.2: en un grupo, un chat cuya última versión subió otra persona u otro
// equipo se sigue con la orden de rama; uno propio, o cualquiera del
// espacio personal, con la de reanudar.
func TestContinueHints(t *testing.T) {
	h := &Hub{d: HubDeps{Tools: apptest.Source[Tool]{forkTool{hubFullTool{newFullTool()}}},
		Me: func() domain.Member { return domain.Member{Name: "mael", Device: "pc"} }}}
	me := domain.Member{Name: "mael", Device: "pc"}
	chat := func(by domain.Member) *domain.HubChat {
		return &domain.HubChat{Tool: domain.ToolClaude, ID: "x", Revs: []domain.HubChatRev{{N: 1, By: by}}}
	}
	resume := []ResumeHint{{SessionID: "x", Cwd: "/p", Argv: []string{"claude", "--resume", "x"}}}
	team := &view{team: true, state: domain.SyncState{Team: &domain.TeamConsent{Member: me}}}
	got, fork := h.continueHints(team, chat(domain.Member{Name: "ana", Device: "mbp"}), domain.Account{}, resume)
	if !fork || strings.Join(got[0].Argv, " ") != "claude --resume x --fork-session" || got[0].Cwd != "/p" || got[0].Env[0] != "X=1" {
		t.Fatalf("ajeno: %+v %v", got, fork)
	}
	for name, c := range map[string]struct {
		v  *view
		by domain.Member
	}{"propio": {team, me}, "otro equipo personal": {&view{}, domain.Member{Name: "mael", Device: "portatil"}}} {
		if got, fork := h.continueHints(c.v, chat(c.by), domain.Account{}, resume); fork || got[0].Argv[1] != "--resume" ||
			len(got[0].Argv) != 3 {
			t.Errorf("%s: %+v %v", name, got, fork)
		}
	}
	if _, fork := h.continueHints(team, chat(domain.Member{Name: "mael", Device: "portatil"}), domain.Account{}, resume); !fork {
		t.Error("otro equipo de la misma persona en un grupo: rama (no es este equipo)")
	}
}

// Compartir con el grupo por primera vez lo que no se eligió por id es una
// confirmación de peligro; lo nombrado por id, lo que ya está en el grupo y
// las ramas que hizo copysse, no.
func TestPushAsksTeamNew(t *testing.T) {
	v := &view{team: true, space: "acme", state: domain.SyncState{Chats: map[string]*domain.SyncBase{
		"claude:rama": {Parent: &domain.ChatParent{ID: "orig"}}}}}
	pv := &HubPushPreview{Chats: []HubChatLine{{Tool: "claude", ID: "nueva", Status: SyncLocalOnly},
		{Tool: "claude", ID: "rama", Status: SyncLocalOnly}, {Tool: "claude", ID: "vieja", Status: SyncLocalNewer}}}
	asks := pushAsks(v, pv, false)
	if len(asks) != 2 || asks[1].ID != domain.ConfirmTeamNew || !asks[1].Danger || !strings.Contains(asks[1].Text, "1 conversación") {
		t.Fatalf("sin id: %+v", asks)
	}
	if asks := pushAsks(v, pv, true); len(asks) != 1 {
		t.Fatalf("por id: %+v", asks)
	}
	if asks := pushAsks(&view{}, pv, false); len(asks) != 1 {
		t.Fatalf("espacio personal: %+v", asks)
	}
}

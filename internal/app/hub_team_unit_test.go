package app

import (
	"context"
	"errors"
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

// §4.2 y B5: en un grupo, un chat cuya última versión no subió este equipo
// (según su estado, no según el autor declarado) se sigue con la orden de
// rama; uno propio, o cualquiera del espacio personal, con la de reanudar.
func TestContinueHints(t *testing.T) {
	h := &Hub{d: HubDeps{Tools: apptest.Source[Tool]{forkTool{hubFullTool{newFullTool()}}},
		Me: func() domain.Member { return domain.Member{Name: "mael", Device: "pc"} }}}
	me := domain.Member{Name: "mael", Device: "pc"}
	chat := func(by domain.Member) *domain.HubChat {
		return &domain.HubChat{Tool: domain.ToolClaude, ID: "x", Revs: []domain.HubChatRev{{N: 2, By: by}}}
	}
	resume := []ResumeHint{{SessionID: "x", Cwd: "/p", Argv: []string{"claude", "--resume", "x"}}}
	teamWith := func(b *domain.SyncBase) *view {
		v := &view{team: true, state: domain.SyncState{Team: &domain.TeamConsent{Member: me},
			Chats: map[string]*domain.SyncBase{}}}
		if b != nil {
			v.state.Chats["claude:x"] = b
		}
		return v
	}
	got, fork := h.continueHints(chat(domain.Member{Name: "ana"}), h.foreign(teamWith(nil), chat(domain.Member{Name: "ana"})),
		domain.Account{}, resume)
	if !fork || strings.Join(got[0].Argv, " ") != "claude --resume x --fork-session" || got[0].Cwd != "/p" || got[0].Env[0] != "X=1" {
		t.Fatalf("ajeno: %+v %v", got, fork)
	}
	for name, c := range map[string]struct {
		v       *view
		foreign bool
	}{
		"propio (este equipo subió la versión 2)":    {teamWith(&domain.SyncBase{Rev: 2, Mine: true}), false},
		"autor falsificado con mi nombre, sin base":  {teamWith(nil), true},
		"mi nombre, pero la 2 la subió otro equipo":  {teamWith(&domain.SyncBase{Rev: 1, Mine: true}), true},
		"instalado aquí (no subido desde aquí)":      {teamWith(&domain.SyncBase{Rev: 2}), true},
		"espacio personal, aunque el autor sea otro": {&view{}, false},
	} {
		if f := h.foreign(c.v, chat(me)); f != c.foreign {
			t.Errorf("%s: foreign = %v", name, f)
		}
	}
	if got, fork := h.continueHints(chat(me), false, domain.Account{}, resume); fork || got[0].Argv[1] != "--resume" {
		t.Errorf("propio: %+v %v", got, fork)
	}
}

// Compartir con el grupo por primera vez lo que no se eligió por id es una
// confirmación de peligro; lo nombrado por id, lo que ya está en el grupo y
// las ramas que hizo copysse, no.
func TestPushAsksTeamNew(t *testing.T) {
	v := &view{team: true, space: "acme", state: domain.SyncState{Chats: map[string]*domain.SyncBase{
		"claude:rama": {Parent: &domain.ChatParent{ID: "orig"}}, "claude:vieja": {Rev: 1}}}}
	pv := &HubPushPreview{Chats: []HubChatLine{{Tool: "claude", ID: "nueva", Status: SyncLocalOnly},
		{Tool: "claude", ID: "rama", Status: SyncLocalOnly}, {Tool: "claude", ID: "vieja", Status: SyncLocalNewer}}}
	h := &Hub{}
	asks := h.pushAsks(v, pv, false)
	if len(asks) != 2 || asks[1].ID != domain.ConfirmTeamNew || !asks[1].Danger || !strings.Contains(asks[1].Text, "1 conversación") {
		t.Fatalf("sin id: %+v", asks)
	}
	if asks := h.pushAsks(v, pv, true); len(asks) != 1 {
		t.Fatalf("por id: %+v", asks)
	}
	if asks := h.pushAsks(&view{}, pv, false); len(asks) != 1 {
		t.Fatalf("espacio personal: %+v", asks)
	}
	// M2: una conversación sin base aquí cuenta como nueva aunque su id ya
	// esté en el grupo (sale «separada»), y la que tiene base, no.
	pv.Chats = append(pv.Chats, HubChatLine{Tool: "claude", ID: "ajena", Status: SyncDiverged},
		HubChatLine{Tool: "claude", ID: "vieja", Status: SyncDiverged})
	if asks := h.pushAsks(v, pv, false); len(asks) != 2 || !strings.Contains(asks[1].Text, "2 conversaciones") {
		t.Fatalf("separada sin base: %+v", asks)
	}
}

// I2: el servidor de un grupo tiene que ser su usuario (copysse-<grupo>@…)
// y entrar por la puerta; si no, no se registra.
func TestAddTeamChecks(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSetupServers(&fakeProv{}, &fakeSSHKeys{})
	for _, srv := range []domain.Server{
		{Name: "g1", Target: "mael@vps", Team: "acme"},
		{Name: "g2", Target: "copysse-otro@vps", Team: "acme"},
		// Prueba real en el VPS: --team --default daba "default":false.
		{Name: "g4", Target: "copysse-acme@vps", Team: "acme", Default: true},
	} {
		if _, err := s.Add(ctx, ServerAddRequest{Server: srv}, nil); !errors.Is(err, ErrUsage) {
			t.Errorf("%s: %v", srv.Target, err)
		}
	}
	s.d.Prober = noGateProber{}
	if _, err := s.Add(ctx, ServerAddRequest{Server: domain.Server{Name: "g3", Target: "copysse-acme@vps", Team: "acme"}}, nil); err == nil {
		t.Error("sin la puerta (gate=1) no se registra")
	}
	if list, _ := repo.ListServers(ctx); len(list) != 0 {
		t.Fatalf("se registró: %+v", list)
	}
}

type noGateProber struct{}

func (noGateProber) Probe(ctx context.Context, _ domain.Server) (*ServerFacts, error) {
	return fakeProber{}.Probe(ctx, domain.Server{Target: "x@y"})
}

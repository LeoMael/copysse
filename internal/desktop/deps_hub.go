package desktop

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/compose"
)

// Casos de uso del servidor propio (docs/SERVIDOR.md, fases 1 y 2) que usa
// el puente, como interfaces: los cumplen app.Servers, app.Hub y app.Team
// y, en las pruebas, fakes.

// ServersService es app.Servers.
type ServersService interface {
	List(ctx context.Context) ([]app.ServerEntry, error)
	Check(ctx context.Context, name string, c app.Confirmer) (*app.ServerCheckResult, error)
	Setup(ctx context.Context, req app.ServerSetupRequest, c app.Confirmer) (*app.ServerSetupResult, error)
	Add(ctx context.Context, req app.ServerAddRequest, c app.Confirmer) (*app.ServerAddResult, error)
	Remove(ctx context.Context, name string, purge bool, c app.Confirmer) (*app.ServerRemoveResult, error)
	Key(ctx context.Context, req app.ServerKeyRequest, c app.Confirmer) (*app.ServerKeyResult, error)
	ListTeamMembers(ctx context.Context, req app.ServerSetupRequest) (*app.TeamMembersResult, error)
	InstallCopysse(ctx context.Context, name string, c app.Confirmer) (string, error)
}

// HubService es app.Hub.
type HubService interface {
	List(ctx context.Context, req app.PullRequest) (*app.HubListResult, error)
	Deliveries(ctx context.Context, tg app.HubTarget) ([]app.DeliveryLine, error)
	Push(ctx context.Context, req app.PushRequest, c app.Confirmer) (*app.PushResult, error)
	Pull(ctx context.Context, req app.PullRequest, c app.Confirmer) (*app.PullResult, error)
	PushAccount(ctx context.Context, req app.AccountPushRequest, c app.Confirmer) (*app.AccountPushResult, error)
	PullAccount(ctx context.Context, req app.AccountPullRequest, c app.Confirmer) (*app.AccountPullResult, error)
	RemoveDelivery(ctx context.Context, req app.AccountRemoveRequest, c app.Confirmer) (*app.AccountRemoveResult, error)
}

// TeamService es app.Team (grupos, fase 2).
type TeamService interface {
	Init(ctx context.Context, req app.TeamRequest, c app.Confirmer) (*app.TeamResult, error)
	Join(ctx context.Context, req app.TeamRequest, c app.Confirmer) (*app.TeamResult, error)
	List(ctx context.Context, server string) ([]app.TeamEntry, error)
}

// ContentService es app.ServerContent: lo que hay en el servidor, leer una
// conversación guardada y borrarlas de él.
type ContentService interface {
	Show(ctx context.Context, req app.ServerShowRequest) (*app.ServerShowResult, error)
	Versions(ctx context.Context, req app.ServerShowRequest, ref string) (*app.HubChatVersions, error)
	ShowChat(ctx context.Context, req app.ServerChatShowRequest) (*app.ServerChatTranscript, error)
	RemoveChats(ctx context.Context, req app.ChatRemoveRequest, c app.Confirmer) (*app.ChatRemoveResult, error)
}

// HubDeps son las dependencias del servidor propio. Servers, Hub, Team,
// Handoff y Content sirven para las lecturas y para lo que no pide frases; With y
// TeamWith dan los mismos casos de uso con las frases de paso de una sola
// operación (el puente no las guarda).
type HubDeps struct {
	Servers  ServersService
	Hub      HubService
	Team     TeamService
	Handoff  HandoffService
	Content  ContentService
	With     func(p app.Passphrases) (ServersService, HubService, error)
	TeamWith func(p app.Passphrases) (TeamService, error)
}

func (h HubDeps) ok() bool {
	return h.Servers != nil && h.Hub != nil && h.Team != nil && h.Handoff != nil && h.Content != nil && h.With != nil &&
		h.TeamWith != nil
}

// hubFromGraph son las dependencias reales del servidor propio.
func hubFromGraph(g *compose.Graph) HubDeps {
	return HubDeps{Servers: g.Servers, Hub: g.Hub, Team: g.Team, Handoff: g.Handoff, Content: g.Content,
		With: func(p app.Passphrases) (ServersService, HubService, error) {
			s, h, err := g.HubWith(p)
			if err != nil {
				return nil, nil, err
			}
			return s, h, nil
		},
		TeamWith: func(p app.Passphrases) (TeamService, error) {
			t, err := g.TeamWith(p)
			if err != nil {
				return nil, err
			}
			return t, nil
		}}
}

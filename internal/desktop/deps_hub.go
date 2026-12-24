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
	Use(ctx context.Context, req app.ServerUseRequest, c app.Confirmer) (*app.ServerUseResult, error)
	Disconnect(ctx context.Context, name string) (*app.ServerDisconnectResult, error)
	Forget(ctx context.Context, req app.ServerForgetRequest, c app.Confirmer) (*app.ServerForgetResult, error)
	InstallKey(ctx context.Context, req app.ServerInstallKeyRequest, c app.Confirmer) (*app.ServerInstallKeyResult, error)
	LocalKeys(ctx context.Context) (*app.LocalKeysResult, error)
	SSHHosts(ctx context.Context) ([]app.SSHHostLine, error)
}

// WorkspacesService es app.Workspaces.
type WorkspacesService interface {
	List(ctx context.Context, req app.WorkspaceListRequest) (*app.WorkspaceListResult, error)
	New(ctx context.Context, req app.WorkspaceNewRequest, c app.Confirmer) (*app.WorkspaceResult, error)
	Open(ctx context.Context, req app.WorkspaceOpenRequest) (*app.WorkspaceResult, error)
	Pair(ctx context.Context, req app.WorkspacePairRequest) (*app.WorkspacePairResult, error)
	Remove(ctx context.Context, req app.WorkspaceRemoveRequest, c app.Confirmer) (*app.WorkspaceRemoveResult, error)
}

// LooseService es app.Loose: lo subido fuera de un workspace.
type LooseService interface {
	List(ctx context.Context, server string) (*app.LooseListResult, error)
	Push(ctx context.Context, req app.LoosePushRequest, c app.Confirmer) (*app.LoosePushResult, error)
	PushExts(ctx context.Context, req app.LooseExtRequest, c app.Confirmer) (*app.LoosePushResult, error)
	PushAccount(ctx context.Context, req app.AccountPushRequest, label string, c app.Confirmer) (*app.LoosePushResult, error)
	Pull(ctx context.Context, req app.LoosePullRequest, c app.Confirmer) (*app.LoosePullResult, error)
	Remove(ctx context.Context, req app.LooseRemoveRequest, c app.Confirmer) (*app.LooseRemoveResult, error)
}

// SummaryService es app.ServerOverview.
type SummaryService interface {
	Summary(ctx context.Context, server string) (*app.ServerSummary, error)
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
// Handoff, Content, Workspaces, Loose y Summary sirven para las lecturas y para
// lo que no pide frases; With, TeamWith, WorkspacesWith, LooseWith y RunsWith dan los
// mismos casos de uso con las frases de paso de una sola operación (el puente
// no las guarda).
type HubDeps struct {
	Servers        ServersService
	Hub            HubService
	Team           TeamService
	Handoff        HandoffService
	Content        ContentService
	Workspaces     WorkspacesService
	Loose          LooseService
	Summary        SummaryService
	With           func(p app.Passphrases) (ServersService, HubService, error)
	TeamWith       func(p app.Passphrases) (TeamService, error)
	WorkspacesWith func(p app.Passphrases) (WorkspacesService, error)
	LooseWith      func(p app.Passphrases) (LooseService, error)
	RunsWith       func(p app.Passphrases) (ServerRunService, error)
}

func (h HubDeps) ok() bool {
	for _, set := range []bool{h.Servers != nil, h.Hub != nil, h.Team != nil, h.Handoff != nil, h.Content != nil, h.Workspaces != nil,
		h.Loose != nil, h.Summary != nil, h.With != nil, h.TeamWith != nil, h.WorkspacesWith != nil, h.LooseWith != nil, h.RunsWith != nil} {
		if !set {
			return false
		}
	}
	return true
}

// hubFromGraph son las dependencias reales del servidor propio.
func hubFromGraph(g *compose.Graph) HubDeps {
	return HubDeps{Servers: g.Servers, Hub: g.Hub, Team: g.Team, Handoff: g.Handoff, Content: g.Content,
		Workspaces: g.Workspaces, Loose: g.Loose, Summary: g.ServerOverview,
		WorkspacesWith: func(p app.Passphrases) (WorkspacesService, error) { return g.WorkspacesWith(p) },
		LooseWith:      func(p app.Passphrases) (LooseService, error) { return g.LooseWith(p, g.Extensions) },
		RunsWith:       func(p app.Passphrases) (ServerRunService, error) { return g.ServerRunsWith(p) },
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

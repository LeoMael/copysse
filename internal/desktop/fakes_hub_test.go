package desktop

import (
	"context"

	"copysse/internal/app"
)

// fakeServers delega en funciones de cada prueba (nil = un resultado vacío).
type fakeServers struct {
	list   []app.ServerEntry
	check  func(context.Context, app.Confirmer) (*app.ServerCheckResult, error)
	setup  func(context.Context, app.ServerSetupRequest, app.Confirmer) (*app.ServerSetupResult, error)
	add    func(context.Context, app.ServerAddRequest) (*app.ServerAddResult, error)
	remove func(context.Context, string, bool, app.Confirmer) (*app.ServerRemoveResult, error)
	key    func(context.Context, app.ServerKeyRequest, app.Confirmer) (*app.ServerKeyResult, error)
	keys   func(context.Context, app.ServerSetupRequest) (*app.TeamMembersResult, error)
	// install: el nombre que llegó y dónde quedó copysse.
	install func(context.Context, string, app.Confirmer) (string, error)
}

func (f *fakeServers) InstallCopysse(ctx context.Context, name string, c app.Confirmer) (string, error) {
	return f.install(ctx, name, c)
}

func (f *fakeServers) ListTeamMembers(ctx context.Context, r app.ServerSetupRequest) (*app.TeamMembersResult, error) {
	return f.keys(ctx, r)
}

func (f *fakeServers) List(context.Context) ([]app.ServerEntry, error) { return f.list, nil }
func (f *fakeServers) Check(ctx context.Context, _ string, c app.Confirmer) (*app.ServerCheckResult, error) {
	return f.check(ctx, c)
}
func (f *fakeServers) Setup(ctx context.Context, r app.ServerSetupRequest, c app.Confirmer) (*app.ServerSetupResult, error) {
	return f.setup(ctx, r, c)
}
func (f *fakeServers) Add(ctx context.Context, r app.ServerAddRequest, _ app.Confirmer) (*app.ServerAddResult, error) {
	return f.add(ctx, r)
}
func (f *fakeServers) Remove(ctx context.Context, n string, purge bool, c app.Confirmer) (*app.ServerRemoveResult, error) {
	return f.remove(ctx, n, purge, c)
}
func (f *fakeServers) Key(ctx context.Context, r app.ServerKeyRequest, c app.Confirmer) (*app.ServerKeyResult, error) {
	return f.key(ctx, r, c)
}

// fakeHub delega en funciones de cada prueba.
type fakeHub struct {
	list        func(app.PullRequest) (*app.HubListResult, error)
	deliveries  []app.DeliveryLine
	push        func(context.Context, app.PushRequest, app.Confirmer) (*app.PushResult, error)
	pull        func(context.Context, app.PullRequest, app.Confirmer) (*app.PullResult, error)
	pushAccount func(context.Context, app.AccountPushRequest, app.Confirmer) (*app.AccountPushResult, error)
	pullAccount func(context.Context, app.AccountPullRequest, app.Confirmer) (*app.AccountPullResult, error)
	rmDelivery  func(context.Context, app.AccountRemoveRequest, app.Confirmer) (*app.AccountRemoveResult, error)
}

func (f *fakeHub) RemoveDelivery(ctx context.Context, r app.AccountRemoveRequest, c app.Confirmer) (*app.AccountRemoveResult, error) {
	return f.rmDelivery(ctx, r, c)
}

func (f *fakeHub) List(_ context.Context, r app.PullRequest) (*app.HubListResult, error) {
	return f.list(r)
}
func (f *fakeHub) Deliveries(context.Context, app.HubTarget) ([]app.DeliveryLine, error) {
	return f.deliveries, nil
}
func (f *fakeHub) Push(ctx context.Context, r app.PushRequest, c app.Confirmer) (*app.PushResult, error) {
	return f.push(ctx, r, c)
}
func (f *fakeHub) Pull(ctx context.Context, r app.PullRequest, c app.Confirmer) (*app.PullResult, error) {
	return f.pull(ctx, r, c)
}
func (f *fakeHub) PushAccount(ctx context.Context, r app.AccountPushRequest, c app.Confirmer) (*app.AccountPushResult, error) {
	return f.pushAccount(ctx, r, c)
}
func (f *fakeHub) PullAccount(ctx context.Context, r app.AccountPullRequest, c app.Confirmer) (*app.AccountPullResult, error) {
	return f.pullAccount(ctx, r, c)
}

// fakeTeam delega en funciones de cada prueba.
type fakeTeam struct {
	list []app.TeamEntry
	init func(context.Context, app.TeamRequest, app.Confirmer) (*app.TeamResult, error)
	join func(context.Context, app.TeamRequest, app.Confirmer) (*app.TeamResult, error)
}

func (f *fakeTeam) List(context.Context, string) ([]app.TeamEntry, error) { return f.list, nil }
func (f *fakeTeam) Init(ctx context.Context, r app.TeamRequest, c app.Confirmer) (*app.TeamResult, error) {
	return f.init(ctx, r, c)
}
func (f *fakeTeam) Join(ctx context.Context, r app.TeamRequest, c app.Confirmer) (*app.TeamResult, error) {
	return f.join(ctx, r, c)
}

// fakeHandoff delega en funciones de cada prueba.
type fakeHandoff struct {
	start  func(context.Context, app.HandoffRequest, app.Confirmer) (*app.HandoffResult, error)
	status func(app.HandoffStatusRequest) ([]app.HandoffLine, error)
	back   func(context.Context, app.HandoffBackRequest, app.Confirmer) (*app.HandoffBackResult, error)
}

func (f *fakeHandoff) Start(ctx context.Context, r app.HandoffRequest, c app.Confirmer) (*app.HandoffResult, error) {
	return f.start(ctx, r, c)
}
func (f *fakeHandoff) Status(_ context.Context, r app.HandoffStatusRequest) ([]app.HandoffLine, error) {
	return f.status(r)
}
func (f *fakeHandoff) Back(ctx context.Context, r app.HandoffBackRequest, c app.Confirmer) (*app.HandoffBackResult, error) {
	return f.back(ctx, r, c)
}

// fakeContent delega en funciones de cada prueba.
type fakeContent struct {
	show     func(app.ServerShowRequest) (*app.ServerShowResult, error)
	versions func(app.ServerShowRequest, string) (*app.HubChatVersions, error)
	remove   func(context.Context, app.ChatRemoveRequest, app.Confirmer) (*app.ChatRemoveResult, error)
	chat     func(app.ServerChatShowRequest) (*app.ServerChatTranscript, error)
}

func (f *fakeContent) ShowChat(_ context.Context, r app.ServerChatShowRequest) (*app.ServerChatTranscript, error) {
	return f.chat(r)
}

func (f *fakeContent) Show(_ context.Context, r app.ServerShowRequest) (*app.ServerShowResult, error) {
	return f.show(r)
}
func (f *fakeContent) Versions(_ context.Context, r app.ServerShowRequest, ref string) (*app.HubChatVersions, error) {
	return f.versions(r, ref)
}
func (f *fakeContent) RemoveChats(ctx context.Context, r app.ChatRemoveRequest, c app.Confirmer) (*app.ChatRemoveResult, error) {
	return f.remove(ctx, r, c)
}

package desktop

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// fakeChats delega en funciones de cada prueba.
type fakeChats struct {
	list    func(app.ChatListRequest) (*app.ChatList, error)
	info    func(app.ChatRef) (*app.ChatDetail, error)
	show    func(app.ChatRef, app.TranscriptPage) (*app.ChatTranscript, error)
	remove  func(context.Context, app.TrashRequest, app.Confirmer) (*app.TrashResult, error)
	prune   func(context.Context, app.PruneRequest, app.Confirmer) (*app.TrashResult, error)
	trash   func() (*app.TrashList, error)
	swept   int
	restore func(app.RestoreRequest) (*app.TrashRestored, error)
	empty   func(context.Context, app.EmptyTrashRequest, app.Confirmer) (*app.EmptyTrashResult, error)
}

func (f *fakeChats) List(_ context.Context, r app.ChatListRequest) (*app.ChatList, error) {
	return f.list(r)
}
func (f *fakeChats) Info(_ context.Context, r app.ChatRef) (*app.ChatDetail, error) { return f.info(r) }
func (f *fakeChats) Show(_ context.Context, r app.ChatRef, p app.TranscriptPage) (*app.ChatTranscript, error) {
	return f.show(r, p)
}
func (f *fakeChats) Remove(ctx context.Context, r app.TrashRequest, c app.Confirmer) (*app.TrashResult, error) {
	return f.remove(ctx, r, c)
}
func (f *fakeChats) Prune(ctx context.Context, r app.PruneRequest, c app.Confirmer) (*app.TrashResult, error) {
	return f.prune(ctx, r, c)
}
func (f *fakeChats) Trash(context.Context) (*app.TrashList, error) { return f.trash() }
func (f *fakeChats) SweepTrash(context.Context) (int, error) {
	f.swept++
	return 0, errors.New("ocupada")
}
func (f *fakeChats) Restore(_ context.Context, req app.RestoreRequest) (*app.TrashRestored, error) {
	return f.restore(req)
}
func (f *fakeChats) EmptyTrash(ctx context.Context, r app.EmptyTrashRequest, c app.Confirmer) (*app.EmptyTrashResult, error) {
	return f.empty(ctx, r, c)
}

// fakeExt delega en funciones de cada prueba.
type fakeExt struct {
	gotPass  string
	list     func(app.Target, app.ExtQuery) (app.ExtList, error)
	matrix   func([]app.Target) (*app.ExtMatrix, error)
	transfer func(context.Context, app.ExtTransferRequest, app.Confirmer) (*app.ExtTransferResult, error)
	export   func(context.Context, app.ExtExportRequest, app.Confirmer) (*app.ExtExportResult, error)
	imp      func(context.Context, app.ExtImportRequest, app.Confirmer) (*app.ExtTransferResult, error)
}

func (f *fakeExt) List(_ context.Context, tg app.Target, q app.ExtQuery) (app.ExtList, error) {
	return f.list(tg, q)
}
func (f *fakeExt) Matrix(_ context.Context, ts []app.Target, _ app.ExtQuery) (*app.ExtMatrix, error) {
	return f.matrix(ts)
}
func (f *fakeExt) Transfer(ctx context.Context, r app.ExtTransferRequest, c app.Confirmer) (*app.ExtTransferResult, error) {
	return f.transfer(ctx, r, c)
}
func (f *fakeExt) Export(ctx context.Context, r app.ExtExportRequest, c app.Confirmer) (*app.ExtExportResult, error) {
	return f.export(ctx, r, c)
}
func (f *fakeExt) Import(ctx context.Context, r app.ExtImportRequest, c app.Confirmer) (*app.ExtTransferResult, error) {
	return f.imp(ctx, r, c)
}

// fakeSkills delega en funciones de cada prueba; las favoritas, en memoria.
type fakeSkills struct {
	inspect  func(app.ExtInspectRequest) (*app.ExtBundle, error)
	show     func(app.ExtShowRequest) (*app.ExtDetail, error)
	remove   func(context.Context, app.ExtRemoveRequest, app.Confirmer) (*app.ExtRemoveResult, error)
	trash    []domain.ExtTrashed
	broken   []domain.TrashBroken
	swept    int
	damaged  bool
	restore  func([]string) ([]domain.ExtTrashed, error)
	empty    func(context.Context, app.ExtTrashEmptyRequest, app.Confirmer) (*app.ExtTrashEmptyResult, error)
	fav      []domain.ExtRef
	push     func(context.Context, app.ExtPushRequest, app.Confirmer) (*app.ExtPushResult, error)
	pull     func(context.Context, app.ExtPullRequest, app.Confirmer) (*app.ExtPullResult, error)
	remote   func(app.HubTarget) (*app.HubExtList, error)
	remShow  func(app.HubTarget, string, string) (*app.ExtDetail, error)
	remoteRm func(context.Context, app.ExtRemoteRemoveRequest, app.Confirmer) (*app.ExtRemoteRemoveResult, error)
}

func (f *fakeSkills) Show(_ context.Context, r app.ExtShowRequest) (*app.ExtDetail, error) {
	return f.show(r)
}
func (f *fakeSkills) Remove(ctx context.Context, r app.ExtRemoveRequest, c app.Confirmer) (*app.ExtRemoveResult, error) {
	return f.remove(ctx, r, c)
}
func (f *fakeSkills) TrashList(context.Context) (*app.ExtTrashList, error) {
	return &app.ExtTrashList{Items: f.trash, Broken: f.broken}, nil
}
func (f *fakeSkills) SweepTrash(context.Context) (int, error) { f.swept++; return 0, nil }
func (f *fakeSkills) TrashRestore(_ context.Context, ids []string, damaged bool) ([]domain.ExtTrashed, error) {
	f.damaged = damaged
	return f.restore(ids)
}
func (f *fakeSkills) TrashEmpty(ctx context.Context, r app.ExtTrashEmptyRequest, c app.Confirmer) (*app.ExtTrashEmptyResult, error) {
	return f.empty(ctx, r, c)
}
func (f *fakeSkills) FavoriteList(context.Context) ([]domain.ExtRef, error) { return f.fav, nil }
func (f *fakeSkills) FavoriteAdd(_ context.Context, refs []domain.ExtRef) ([]domain.ExtRef, error) {
	f.fav = append(f.fav, refs...)
	return f.fav, nil
}
func (f *fakeSkills) FavoriteRemove(context.Context, []domain.ExtRef) ([]domain.ExtRef, error) {
	f.fav = nil
	return f.fav, nil
}
func (f *fakeSkills) Push(ctx context.Context, r app.ExtPushRequest, c app.Confirmer) (*app.ExtPushResult, error) {
	return f.push(ctx, r, c)
}
func (f *fakeSkills) Pull(ctx context.Context, r app.ExtPullRequest, c app.Confirmer) (*app.ExtPullResult, error) {
	return f.pull(ctx, r, c)
}
func (f *fakeSkills) RemoteList(_ context.Context, tg app.HubTarget) (*app.HubExtList, error) {
	return f.remote(tg)
}
func (f *fakeSkills) Inspect(_ context.Context, req app.ExtInspectRequest) (*app.ExtBundle, error) {
	return f.inspect(req)
}
func (f *fakeSkills) RemoteShow(_ context.Context, tg app.HubTarget, ref, file string) (*app.ExtDetail, error) {
	return f.remShow(tg, ref, file)
}
func (f *fakeSkills) RemoteRemove(ctx context.Context, r app.ExtRemoteRemoveRequest, c app.Confirmer) (*app.ExtRemoteRemoveResult, error) {
	return f.remoteRm(ctx, r, c)
}

// fakeServerSessions delega en funciones de cada prueba.
type fakeServerSessions struct {
	list   func(app.ServerSessionsRequest) (*app.ServerSessionsResult, error)
	attach func(server, id string) (*app.RemoteHandoff, error)
	stop   func(context.Context, app.ServerStopRequest, app.Confirmer) (*app.ServerStopResult, error)
	remove func(context.Context, app.ServerSessionRmRequest, app.Confirmer) (*app.ServerSessionRmResult, error)
}

func (f *fakeServerSessions) List(_ context.Context, r app.ServerSessionsRequest) (*app.ServerSessionsResult, error) {
	return f.list(r)
}
func (f *fakeServerSessions) Attach(_ context.Context, server, id string) (*app.RemoteHandoff, error) {
	return f.attach(server, id)
}
func (f *fakeServerSessions) Stop(ctx context.Context, r app.ServerStopRequest, c app.Confirmer) (*app.ServerStopResult, error) {
	return f.stop(ctx, r, c)
}
func (f *fakeServerSessions) Remove(ctx context.Context, r app.ServerSessionRmRequest, c app.Confirmer) (*app.ServerSessionRmResult, error) {
	return f.remove(ctx, r, c)
}

// fakeDevices guarda el nombre en memoria.
type fakeDevices struct{ dev domain.Device }

func (f *fakeDevices) Show(context.Context) (domain.Device, error) { return f.dev, nil }
func (f *fakeDevices) Rename(_ context.Context, name string) (*app.DeviceRenameResult, error) {
	old := f.dev.Name
	f.dev = f.dev.Renamed(name)
	return &app.DeviceRenameResult{Device: f.dev, Previous: old}, nil
}

// manageTool es una herramienta que sabe leer, borrar y continuar, y con
// extensiones.
type manageTool struct{ fakeTool }

func (manageTool) ReadTranscript(context.Context, domain.Account, domain.Chat, app.TranscriptPage) (*domain.Transcript, error) {
	return nil, nil
}
func (manageTool) ChatFiles(context.Context, domain.Account, []domain.Chat) ([]app.ChatFiles, error) {
	return nil, nil
}
func (manageTool) OwnsPath(string, bool) bool { return true }
func (manageTool) ResumeArgs(a domain.Account, id string) ([]string, []string) {
	return []string{"claude", "--resume", id}, nil
}
func (manageTool) ListExtensions(context.Context, domain.Account, app.ExtQuery) (app.ExtList, error) {
	return app.ExtList{}, nil
}

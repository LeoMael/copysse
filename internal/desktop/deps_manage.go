package desktop

import (
	"context"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
)

// Casos de uso de la gestión (docs/DISENO_v0.4.0.md) que usa el puente, como
// interfaces: los cumplen los servicios de internal/app y, en las pruebas,
// fakes.

// ChatsService es app.Chats: las conversaciones de este equipo.
type ChatsService interface {
	List(ctx context.Context, req app.ChatListRequest) (*app.ChatList, error)
	Info(ctx context.Context, ref app.ChatRef) (*app.ChatDetail, error)
	Show(ctx context.Context, ref app.ChatRef, p app.TranscriptPage) (*app.ChatTranscript, error)
	Remove(ctx context.Context, req app.TrashRequest, c app.Confirmer) (*app.TrashResult, error)
	Prune(ctx context.Context, req app.PruneRequest, c app.Confirmer) (*app.TrashResult, error)
	Trash(ctx context.Context) (*app.TrashList, error)
	SweepTrash(ctx context.Context) (int, error)
	Restore(ctx context.Context, req app.RestoreRequest) (*app.TrashRestored, error)
	EmptyTrash(ctx context.Context, req app.EmptyTrashRequest, c app.Confirmer) (*app.EmptyTrashResult, error)
}

// ExtensionsService es app.Extensions.
type ExtensionsService interface {
	List(ctx context.Context, tg app.Target, q app.ExtQuery) (app.ExtList, error)
	Matrix(ctx context.Context, targets []app.Target, q app.ExtQuery) (*app.ExtMatrix, error)
	Transfer(ctx context.Context, req app.ExtTransferRequest, c app.Confirmer) (*app.ExtTransferResult, error)
	Export(ctx context.Context, req app.ExtExportRequest, c app.Confirmer) (*app.ExtExportResult, error)
	Import(ctx context.Context, req app.ExtImportRequest, c app.Confirmer) (*app.ExtTransferResult, error)
}

// SkillsService es app.Skills: ver, papelera, favoritas y servidor.
type SkillsService interface {
	Show(ctx context.Context, req app.ExtShowRequest) (*app.ExtDetail, error)
	Remove(ctx context.Context, req app.ExtRemoveRequest, c app.Confirmer) (*app.ExtRemoveResult, error)
	TrashList(ctx context.Context) (*app.ExtTrashList, error)
	SweepTrash(ctx context.Context) (int, error)
	TrashRestore(ctx context.Context, ids []string, damaged bool) ([]domain.ExtTrashed, error)
	TrashEmpty(ctx context.Context, req app.ExtTrashEmptyRequest, c app.Confirmer) (*app.ExtTrashEmptyResult, error)
	FavoriteList(ctx context.Context) ([]domain.ExtRef, error)
	FavoriteAdd(ctx context.Context, refs []domain.ExtRef) ([]domain.ExtRef, error)
	FavoriteRemove(ctx context.Context, refs []domain.ExtRef) ([]domain.ExtRef, error)
	Push(ctx context.Context, req app.ExtPushRequest, c app.Confirmer) (*app.ExtPushResult, error)
	Pull(ctx context.Context, req app.ExtPullRequest, c app.Confirmer) (*app.ExtPullResult, error)
	RemoteList(ctx context.Context, tg app.HubTarget) (*app.HubExtList, error)
	RemoteShow(ctx context.Context, tg app.HubTarget, ref, file string) (*app.ExtDetail, error)
	Inspect(ctx context.Context, req app.ExtInspectRequest) (*app.ExtBundle, error)
	RemoteRemove(ctx context.Context, req app.ExtRemoteRemoveRequest, c app.Confirmer) (*app.ExtRemoteRemoveResult, error)
}

// ServerSessionsService es app.ServerSessions: lo abierto en el servidor.
type ServerSessionsService interface {
	List(ctx context.Context, req app.ServerSessionsRequest) (*app.ServerSessionsResult, error)
	Attach(ctx context.Context, server, id string) (*app.RemoteHandoff, error)
	Stop(ctx context.Context, req app.ServerStopRequest, c app.Confirmer) (*app.ServerStopResult, error)
	Remove(ctx context.Context, req app.ServerSessionRmRequest, c app.Confirmer) (*app.ServerSessionRmResult, error)
}

// DevicesService es app.Devices: el nombre fijo de este equipo.
type DevicesService interface {
	Show(ctx context.Context) (domain.Device, error)
	Rename(ctx context.Context, name string) (*app.DeviceRenameResult, error)
}

// ManageDeps son las dependencias de la gestión; todas obligatorias.
// ExtensionsWith da el mismo Extensions con la frase de paso de una sola
// operación (el puente no la guarda).
type ManageDeps struct {
	Chats          ChatsService
	Extensions     ExtensionsService
	ExtensionsWith func(passphrase string) (ExtensionsService, error)
	Skills         SkillsService
	Sessions       ServerSessionsService
	Devices        DevicesService
}

func (m ManageDeps) ok() bool {
	return m.Chats != nil && m.Extensions != nil && m.ExtensionsWith != nil && m.Skills != nil && m.Sessions != nil && m.Devices != nil
}

// manageFromGraph son las dependencias reales de la gestión.
func manageFromGraph(g *compose.Graph) ManageDeps {
	return ManageDeps{Chats: g.Chats, Extensions: g.Extensions, Skills: g.Skills, Sessions: g.ServerSessions, Devices: g.Devices,
		ExtensionsWith: func(pass string) (ExtensionsService, error) {
			v, err := compose.NewPassphraseVault(pass)
			if err != nil {
				return nil, err
			}
			return g.ExtensionsWith(v)
		}}
}

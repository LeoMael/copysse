package app

import (
	"context"
	"time"

	"copysse/internal/domain"
)

// HubChatLine es un chat en una vista previa o en un listado del servidor.
type HubChatLine struct {
	Tool    domain.ToolID
	ID      string
	Title   string
	Project domain.HubProject
	Status  SyncStatus
	Size    int64
	By      string // quién subió la última versión ("" si solo está aquí)
	Rev     int    // última versión en el servidor (0 si no está)
	// De la última versión del servidor (vacíos si solo está aquí): quién
	// creó el chat, cuándo se subió, cuántas versiones se guardan y lo que
	// ocupan todas, cifradas (Size es la última).
	Author     string
	PushedAt   time.Time
	Versions   int
	StoredSize int64
	// Solo en la vista previa de una subida a un grupo (§4.3): la fecha, el
	// primer mensaje recortado y los posibles secretos (tipo y recuento,
	// nunca el valor) de lo que va a salir.
	Modified    time.Time
	FirstPrompt string
	Secrets     []domain.SecretCount
	// Share es lo que el filtro del grupo tapó (o dejó) en sus registros.
	Share *ShareStats
}

// HubPushPreview es lo que va a subir Push.
type HubPushPreview struct {
	Server     domain.Server
	Space      string
	Plain      bool          // el workspace va sin cifrar
	Chats      []HubChatLine // se suben (o se separan y se suben como rama)
	Behind     []HubChatLine // más nuevas en el servidor: no se tocan
	Unchanged  int
	WithMemory bool
	DryRun     bool
	Team       bool // la subida va a un grupo: las líneas traen el detalle de §4.3
	// Members son los miembros declarados del grupo hoy (quien entre
	// después también leerá lo que se suba: I7).
	Members  []string
	Warnings []domain.Warning
}

// HubPullPreview es lo que va a instalar Pull.
type HubPullPreview struct {
	Server     domain.Server
	Space      string
	Team       bool
	Plain      bool          // el workspace va sin cifrar
	Chats      []HubChatLine // se instalan (o se separan)
	LocalNewer []HubChatLine
	Skipped    []HubSkippedChat // no se pueden instalar: se saltan y sigue con los demás
	UpToDate   int
	DryRun     bool
	Warnings   []domain.Warning
}

// HubSkippedChat es un chat que pull se salta, y por qué (para el usuario).
type HubSkippedChat struct {
	Chat   HubChatLine
	Reason string
}

func (*HubPushPreview) isPreview() {}
func (*HubPullPreview) isPreview() {}

func (h *Hub) pushPreview(ctx context.Context, v *view, items []pushItem, req PushRequest) *HubPushPreview {
	pv := &HubPushPreview{Server: v.srv, Space: v.space, Plain: v.plain, WithMemory: req.WithMemory, DryRun: req.DryRun}
	projects := map[string]domain.HubProject{}
	for _, it := range items {
		line := localLine(it)
		if line.Project.Name == "" {
			line.Project = h.localProject(ctx, it.lc.session.Cwd, projects)
		}
		switch {
		case uploads(it.status):
			pv.Chats = append(pv.Chats, line)
		case it.status == SyncServerNewer:
			pv.Behind = append(pv.Behind, line)
		default:
			pv.Unchanged++
		}
	}
	return pv
}

// localProject es el proyecto de un chat que aún no está en el servidor, como
// lo dirá el índice al subirlo (sin rutas ni credenciales). Se mira una vez
// por carpeta; si la carpeta ya no existe, basta el nombre.
func (h *Hub) localProject(ctx context.Context, cwd string, seen map[string]domain.HubProject) domain.HubProject {
	if p, ok := seen[cwd]; ok || cwd == "" {
		return p
	}
	p, err := h.d.Projects.Project(ctx, cwd)
	if err != nil {
		p = domain.Project{Cwd: cwd, Root: cwd}
	}
	seen[cwd] = hubProject(p)
	return seen[cwd]
}

// uploads: push sube el chat (o lo separa y sube la rama).
func uploads(st SyncStatus) bool {
	return st == SyncLocalOnly || st == SyncLocalNewer || st == SyncDiverged
}

func localLine(it pushItem) HubChatLine {
	l := HubChatLine{Tool: it.lc.tool.ID(), ID: it.lc.session.ID, Title: it.lc.session.Label(), Status: it.status, Size: it.stat.Size}
	if it.chat != nil {
		head := it.chat.Head()
		l.Project, l.By, l.Rev = it.chat.Project, head.By.Label(), head.N
	}
	return l
}

func pullPreview(v *view, items []pullItem, req PullRequest) *HubPullPreview {
	pv := &HubPullPreview{Server: v.srv, Space: v.space, Team: v.team, Plain: v.plain, DryRun: req.DryRun}
	for _, it := range items {
		line := chatLine(it.chat, it.status)
		switch {
		case it.skip != "":
			pv.Skipped = append(pv.Skipped, HubSkippedChat{Chat: line, Reason: it.skip})
		case it.work():
			pv.Chats = append(pv.Chats, line)
		case it.status == SyncLocalNewer:
			pv.LocalNewer = append(pv.LocalNewer, line)
		default:
			pv.UpToDate++
		}
	}
	return pv
}

func chatLine(ch *domain.HubChat, st SyncStatus) HubChatLine {
	head := ch.Head()
	return HubChatLine{Tool: ch.Tool, ID: ch.ID, Title: ch.Title, Project: ch.Project, Status: st,
		Size: head.Size, By: head.By.Label(), Rev: head.N, Author: ch.Author.Label(), PushedAt: head.PushedAt,
		Versions: len(ch.Revs), StoredSize: ch.StoredSize()}
}

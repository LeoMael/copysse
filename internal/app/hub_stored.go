package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// HubStoredChat es una conversación guardada en el servidor, con su estado
// respecto a este equipo.
type HubStoredChat struct {
	Tool    domain.ToolID
	ID      string
	Title   string // en un grupo, sin posibles secretos
	Project domain.HubProject
	Author  domain.Member      // quién la creó (declarado)
	By      domain.Member      // quién subió la última versión (declarado)
	Parent  *domain.ChatParent // de qué conversación es rama (nil = de ninguna)
	Rev     int                // última versión
	// Versions son las que se guardan; StoredSize, lo que ocupan todas
	// (cifradas), y Size, la última.
	Versions   int
	Size       int64
	StoredSize int64
	PushedAt   time.Time
	Status     SyncStatus // SyncUnknown si no se pudo comparar (Note dice por qué)
	Note       string
	// LocalAccount es la cuenta de este equipo donde está ("" = no está aquí).
	LocalAccount string
	// CanRead: su herramienta sabe enseñar los mensajes (ShowChat). Keep es
	// por qué no se puede borrar del servidor (nil = se puede).
	CanRead bool
	Keep    error
}

// HubSpaceContent es lo guardado en un espacio. Si Err no es nil, no se
// pudo leer y lo demás va vacío.
type HubSpaceContent struct {
	Server string
	Space  string
	Team   bool // espacio de un grupo
	Plain  bool // workspace sin cifrar
	Locked bool // va con frase y no está abierto aquí (Err lo dice)
	Rev    int
	Size   int64 // lo que ocupan todas las versiones, cifradas
	Chats  []HubStoredChat
	Err    error
}

// HubChatVersion es una versión guardada de un chat.
type HubChatVersion struct {
	N           int
	PushedAt    time.Time
	By          domain.Member
	Size        int64
	ToolVersion string
	WithMemory  bool
}

// HubChatVersions son las versiones guardadas de un chat, la última primero.
type HubChatVersions struct {
	Server   string
	Space    string
	Team     bool
	Plain    bool // workspace sin cifrar
	Chat     HubStoredChat
	Versions []HubChatVersion
}

// Stored es lo que hay de verdad en un espacio (solo lee el índice; el chat
// subido más tarde, primero). No depende del proyecto ni de las cuentas.
func (h *Hub) Stored(ctx context.Context, tg HubTarget) (*HubSpaceContent, error) {
	v, err := h.open(ctx, tg)
	if err != nil {
		return nil, err
	}
	out := &HubSpaceContent{Server: v.srv.Name, Space: v.space, Team: v.team, Plain: v.plain, Rev: v.head.Rev}
	for _, key := range v.index.SortedKeys() {
		if ch := v.index.Chats[key]; ch.Head() != nil {
			out.Chats = append(out.Chats, h.storedChat(ctx, v, ch))
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, n := range v.index.ObjectSizes() {
		out.Size += n
	}
	slices.SortStableFunc(out.Chats, func(a, b HubStoredChat) int { return b.PushedAt.Compare(a.PushedAt) })
	return out, h.saveState(ctx, v)
}

// storedChat describe ch. Que no se pueda comparar con este equipo (p. ej.
// un id en varios proyectos) no impide enseñar el resto.
func (h *Hub) storedChat(ctx context.Context, v *view, ch *domain.HubChat) HubStoredChat {
	head := ch.Head()
	out := HubStoredChat{Tool: ch.Tool, ID: ch.ID, Title: h.shown(v, ch.Title), Project: ch.Project, Author: ch.Author,
		By: head.By, Parent: ch.Parent, Rev: head.N, Versions: len(ch.Revs), Size: head.Size, StoredSize: ch.StoredSize(),
		PushedAt: head.PushedAt, Keep: h.mine(v, ch)}
	if t, ok := h.d.Tools.Get(ch.Tool); ok {
		_, out.CanRead = As[TranscriptReader](t)
	}
	it, err := h.storedItem(ctx, v, ch)
	if err != nil {
		out.Status, out.Note = SyncUnknown, err.Error()
		return out
	}
	out.Status, out.Note = it.status, it.skip
	if it.local != nil {
		out.LocalAccount = it.local.acc.Name
	}
	return out
}

// storedItem compara ch con este equipo: en la cuenta principal y, si no
// está ahí, en las demás.
func (h *Hub) storedItem(ctx context.Context, v *view, ch *domain.HubChat) (pullItem, error) {
	it, err := h.pullItem(ctx, v, PullRequest{All: true}, ch, "")
	if err != nil || it.local != nil || it.skip != "" {
		return it, err
	}
	accs, err := h.d.Accounts.ListAccounts(ctx, ch.Tool)
	if err != nil {
		return it, err
	}
	var failed error
	for _, acc := range accs {
		other, err := h.pullItem(ctx, v, PullRequest{All: true, Local: Target{Account: acc.Name}}, ch, "")
		if err == nil && other.local != nil {
			return other, nil
		}
		if failed == nil {
			failed = err
		}
	}
	return it, failed // sin mirarlas todas no se sabe si está aquí
}

// minRef es lo más corto que vale como principio de un id: lo que enseñan
// los listados.
const minRef = 8

// findStored busca un chat del índice por su id, por el principio de su id
// (8 caracteres o más) o por «herramienta:id».
func findStored(idx *domain.HubIndex, ref string) []*domain.HubChat {
	var exact, prefix []*domain.HubChat
	for _, key := range idx.SortedKeys() {
		ch := idx.Chats[key]
		switch {
		case ch.Head() == nil:
		case ch.ID == ref || key == ref:
			exact = append(exact, ch)
		case len(ref) >= minRef && strings.HasPrefix(ch.ID, ref):
			prefix = append(prefix, ch)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return prefix
}

// oneStored es el único chat de ref; si no hay ninguno o hay varios, es un
// error de uso.
func oneStored(v *view, ref string) (*domain.HubChat, error) {
	found := findStored(v.index, ref)
	switch len(found) {
	case 0:
		return nil, noStored(ref, " en "+storedPlace(v))
	case 1:
		return found[0], nil
	}
	return nil, manyStored(ref, len(found))
}

func storedPlace(v *view) string {
	if v.team {
		return "el grupo " + v.space + " (" + v.srv.Name + ")"
	}
	return workspaceLabel(v.space) + " de " + v.srv.Name
}

// workspaceLabel es cómo se nombra un workspace a la persona.
func workspaceLabel(space string) string {
	if space == domain.PersonalSpace || space == domain.ExtSpace {
		return "tu espacio"
	}
	return "tu workspace " + space
}

func noStored(ref, where string) error {
	return usageHint("no hay ninguna conversación "+text.Sanitize(ref)+" guardada"+where,
		" (míralas con «copysse server show»)")
}

func manyStored(ref string, n int) error {
	return usageHint(text.Sanitize(ref)+" puede ser "+text.Pluralf(n, "%d conversación guardada", "%d conversaciones guardadas")+
		" del servidor", ": usa el id completo o HERRAMIENTA:ID")
}

// storedVersions son las versiones guardadas de ch.
func (h *Hub) storedVersions(ctx context.Context, v *view, ch *domain.HubChat) *HubChatVersions {
	out := &HubChatVersions{Server: v.srv.Name, Space: v.space, Team: v.team, Plain: v.plain, Chat: h.storedChat(ctx, v, ch)}
	for _, r := range slices.Backward(ch.Revs) {
		out.Versions = append(out.Versions, versionOf(r))
	}
	return out
}

func versionOf(r domain.HubChatRev) HubChatVersion {
	return HubChatVersion{N: r.N, PushedAt: r.PushedAt, By: r.By, Size: r.Size, ToolVersion: r.ToolVersion, WithMemory: r.WithMemory}
}

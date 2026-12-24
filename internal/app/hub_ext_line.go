package app

import (
	"context"
	"slices"
	"strconv"
	"time"

	"copysse/internal/domain"
)

// HubExtLine es una extensión frente al servidor: en un listado, una vista
// previa o un resultado. Los textos no son confiables.
type HubExtLine struct {
	Tool        domain.ToolID
	Kind        domain.ExtKind
	Name        string
	Description string
	Status      SyncStatus
	Note        string // por qué no se pudo comparar, o por qué no se toca
	// Account es la cuenta de este equipo donde está ("" = no está aquí, o es
	// del equipo: Scope lo dice).
	Account string
	Scope   domain.ExtScope
	// Space es el workspace donde está guardada (solo en RemoteList).
	Space string
	// Del contenido (de la última versión del servidor o, al subir, de aquí).
	Bytes       int64
	Files       int
	RunsCode    bool
	Plugin      bool // es también un plugin: ejecuta código al abrir una sesión
	WithSecrets bool
	// Del servidor: la última versión (Rev 0 = no está), las que se guardan y
	// lo que ocupan, cifradas.
	Rev        int
	Versions   int
	Size       int64
	StoredSize int64
	Author     domain.Member
	By         domain.Member
	PushedAt   time.Time
	// En una vista previa: qué ejecuta, los posibles secretos (tipo y
	// recuento, nunca el valor) y, al bajar, qué se hará y dónde.
	Code    []string
	Secrets []domain.SecretCount
	Action  ExtInstallAction
	Dest    string
}

// Key es la clave de la extensión en el servidor: «herramienta:tipo:nombre».
func (l HubExtLine) Key() string { return domain.HubExtKey(l.Tool, l.Kind, l.Name) }

// Ref nombra la extensión y la versión que se ve; si otro equipo la sube o
// la borra después, deja de valer.
func (l HubExtLine) Ref() string {
	if l.Rev == 0 {
		return l.Key()
	}
	return l.Key() + "@" + strconv.Itoa(l.Rev)
}

// HubExtList es lo que hay en el espacio de las extensiones.
type HubExtList struct {
	Server string
	Space  string // el workspace
	Plain  bool   // va sin cifrar
	Rev    int
	Size   int64 // lo que ocupan todas las versiones, cifradas
	Exts   []HubExtLine
}

// extLine es x con su última versión.
func extLine(x *domain.HubExt) HubExtLine {
	head := x.Head()
	return HubExtLine{Tool: x.Tool, Kind: x.Kind, Name: x.Name, Description: x.Description, Bytes: head.Bytes, Files: head.Files,
		RunsCode: head.RunsCode, Plugin: head.Plugin, WithSecrets: head.WithSecrets, Rev: head.N, Versions: len(x.Revs), Size: head.Size,
		StoredSize: x.StoredSize(), Author: x.Author, By: head.By, PushedAt: head.PushedAt}
}

// RemoteList es lo que hay de verdad en el servidor (la subida más tarde,
// primero), con su estado respecto a este equipo. Solo lee.
func (s *Skills) RemoteList(ctx context.Context, tg HubTarget) (*HubExtList, error) {
	h := s.d.Hub
	v, err := h.openExts(ctx, tg)
	if err != nil {
		return nil, err
	}
	out := &HubExtList{Server: v.srv.Name, Space: v.workspace, Plain: v.plain, Rev: v.head.Rev}
	loc := s.locals()
	for _, x := range v.index.SortedExts() {
		l := loc.line(ctx, v.view, x)
		l.Space = v.workspace
		out.Exts = append(out.Exts, l)
		out.Size += l.StoredSize
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slices.SortStableFunc(out.Exts, func(a, b HubExtLine) int { return b.PushedAt.Compare(a.PushedAt) })
	if v.missing {
		return out, nil
	}
	return out, h.saveState(ctx, v.view)
}

// extLocals mira lo que hay en este equipo, cada cuenta una sola vez.
type extLocals struct {
	s    *Skills
	seen map[Target]localRows
}

type localRows struct {
	rows []domain.Extension
	err  error
}

func (s *Skills) locals() *extLocals { return &extLocals{s: s, seen: map[Target]localRows{}} }

// find busca en una cuenta la extensión del usuario con esa clave (nil si
// no está); la de la cuenta, antes que la del equipo.
func (l *extLocals) find(ctx context.Context, tg Target, key string) (*domain.Extension, error) {
	lr, ok := l.seen[tg]
	if !ok {
		list, err := l.s.d.Ext.List(ctx, tg, ExtQuery{Origins: []domain.ExtOrigin{domain.OriginUser}})
		lr = localRows{rows: list.Items, err: err}
		l.seen[tg] = lr
	}
	if lr.err != nil {
		return nil, lr.err
	}
	var out *domain.Extension
	for i := range lr.rows {
		x := &lr.rows[i]
		if x.Key == key && x.Origin == domain.OriginUser && (out == nil || x.Scope == domain.ScopeAccount) {
			out = x
		}
	}
	return out, nil
}

// line compara x con este equipo: en la cuenta principal y, si no está ahí,
// en las demás.
func (l *extLocals) line(ctx context.Context, v *view, x *domain.HubExt) HubExtLine {
	out := extLine(x)
	row, err := l.anywhere(ctx, x)
	switch {
	case err != nil:
		out.Status, out.Note = SyncUnknown, err.Error()
	case row == nil:
		out.Status = SyncServerOnly
	default:
		out.Account, out.Scope = row.Account, row.Scope
		out.Status = classifyExt(row.Hash, extBase(v, extPlace(x.Tool, row.Account, row.Scope), x.Key()), x.Head())
	}
	return out
}

func (l *extLocals) anywhere(ctx context.Context, x *domain.HubExt) (*domain.Extension, error) {
	key := domain.ExtKey(x.Kind, x.Name)
	row, err := l.find(ctx, Target{Tool: x.Tool}, key)
	if err != nil || row != nil {
		return row, err
	}
	accs, err := l.s.d.Ext.d.Accounts.ListAccounts(ctx, x.Tool)
	if err != nil {
		return nil, err
	}
	var failed error
	for _, acc := range accs {
		row, err := l.find(ctx, Target{Tool: x.Tool, Account: acc.Name}, key)
		if row != nil {
			return row, nil
		}
		if failed == nil {
			failed = err
		}
	}
	return nil, failed // sin mirarlas todas no se sabe si está aquí
}

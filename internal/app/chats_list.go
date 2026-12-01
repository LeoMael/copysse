package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ChatSort es el orden de la lista (de mayor a menor).
type ChatSort string

// Órdenes de la lista.
const (
	SortUsed    ChatSort = "used"
	SortSize    ChatSort = "size"
	SortCreated ChatSort = "created"
)

// ChatListRequest es qué conversaciones se quieren.
type ChatListRequest struct {
	// Target: sin Tool, la herramienta por defecto; sin Account, la
	// principal. Con AllAccounts, todas las cuentas de Tool o, sin Tool, de
	// todas las herramientas.
	Target      Target
	AllAccounts bool
	Cwd         string // carpeta del proyecto (física), sin All
	All         bool
	Open        bool          // solo las abiertas
	Sort        ChatSort      // "" = SortUsed
	OlderThan   time.Duration // sin usar desde hace al menos esto (0 = todas)
}

// ChatList es el resultado de Chats.List.
type ChatList struct {
	Request ChatListRequest
	Rows    []ChatRow
	// Processes son los agentes de este usuario cuya conversación no se sabe.
	Processes []AgentProcess
	Size      int64 // lo que ocupan las filas
	Warnings  []domain.Warning
}

// AgentProcess es un proceso que es una herramienta.
type AgentProcess struct {
	Tool domain.ToolID
	domain.Process
}

// List lista las conversaciones de este equipo. Solo lee y no se conecta.
func (c *Chats) List(ctx context.Context, req ChatListRequest) (*ChatList, error) {
	scopes, err := c.listScopes(ctx, req)
	if err != nil {
		return nil, err
	}
	list := &ChatList{Request: req}
	for _, s := range scopes {
		if _, tracks := As[AgentTracker](s.tool); req.Open && !tracks {
			continue // no se sabe qué tiene abierto
		}
		rows, ws, err := c.rowsOf(ctx, s, SessionQuery{Cwd: req.Cwd, All: req.All})
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil && len(scopes) == 1 {
			return nil, fmt.Errorf("listar las conversaciones de %s: %w", s.tool.ID(), err)
		}
		if err != nil && !absent(ctx, s.tool) {
			ws = append(ws, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf("no se pudieron leer las de %s (%s): %v",
				s.tool.ID(), s.acc.Name, err)})
		}
		list.Rows, list.Warnings = append(list.Rows, rows...), append(list.Warnings, ws...)
	}
	list.Warnings = append(list.Warnings, c.annotate(ctx, scopes, list)...)
	list.filter(c.now())
	list.sort()
	for _, r := range list.Rows {
		list.Size += r.Chat.Size
	}
	return list, ctx.Err()
}

// listScopes son las cuentas de req.
func (c *Chats) listScopes(ctx context.Context, req ChatListRequest) ([]chatScope, error) {
	tg := req.Target
	switch {
	case req.AllAccounts && tg.Account != "":
		return nil, usageError("todas las cuentas y una cuenta a la vez no se pueden pedir")
	case !slices.Contains([]ChatSort{"", SortUsed, SortSize, SortCreated}, req.Sort):
		return nil, usageError("orden %q desconocido (used, size o created)", text.Sanitize(string(req.Sort)))
	case req.OlderThan < 0:
		return nil, usageError("antigüedad no válida")
	case !req.AllAccounts && tg.Tool == "":
		tg.Tool = domain.DefaultTool
	}
	if !req.AllAccounts && tg.Account == "" {
		tg.Account = domain.DefaultAccount
	}
	return c.scopes(ctx, tg)
}

// rowsOf son las conversaciones de una cuenta, sin estado.
func (c *Chats) rowsOf(ctx context.Context, s chatScope, q SessionQuery) ([]ChatRow, []domain.Warning, error) {
	var chats []domain.Chat
	var ws []domain.Warning
	var err error
	if cat, ok := As[ChatCatalog](s.tool); ok {
		chats, ws, err = cat.ListChats(ctx, s.acc, q)
	} else if cat, ok := As[SessionCatalog](s.tool); ok {
		var list []domain.Session
		list, ws, err = cat.ListSessions(ctx, s.acc, q)
		chats = plainChats(list)
	}
	return newRows(s, chats), ws, err
}

// plainChats son las sesiones de una herramienta sin ChatCatalog.
func plainChats(list []domain.Session) []domain.Chat {
	var out []domain.Chat
	for _, s := range list {
		out = append(out, domain.Chat{Session: s, LogSize: s.Size,
			Approx: []string{domain.ApproxMessages, domain.ApproxLastUsed, domain.ApproxCreated}})
	}
	return out
}

func newRows(s chatScope, chats []domain.Chat) []ChatRow {
	var out []ChatRow
	for _, ch := range chats {
		ch.Tool = s.tool.ID()
		out = append(out, ChatRow{Chat: ch, Account: s.acc, State: domain.ChatIdle})
	}
	return out
}

// filter aplica Open y OlderThan. Una sin fecha nunca es antigua.
func (l *ChatList) filter(now time.Time) {
	req := l.Request
	l.Rows = slices.DeleteFunc(l.Rows, func(r ChatRow) bool {
		used := r.Chat.Used()
		old := !used.IsZero() && now.Sub(used) >= req.OlderThan
		return req.Open && r.Open == nil || req.OlderThan > 0 && !old
	})
	if !req.All {
		l.Processes = slices.DeleteFunc(l.Processes, func(p AgentProcess) bool { return p.Cwd != req.Cwd })
	}
}

func (l *ChatList) sort() {
	slices.SortStableFunc(l.Rows, func(a, b ChatRow) int {
		n := 0
		switch l.Request.Sort {
		case SortSize:
			n = int(min(max(b.Chat.Size-a.Chat.Size, -1), 1))
		case SortCreated:
			n = b.Chat.Created.Compare(a.Chat.Created)
		}
		if n == 0 {
			n = b.Chat.Used().Compare(a.Chat.Used())
		}
		if n == 0 {
			n = strings.Compare(a.Chat.ID, b.Chat.ID)
		}
		return n
	})
}

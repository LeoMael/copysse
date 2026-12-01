package app

import (
	"context"
	"fmt"
	"slices"
	"time"

	"copysse/internal/domain"
)

// annotate pone a las filas de list su estado. Lo que no se puede saber es
// un aviso.
func (c *Chats) annotate(ctx context.Context, scopes []chatScope, list *ChatList) []domain.Warning {
	var ws []domain.Warning
	warn := func(what string, err error) {
		if err != nil {
			ws = append(ws, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf("%s: %v", what, err)})
		}
	}
	st, err := c.openState(ctx, scopes)
	warn("no se pudo saber qué está abierto", err)
	hands, err := c.handoffs(ctx)
	warn("no se pudieron leer los traspasos de este equipo", err)
	hubs, err := c.hubs(ctx)
	warn("no se pudo leer lo último sincronizado", err)
	list.Processes = st.unknown
	for i := range list.Rows {
		r := &list.Rows[i]
		if o, ok := st.open[r.key()]; ok {
			r.Open = &o
		}
		if h, ok := hands[domain.ChatKey(r.Chat.Tool, r.Chat.ID)]; ok {
			r.Handoff = &h
		}
		r.Hub = hubOf(hubs, r.Chat)
		r.State = stateOf(*r)
	}
	return ws
}

func stateOf(r ChatRow) string {
	switch {
	case r.Open != nil:
		return domain.ChatOpen
	case r.Handoff != nil:
		return domain.ChatHandedOff
	}
	return domain.ChatIdle
}

// openState es qué está abierto ahora.
type openState struct {
	open map[chatKey]domain.OpenChat
	// unknown son los agentes cuya conversación no se sabe.
	unknown []AgentProcess
}

// openState mira los procesos de este usuario y las conversaciones abiertas
// de todas las cuentas de las herramientas de scopes.
func (c *Chats) openState(ctx context.Context, scopes []chatScope) (*openState, error) {
	st := &openState{open: map[chatKey]domain.OpenChat{}}
	procs, err := c.d.Procs.Processes(ctx, func(p domain.Process) bool { return len(trackedBy(scopes, p)) > 0 })
	if err != nil {
		return st, err
	}
	for _, t := range toolsOf(scopes) {
		tracker, ok := As[AgentTracker](t)
		if !ok {
			continue
		}
		mine := slices.DeleteFunc(slices.Clone(procs), func(p domain.Process) bool { return !tracker.AgentProcess(p) })
		known, err := c.openIn(ctx, t, tracker, mine, st)
		if err != nil {
			return st, err
		}
		for _, p := range unknownOf(mine, known) {
			st.unknown = append(st.unknown, AgentProcess{Tool: t.ID(), Process: p})
		}
	}
	return st, nil
}

// openIn apunta en st lo abierto en las cuentas de t y devuelve los pids
// cuya conversación se sabe.
func (c *Chats) openIn(ctx context.Context, t Tool, tr AgentTracker, procs []domain.Process, st *openState) (map[int]bool, error) {
	accs, err := c.d.Accounts.ListAccounts(ctx, t.ID())
	if err != nil {
		return nil, err
	}
	known, started := map[int]bool{}, map[int]time.Time{}
	for _, p := range procs {
		started[p.PID] = p.Started
	}
	for _, a := range accs {
		list, err := tr.OpenChats(ctx, a, procs)
		if err != nil {
			return nil, fmt.Errorf("cuenta %s de %s: %w", a.Name, t.ID(), err)
		}
		for _, o := range list {
			known[o.PID], o.Started = true, started[o.PID]
			st.open[chatKey{t.ID(), a.Name, o.ID}] = o
		}
	}
	return known, nil
}

// unknownOf son los procesos que no están en known, sin los que lanzó otro
// de ellos (un ayudante) ni los que lanzaron a uno conocido (el envoltorio de
// node).
func unknownOf(procs []domain.Process, known map[int]bool) []domain.Process {
	parent := map[int]int{}
	for _, p := range procs {
		parent[p.PID] = p.PPID
	}
	wraps := map[int]bool{}
	for pid := range known {
		wraps[parent[pid]] = true
	}
	var out []domain.Process
	for _, p := range procs {
		if _, helper := parent[p.PPID]; !helper && !known[p.PID] && !wraps[p.PID] {
			out = append(out, p)
		}
	}
	return out
}

func toolsOf(scopes []chatScope) []Tool {
	var out []Tool
	for _, s := range scopes {
		if !slices.ContainsFunc(out, func(t Tool) bool { return t.ID() == s.tool.ID() }) {
			out = append(out, s.tool)
		}
	}
	return out
}

func trackedBy(scopes []chatScope, p domain.Process) []Tool {
	return slices.DeleteFunc(toolsOf(scopes), func(t Tool) bool {
		tr, ok := As[AgentTracker](t)
		return !ok || !tr.AgentProcess(p)
	})
}

// handoffs son los traspasos de este equipo, vivos o no, y los que llegaron
// a él, por conversación.
func (c *Chats) handoffs(ctx context.Context) (map[string]ChatHandoff, error) {
	out := map[string]ChatHandoff{}
	here, err := c.d.Here.List("")
	if err != nil {
		return out, err
	}
	for _, h := range here {
		out[domain.ChatKey(h.Spec.Tool, h.Spec.Chat)] = ChatHandoff{ID: h.Spec.ID}
	}
	recs, err := c.d.Records.List(ctx)
	if err != nil {
		return out, err
	}
	for _, r := range recs {
		out[domain.ChatKey(r.Tool, r.Chat)] = ChatHandoff{ID: r.ID, Server: r.Server}
	}
	return out, nil
}

// hubBase es lo último sincronizado de una conversación.
type hubBase struct {
	server, space string
	size          int64
}

// hubs es lo que este equipo sabe de lo subido. Si está en varios espacios,
// gana el personal.
func (c *Chats) hubs(ctx context.Context) (map[string]hubBase, error) {
	out := map[string]hubBase{}
	servers, err := c.d.Servers.ListServers(ctx)
	if err != nil {
		return out, err
	}
	for _, s := range servers {
		spaces, err := c.d.Keys.KnownSpaces(ctx, s.Name)
		if err != nil {
			return out, err
		}
		for _, space := range spaces {
			st, err := c.d.State.Load(ctx, s.Name, space)
			if err != nil {
				return out, err
			}
			addBases(out, s.Name, space, st)
		}
	}
	return out, nil
}

func addBases(out map[string]hubBase, server, space string, st domain.SyncState) {
	for key, b := range st.Chats {
		old, seen := out[key]
		if b == nil || b.Rev == 0 || seen && (old.space == domain.PersonalSpace || space != domain.PersonalSpace) {
			continue // una rama que aún no se subió, o ya se apuntó otra
		}
		out[key] = hubBase{server: server, space: space, size: b.LogSize}
	}
}

func hubOf(hubs map[string]hubBase, ch domain.Chat) *ChatHub {
	b, ok := hubs[domain.ChatKey(ch.Tool, ch.ID)]
	if !ok {
		return nil
	}
	h := &ChatHub{Server: b.server, Space: b.space, Status: SyncLocalNewer}
	if b.size == ch.LogSize {
		h.Status = SyncUpToDate
	}
	return h
}

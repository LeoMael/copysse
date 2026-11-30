package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/domain"
)

// localChat es una conversación de este equipo que puede ir al servidor.
type localChat struct {
	tool    Tool
	acc     domain.Account
	session domain.Session
	log     string // registro principal (SessionLogger)
}

func (lc localChat) key() string { return domain.ChatKey(lc.tool.ID(), lc.session.ID) }

// chatSelection es qué conversaciones locales mirar.
type chatSelection struct {
	tg  Target   // herramienta ("" = todas las que admiten el servidor) y cuenta
	ids []string // ids concretos (de cualquier proyecto)
	all bool     // todos los proyectos
	cwd string   // carpeta del proyecto (sin ids ni all)
}

// hubTool dice si la herramienta tiene todo lo que necesita el servidor
// (la capacidad Hub de Capabilities).
func hubTool(t Tool) bool {
	_, cat := As[SessionCatalog](t)
	_, exp := As[SessionExporter](t)
	_, imp := As[SessionImporter](t)
	_, log := As[SessionLogger](t)
	return cat && exp && imp && log
}

// hubTools son las herramientas de la selección que admiten el servidor. Sin
// -t, las experimentales (agy) no entran: se suben y se listan solo cuando
// se piden con -t.
func (h *Hub) hubTools(tool domain.ToolID) ([]Tool, error) {
	if tool != "" {
		t, err := lookupTool(h.d.Tools, tool)
		if err != nil {
			return nil, err
		}
		if !hubTool(t) {
			return nil, h.hubUnsupported(t)
		}
		return []Tool{t}, nil
	}
	var out []Tool
	for _, t := range h.d.Tools.All() {
		if _, exp := Describe(t); hubTool(t) && !exp {
			out = append(out, t)
		}
	}
	return out, nil
}

// hubUnsupported dice que t no puede usar el servidor y cuáles sí.
func (h *Hub) hubUnsupported(t Tool) error {
	var names []string
	for _, o := range h.d.Tools.All() {
		if hubTool(o) {
			names = append(names, toolName(h.d.Tools, o.ID()))
		}
	}
	name, _ := Describe(t)
	return &hubUnsupportedError{msg: fmt.Sprintf("las conversaciones en tu servidor no están disponibles para %s "+
		"(sí para %s)", name, strings.Join(names, " y "))}
}

// localChats lista las conversaciones de la selección con su registro.
func (h *Hub) localChats(ctx context.Context, sel chatSelection) ([]localChat, error) {
	tools, err := h.hubTools(sel.tg.Tool)
	if err != nil {
		return nil, err
	}
	var out []localChat
	for _, t := range tools {
		acc, err := h.d.Accounts.Resolve(ctx, t.ID(), sel.tg.Account)
		if err != nil {
			if sel.tg.Tool == "" && sel.tg.Account != "" {
				continue // la cuenta nombrada es de otra herramienta
			}
			return nil, fmt.Errorf("cuenta de %s: %w", t.ID(), err)
		}
		list, err := h.toolSessions(ctx, t, acc, sel)
		if err != nil {
			return nil, err
		}
		for _, ss := range list {
			lc, err := h.withLog(ctx, t, acc, ss)
			if err != nil {
				return nil, err
			}
			out = append(out, lc)
		}
	}
	return out, nil
}

func (h *Hub) toolSessions(ctx context.Context, t Tool, acc domain.Account, sel chatSelection) ([]domain.Session, error) {
	cat := t.(SessionCatalog)
	if len(sel.ids) == 0 {
		list, _, err := cat.ListSessions(ctx, acc, SessionQuery{Cwd: sel.cwd, All: sel.all})
		if err != nil {
			return nil, fmt.Errorf("listar las conversaciones de %s: %w", t.ID(), err)
		}
		return normalizeSessions(t.ID(), list), nil
	}
	var out []domain.Session
	for i, id := range sel.ids {
		if slices.Contains(sel.ids[:i], id) {
			continue // repetido: una sola versión en la subida
		}
		found, err := h.findLocal(ctx, t, acc, id)
		if err != nil {
			return nil, err
		}
		if found != nil {
			out = append(out, found.session)
		}
	}
	return out, nil
}

// findLocal busca un id en la cuenta (nil si no está). Un id en varios
// proyectos es un error: no se sabría cuál subir.
func (h *Hub) findLocal(ctx context.Context, t Tool, acc domain.Account, id string) (*localChat, error) {
	cat, ok := As[SessionCatalog](t)
	if !ok {
		return nil, nil
	}
	found, err := cat.FindSession(ctx, acc, id)
	if err != nil {
		// Un id con la forma de otra herramienta no está aquí.
		return nil, nil
	}
	switch len(found) {
	case 0:
		return nil, nil
	case 1:
	default:
		return nil, fmt.Errorf("la conversación %s está en %d proyectos de %s; no sé cuál usar", id, len(found), t.ID())
	}
	found[0].Tool = t.ID()
	lc, err := h.withLog(ctx, t, acc, found[0])
	if err != nil {
		return nil, err
	}
	return &lc, nil
}

func (h *Hub) withLog(ctx context.Context, t Tool, acc domain.Account, ss domain.Session) (localChat, error) {
	log, err := t.(SessionLogger).SessionLog(ctx, acc, ss.ID)
	if err != nil {
		return localChat{}, fmt.Errorf("registro de la conversación %s: %w", ss.ID, err)
	}
	return localChat{tool: t, acc: acc, session: ss, log: log}, nil
}

// stat mide el registro de lc.
func (h *Hub) stat(lc localChat) (*LogStat, error) {
	st, err := h.d.Logs.LogStat(lc.log)
	if err != nil {
		return nil, fmt.Errorf("leer el registro de %s: %w", lc.session.ID, err)
	}
	return &st, nil
}

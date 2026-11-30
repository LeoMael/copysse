package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// ForkedChat es una rama creada porque dos líneas se separaron: lo de este
// equipo sigue entero con el id nuevo y el id original pasa a tener la
// versión del servidor.
type ForkedChat struct {
	Tool   domain.ToolID
	ID     string
	NewID  string
	Reason string // "diverged"
}

// installSpec es un chat del servidor que se instala aquí.
type installSpec struct {
	chat    *domain.HubChat
	tg      Target
	destCwd string
	force   bool
}

// installChat descifra e importa la última versión del chat (el objeto ya
// está bajado en dir) y anota como base el registro tal como quedó aquí.
func (h *Hub) installChat(ctx context.Context, v *view, s installSpec, dir string, c Confirmer) (*ImportResult, error) {
	head := s.chat.Head()
	req := ImportRequest{DestCwd: s.destCwd, Force: s.force}
	ic := scope(c, domain.ConfirmApply, domain.ConfirmReplace)
	res, err := h.importChat(ctx, v, head.Object, dir, s.tg, req, ic)
	if err != nil {
		return res, fmt.Errorf("instalar %s: %w", s.chat.ID, err)
	}
	t, err := lookupTool(h.d.Tools, s.chat.Tool)
	if err != nil {
		return res, err
	}
	lc, err := h.findLocal(ctx, t, res.Preview.Account, s.chat.ID)
	if err != nil || lc == nil {
		return res, fmt.Errorf("la conversación %s no aparece tras instalarla: %w", s.chat.ID, err)
	}
	st, err := h.stat(*lc)
	if err != nil {
		return res, err
	}
	key := domain.ChatKey(s.chat.Tool, s.chat.ID)
	v.state.Chats[key] = &domain.SyncBase{Rev: head.N, Object: head.Object, LogSize: st.Size, LogSHA: st.SHA}
	return res, nil
}

// resolveDiverged separa las líneas sin perder nada: copia lo local a una
// rama con id nuevo (el original no se toca hasta tener la copia), instala
// en el id original la versión del servidor (con respaldo de fsx) y
// devuelve la rama, que se subirá como chat nuevo con su padre.
func (h *Hub) resolveDiverged(ctx context.Context, v *view, lc localChat, chat *domain.HubChat, dir string, c Confirmer) (*localChat, ForkedChat, error) {
	forker, ok := As[SessionForker](lc.tool)
	if !ok {
		return nil, ForkedChat{}, fmt.Errorf("crear una copia aparte en %s: %w", lc.tool.ID(), ErrUnsupported)
	}
	newID := h.d.NewID()
	plan, err := forker.PlanFork(ctx, lc.acc, lc.session.ID, newID)
	if err != nil {
		return nil, ForkedChat{}, fmt.Errorf("preparar la copia aparte de %s: %w", lc.session.ID, err)
	}
	if _, err := h.d.FS.Apply(context.WithoutCancel(ctx), plan.Install, fsplan.ApplyOptions{Now: h.now()}); err != nil {
		return nil, ForkedChat{}, fmt.Errorf("crear la copia aparte de %s: %w", lc.session.ID, err)
	}
	parent := &domain.ChatParent{ID: lc.session.ID}
	if b := v.state.Chats[lc.key()]; b != nil {
		parent.Rev = b.Rev
	}
	v.state.Chats[domain.ChatKey(lc.tool.ID(), newID)] = &domain.SyncBase{Parent: parent}
	if err := h.saveState(ctx, v); err != nil {
		return nil, ForkedChat{}, err
	}
	spec := installSpec{chat: chat, tg: Target{Tool: lc.tool.ID(), Account: lc.acc.Name}, destCwd: lc.session.Cwd, force: true}
	if _, err := h.installChat(ctx, v, spec, dir, c); err != nil {
		return nil, ForkedChat{}, err
	}
	branch, err := h.findLocal(ctx, lc.tool, lc.acc, newID)
	if err != nil || branch == nil {
		return nil, ForkedChat{}, fmt.Errorf("la copia aparte %s no aparece: %w", newID, err)
	}
	return branch, ForkedChat{Tool: lc.tool.ID(), ID: lc.session.ID, NewID: newID, Reason: "diverged"}, nil
}

// fetchHeads baja a dir la última versión de cada chat, cada una con el
// tamaño que fija el índice.
func (h *Hub) fetchHeads(ctx context.Context, v *view, chats []*domain.HubChat, dir string) error {
	seen := map[string]bool{}
	var objs []HubObject
	for _, ch := range chats {
		if r := ch.Head(); !seen[r.Object] {
			seen[r.Object] = true
			objs = append(objs, HubObject{Name: r.Object, Size: r.Size})
		}
	}
	err := h.d.Reader.FetchObjects(ctx, v.srv, v.space, objs, dir)
	if errors.Is(err, ErrObjectGone) {
		return h.goneObjects(ctx, v, chats, err)
	}
	return err
}

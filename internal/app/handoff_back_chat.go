package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Qué pasó con la conversación al volver.
const (
	ChatReplaced  = "replaced"  // aquí seguía igual: se reemplazó (con respaldo)
	ChatForked    = "forked"    // también cambió aquí: lo de aquí es una rama
	ChatInstalled = "installed" // aquí ya no estaba
	ChatReturned  = "returned"  // ya había vuelto antes: solo faltaba limpiar el servidor
)

// localChat es la conversación del traspaso en este equipo (nil si ya no
// está).
func (h *Handoff) localChat(ctx context.Context, rec *domain.HandoffRecord) (*localChat, error) {
	t, err := lookupTool(h.d.Hub.d.Tools, rec.Tool)
	if err != nil {
		return nil, err
	}
	acc, err := h.d.Hub.d.Accounts.Resolve(ctx, rec.Tool, rec.Account)
	if err != nil {
		return nil, err
	}
	return h.d.Hub.findLocal(ctx, t, acc, rec.Chat)
}

// returnChat instala la conversación que vuelve del servidor en su id (con
// respaldo de fsx), con su memoria si withMemory (ya se preguntó, en
// askMemory). Si aquí también cambió desde que se fue, antes se copia lo de
// aquí a una rama con id nuevo: nunca se pisa nada (§5.7, paso 5).
func (h *Handoff) returnChat(ctx context.Context, rec *domain.HandoffRecord, pkg string, withMemory bool, c Confirmer) (string, string, error) {
	lc, err := h.localChat(ctx, rec)
	if err != nil {
		return "", "", err
	}
	how, forkID := ChatInstalled, ""
	if lc != nil {
		st, err := h.d.Hub.stat(*lc)
		if err != nil {
			return "", "", err
		}
		how = ChatReplaced
		if st.Size != rec.ChatSize || st.SHA != rec.ChatSHA {
			if forkID, err = h.forkLocal(ctx, *lc); err != nil {
				return "", "", err
			}
			how = ChatForked
		}
	}
	req := ImportRequest{DestCwd: rec.Cwd, Force: lc != nil, WithMemory: withMemory}
	ic := scope(c, domain.ConfirmApply, domain.ConfirmReplace, domain.ConfirmMemory)
	if _, err := h.d.Hub.d.Sessions.ImportSessions(ctx, pkg, Target{Tool: rec.Tool, Account: rec.Account}, req, ic); err != nil {
		return "", "", fmt.Errorf("traer la conversación: %w", err)
	}
	return how, forkID, nil
}

// forkLocal copia la conversación de aquí a una rama con id nuevo.
func (h *Handoff) forkLocal(ctx context.Context, lc localChat) (string, error) {
	forker, ok := As[SessionForker](lc.tool)
	if !ok {
		return "", fmt.Errorf("la conversación cambió aquí y en el servidor, y %s no sabe copiarla aparte: %w",
			lc.tool.ID(), ErrUnsupported)
	}
	newID := h.d.Hub.d.NewID()
	plan, err := forker.PlanFork(ctx, lc.acc, lc.session.ID, newID)
	if err != nil {
		return "", fmt.Errorf("preparar la copia aparte de %s: %w", lc.session.ID, err)
	}
	if _, err := h.d.Hub.d.FS.Apply(context.WithoutCancel(ctx), plan.Install, fsplan.ApplyOptions{Now: h.now()}); err != nil {
		return "", fmt.Errorf("crear la copia aparte de %s: %w", lc.session.ID, err)
	}
	return newID, nil
}

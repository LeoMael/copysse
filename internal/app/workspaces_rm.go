package app

import (
	"context"
	"fmt"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// WorkspaceRemoveRequest es `space rm`.
type WorkspaceRemoveRequest struct {
	Server, Name string
	DryRun       bool
}

// WorkspaceRemoveResult es el resultado de Remove.
type WorkspaceRemoveResult struct {
	Server, Name    string
	Freed           int64
	Also            []string
	LocalKeyRemoved bool
	DryRun          bool
	Preview         *WorkspacePreview
}

// Remove borra un workspace entero del servidor, para todos los equipos
// (peligro: space_rm), y su llave de aquí. Lo que ya se bajó sigue donde está.
func (w *Workspaces) Remove(ctx context.Context, req WorkspaceRemoveRequest, c Confirmer) (*WorkspaceRemoveResult, error) {
	if err := domain.ValidWorkspaceName(req.Name); err != nil {
		return nil, usageError("%v", err)
	}
	list, err := w.List(ctx, WorkspaceListRequest{Server: req.Server})
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(list.Workspaces, func(l WorkspaceLine) bool { return l.Name == req.Name })
	if i < 0 {
		return nil, spaceMissing(list.Server, req.Name)
	}
	pv := &WorkspacePreview{Server: list.Server, Remove: true, Line: list.Workspaces[i], DryRun: req.DryRun}
	if pv.Line.Open {
		w.count(ctx, list.Server, &pv.Line)
	}
	if extSpaceOf(req.Name) != req.Name {
		pv.Also = []string{extSpaceOf(req.Name)}
	}
	res := &WorkspaceRemoveResult{Server: list.Server.Name, Name: req.Name, Freed: pv.Line.Size, Also: pv.Also, DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, spaceRmAsk(pv)); err != nil {
		return nil, err
	}
	if err := w.d.Hub.d.Spaces.RemoveWorkspace(ctx, list.Server, req.Name); err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx) // allí ya no está
	if res.LocalKeyRemoved, err = w.forgetKey(ctx, list.Server, req.Name); err != nil {
		return res, err
	}
	return res, w.d.Hub.memo(ctx, list.Server, func(m *domain.WorkspaceMemo) {
		delete(m.Known, req.Name)
		if m.Last == req.Name {
			m.Last = ""
		}
	})
}

func spaceRmAsk(pv *WorkspacePreview) domain.Confirmation {
	l := pv.Line
	what := "todo lo que tiene (no se puede leer desde aquí)"
	if l.Chats != nil && l.Skills != nil {
		what = text.Pluralf(*l.Chats, "%d conversación", "%d conversaciones") + ", " +
			text.Pluralf(*l.Skills, "%d skill", "%d skills") + " y " + text.Pluralf(l.Creds, "%d entrega de cuenta", "%d entregas de cuenta")
	}
	return domain.Confirmation{ID: domain.ConfirmSpaceRm, Danger: true, Text: fmt.Sprintf(
		"Se borra el workspace %s de %s, para todos tus equipos, con %s. No se puede deshacer. Lo que ya bajaste se queda donde está. ¿Borrar?",
		l.Name, pv.Server.Name, what)}
}

package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// workspaceOf es el workspace de tg: el nombrado, el último usado o, si no se
// usó ninguno, «personal» si este equipo tiene su llave (así sigue igual quien
// viene de la v0.4).
func (h *Hub) workspaceOf(ctx context.Context, srv domain.Server, tg HubTarget) (string, error) {
	if tg.Workspace != "" {
		if err := domain.ValidWorkspaceName(tg.Workspace); err != nil {
			return "", usageError("%v", err)
		}
		return tg.Workspace, nil
	}
	if h.d.Memo == nil {
		return domain.PersonalSpace, nil
	}
	memo, err := h.d.Memo.LoadMemo(ctx, srv.Name)
	if err != nil {
		return "", err
	}
	if memo.Last != "" {
		return memo.Last, nil
	}
	_, err = h.d.Keys.LoadKey(ctx, srv.Name, domain.PersonalSpace)
	if errors.Is(err, ErrNotConnected) {
		return "", noWorkspace(srv)
	}
	return domain.PersonalSpace, err
}

// unlock pone en v la llave de key (el espacio cuya llave abre v) o, sin ella,
// decide si es un workspace sin cifrar. Con una llave guardada aquí siempre va
// cifrado, diga lo que diga el servidor.
func (h *Hub) unlock(ctx context.Context, v *view, key string) (err error) {
	if v.identity, err = h.d.Keys.LoadKey(ctx, v.srv.Name, key); err == nil {
		v.recipient, err = h.d.Cipher.Recipient(v.identity)
		return err
	}
	if v.team || h.d.Memo == nil || !errors.Is(err, ErrNotConnected) {
		return err
	}
	memo, err := h.d.Memo.LoadMemo(ctx, v.srv.Name)
	if err != nil {
		return err
	}
	seen, known := memo.Known[key]
	if !known || seen.Encrypted {
		w, err := h.workspaceInfo(ctx, v.srv, key)
		if err != nil {
			return err
		}
		if err := h.noteSpaces(ctx, v.srv, *w); err != nil {
			return err
		}
		switch {
		case w.Encrypted:
			return spaceLocked(v.srv, key)
		case known, key == domain.PersonalSpace: // «personal» va siempre con frase
			return spaceDowngrade(v.srv, key)
		}
	}
	v.plain, v.plainOK = true, seen.PlainOK
	return nil
}

// workspaceInfo es lo que el servidor dice ahora de un workspace.
func (h *Hub) workspaceInfo(ctx context.Context, srv domain.Server, name string) (*domain.WorkspaceInfo, error) {
	if h.d.Spaces == nil {
		return nil, fmt.Errorf("%w: falta WorkspaceAdmin", ErrMisconfig)
	}
	list, _, err := h.d.Spaces.Workspaces(ctx, srv)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Name == name {
			return &list[i], nil
		}
	}
	return nil, spaceMissing(srv, name)
}

// listSpaces es lo que hay en el servidor, y lo recuerda (noteSpaces).
func (h *Hub) listSpaces(ctx context.Context, srv domain.Server) ([]domain.WorkspaceInfo, *domain.LooseInfo, error) {
	list, loose, err := h.d.Spaces.Workspaces(ctx, srv)
	if err != nil {
		return nil, nil, err
	}
	return list, loose, h.noteSpaces(ctx, srv, list...)
}

// noteSpaces recuerda cómo se vio cada workspace la primera vez. Uno que se vio
// cifrado lo sigue estando: esa es la protección contra la degradación.
func (h *Hub) noteSpaces(ctx context.Context, srv domain.Server, ws ...domain.WorkspaceInfo) error {
	memo, err := h.d.Memo.LoadMemo(ctx, srv.Name)
	if err != nil {
		return err
	}
	var fresh []domain.WorkspaceInfo
	for _, w := range ws {
		if s, ok := memo.Known[w.Name]; !ok || w.Encrypted && !s.Encrypted {
			fresh = append(fresh, w)
		}
	}
	if len(fresh) == 0 {
		return nil
	}
	return h.memo(ctx, srv, func(m *domain.WorkspaceMemo) {
		for _, w := range fresh {
			// «personal» va siempre con frase, diga lo que diga el servidor.
			enc := w.Encrypted || w.Name == domain.PersonalSpace
			m.Known[w.Name] = domain.WorkspaceSeen{Encrypted: enc, FirstSeen: h.now()}
		}
	})
}

func (h *Hub) memo(ctx context.Context, srv domain.Server, change func(*domain.WorkspaceMemo)) error {
	if h.d.Memo == nil {
		return nil
	}
	if err := h.d.Memo.UpdateMemo(context.WithoutCancel(ctx), srv.Name, change); err != nil {
		return fmt.Errorf("anotar los workspaces de %s en este equipo: %w", srv.Name, err)
	}
	return nil
}

// openUsed abre el espacio de tg y lo deja como el último usado.
func (h *Hub) openUsed(ctx context.Context, tg HubTarget) (*view, error) {
	v, err := h.open(ctx, tg)
	if err != nil {
		return nil, err
	}
	return v, h.used(ctx, v.srv, tg, v.space)
}

// used recuerda el workspace si se nombró. Sin nombrarlo ya era el último, o el
// personal de siempre.
func (h *Hub) used(ctx context.Context, srv domain.Server, tg HubTarget, space string) error {
	if tg.Workspace == "" || h.d.Memo == nil {
		return nil
	}
	if m, err := h.d.Memo.LoadMemo(ctx, srv.Name); err == nil && m.Last == space {
		return nil
	}
	return h.memo(ctx, srv, func(m *domain.WorkspaceMemo) { m.Last = space })
}

// maybeChanged: un fallo que puede venir de que el workspace ya no es el que era.
func maybeChanged(err error) bool {
	return errors.Is(err, ErrIntegrity) || errors.Is(err, ErrHubMissing) || errors.Is(err, ErrUploadRejected)
}

// whyUnreadable explica un índice que no se puede leer o que no está: puede que
// el workspace se borrara, o que ahora vaya de otra forma. key es el espacio
// cuya llave lo abre.
func (h *Hub) whyUnreadable(ctx context.Context, v *view, key string, err error) error {
	if v.team || h.d.Spaces == nil || !maybeChanged(err) {
		return err
	}
	w, werr := h.workspaceInfo(ctx, v.srv, key)
	switch {
	case errors.Is(werr, ErrHubMissing):
		return werr
	case werr != nil:
		return err
	case !v.plain && !w.Encrypted:
		return spaceDowngrade(v.srv, key)
	case v.plain && w.Encrypted:
		if nerr := h.noteSpaces(ctx, v.srv, *w); nerr != nil {
			return nerr
		}
		return spaceLocked(v.srv, key)
	}
	return err
}

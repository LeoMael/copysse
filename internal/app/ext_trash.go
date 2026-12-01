package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// TrashList son las extensiones de la papelera, la última primero. Lo que
// lleva más de 30 días se borra antes de listar.
func (s *Skills) TrashList(ctx context.Context) ([]domain.ExtTrashed, []domain.Warning, error) {
	all, warns, err := s.d.Trash.ListExt(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	var keep []domain.ExtTrashed
	var old []string
	for _, t := range all {
		if s.now().Before(t.Expires()) {
			keep = append(keep, t)
		} else {
			old = append(old, t.ID)
		}
	}
	if len(old) > 0 {
		if err := s.d.Trash.DeleteExt(ctx, old); err != nil {
			warns = append(warns, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf("no se pudo borrar lo caducado: %v", err)})
		}
	}
	return keep, warns, nil
}

// TrashRestore devuelve extensiones a su sitio. Nunca pisa nada: si en su
// sitio hay otra, es un error y siguen en la papelera. Devuelve las
// restauradas, también si una falla a mitad.
func (s *Skills) TrashRestore(ctx context.Context, ids []string) ([]domain.ExtTrashed, error) {
	if len(ids) == 0 {
		return nil, usageError("elige al menos una extensión de la papelera")
	}
	all, _, err := s.d.Trash.ListExt(ctx) // sin caducar nada: aún se puede salvar
	if err != nil {
		return nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	var picked []domain.ExtTrashed
	for _, id := range ids {
		t, err := pickTrashed(all, id)
		if err != nil {
			return nil, err
		}
		if err := s.mayRestore(ctx, t); err != nil {
			return nil, err
		}
		picked = append(picked, t)
	}
	var out []domain.ExtTrashed
	for _, t := range picked {
		err := s.d.Trash.RestoreExt(context.WithoutCancel(ctx), t.ID, t.Path)
		if errors.Is(err, fsplan.ErrExists) {
			return out, fmt.Errorf("en el sitio de %s ya hay otra y no se pisa; sigue en la papelera (%s): %w", t.Key(), t.ID, err)
		}
		if err != nil {
			return out, fmt.Errorf("restaurar %s: %w", t.Key(), err)
		}
		out = append(out, t)
	}
	return out, nil
}

// mayRestore: su sitio sigue siendo una carpeta de extensiones de la cuenta
// de la que salió (los datos de la papelera se vuelven a comprobar).
func (s *Skills) mayRestore(ctx context.Context, t domain.ExtTrashed) error {
	tool, err := lookupTool(s.d.Ext.d.Tools, t.Tool)
	if err != nil {
		return err
	}
	acc, err := s.d.Ext.resolve(ctx, Target{Tool: t.Tool, Account: t.Account})
	if err != nil {
		return fmt.Errorf("restaurar %s: %w", t.Key(), err)
	}
	acc.Tool = t.Tool
	roots, err := removableRoots(ctx, tool, acc)
	if err != nil {
		return err
	}
	if !removableAt(roots, t.Kind, t.Scope, t.Path) {
		return fmt.Errorf("%w: %s no salió de una carpeta de extensiones de %s", ErrExtNotYours, text.Sanitize(t.Path), accLabel(acc))
	}
	return nil
}

func pickTrashed(all []domain.ExtTrashed, id string) (domain.ExtTrashed, error) {
	var byKey []domain.ExtTrashed
	for _, t := range all {
		if t.ID == id {
			return t, nil
		}
		if t.Key() == domain.NormalizeExtName(id) {
			byKey = append(byKey, t)
		}
	}
	switch len(byKey) {
	case 1:
		return byKey[0], nil
	case 0:
		return domain.ExtTrashed{}, usageHint("no está en la papelera: "+text.Sanitize(id), " (mírala con «copysse ext trash list»)")
	}
	return domain.ExtTrashed{}, usageHint(text.Sanitize(id)+" está varias veces en la papelera: elige cuál por su identificador",
		" (míralos con «copysse ext trash list»)")
}

// ExtTrashPreview es lo que se va a borrar para siempre.
type ExtTrashPreview struct {
	Items  []domain.ExtTrashed
	Size   int64
	DryRun bool
}

func (*ExtTrashPreview) isPreview() {}

// ExtTrashEmptyRequest pide vaciar la papelera: lo que lleva en ella más de
// OlderThan (0 = todo).
type ExtTrashEmptyRequest struct {
	OlderThan time.Duration
	DryRun    bool
}

// ExtTrashEmptyResult es lo borrado.
type ExtTrashEmptyResult struct {
	Deleted []domain.ExtTrashed
	Size    int64
	DryRun  bool
	Preview *ExtTrashPreview
}

// TrashEmpty borra para siempre lo de la papelera, con la confirmación de
// peligro trash_empty.
func (s *Skills) TrashEmpty(ctx context.Context, req ExtTrashEmptyRequest, c Confirmer) (*ExtTrashEmptyResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	all, _, err := s.d.Trash.ListExt(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	pv := &ExtTrashPreview{DryRun: req.DryRun}
	var ids []string
	for _, t := range all {
		if req.OlderThan > 0 && s.now().Sub(t.DeletedAt) < req.OlderThan {
			continue
		}
		pv.Items, ids = append(pv.Items, t), append(ids, t.ID)
		pv.Size += t.Size
	}
	res := &ExtTrashEmptyResult{DryRun: req.DryRun, Preview: pv}
	if req.DryRun || len(ids) == 0 {
		return res, review(ctx, c, pv)
	}
	ask := domain.Confirmation{ID: domain.ConfirmExtTrashEmpty, Danger: true, Text: fmt.Sprintf(
		"Se %s para siempre %s de la papelera. No se puede deshacer. ¿Borrar?", text.Plural(len(ids), "borra", "borran"),
		text.Pluralf(len(ids), "%d extensión", "%d extensiones"))}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := s.d.Trash.DeleteExt(context.WithoutCancel(ctx), ids); err != nil {
		return nil, err
	}
	res.Deleted, res.Size = pv.Items, pv.Size
	return res, nil
}

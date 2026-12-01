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

// ExtTrashList es lo que hay en la papelera de extensiones.
type ExtTrashList struct {
	Items    []domain.ExtTrashed // la última primero
	Broken   []domain.TrashBroken
	Warnings []domain.Warning
}

// TrashList es la papelera. Nunca borra: lo que pasó su fecha lo borra un
// próximo Remove o abrir la app.
func (s *Skills) TrashList(ctx context.Context) (*ExtTrashList, error) {
	all, _, err := s.d.Trash.ListExt(ctx) // sus avisos son lo mismo que Broken
	if err != nil {
		return nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	broken, err := s.d.Trash.BrokenExt(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	warns := brokenWarning(broken)
	expired := 0
	for i := range all {
		all[i].Description = s.d.Secrets.Redact(all[i].Description)
		if !s.now().Before(all[i].Expires()) && !all[i].Damaged {
			expired++
		}
	}
	if expired > 0 {
		warns = append(warns, domain.Warning{Code: domain.WarnTrashHeld, Text: text.Pluralf(expired,
			"%d extensión de la papelera ya pasó sus 30 días: se borrará al mover otra a la papelera o al abrir la app, otro día",
			"%d extensiones de la papelera ya pasaron sus 30 días: se borrarán al mover otra a la papelera o al abrir la app, otro día")})
	}
	return &ExtTrashList{Items: all, Broken: broken, Warnings: warns}, nil
}

// SweepTrash borra lo que ya caducó (al abrir la app), con las salvaguardas de
// siempre: el candado, la gracia de un día y nada que no esté como se guardó.
func (s *Skills) SweepTrash(ctx context.Context) (int, error) {
	n, _, err := s.d.Trash.SweepExt(ctx, s.now())
	return n, err
}

// sweepTrash borra lo caducado después de un rm; que falle es un aviso.
func (s *Skills) sweepTrash(ctx context.Context) []domain.Warning {
	_, held, err := s.d.Trash.SweepExt(ctx, s.now())
	var out []domain.Warning
	if err != nil {
		out = append(out, domain.Warning{Code: domain.WarnPartial, Text: fmt.Sprintf("no se pudo borrar lo caducado de la papelera: %v", err)})
	}
	if held > 0 {
		out = append(out, domain.Warning{Code: domain.WarnTrashHeld, Text: text.Pluralf(held,
			"%d extensión de la papelera ya caducó, pero no está como se guardó: no se borra sola",
			"%d extensiones de la papelera ya caducaron, pero no están como se guardaron: no se borran solas")})
	}
	return out
}

// TrashRestore devuelve extensiones a su sitio. Nunca pisa nada: si en su
// sitio hay otra, es un error y siguen en la papelera. Una que no está como se
// guardó solo vuelve con damaged. Devuelve las restauradas, también si una
// falla a mitad.
func (s *Skills) TrashRestore(ctx context.Context, ids []string, damaged bool) ([]domain.ExtTrashed, error) {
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
		err := s.d.Trash.RestoreExt(context.WithoutCancel(ctx), t.ID, t.Path, damaged)
		if errors.Is(err, fsplan.ErrExists) {
			return out, fmt.Errorf("en el sitio de %s ya hay otra y no se pisa; sigue en la papelera (%s): %w", t.Key(), t.ID, err)
		}
		if errors.Is(err, ErrExtTrashDamaged) {
			return out, WithSteps(fmt.Errorf("restaurar: %w (con --damaged se devuelve como está)", err), fmt.Sprintf("restaurar: %v", err))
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
	Broken []domain.TrashBroken // las que no se pueden leer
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
	Broken  []domain.TrashBroken // borradas sin poder leerlas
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
	broken, err := s.d.Trash.BrokenExt(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer la papelera de extensiones: %w", err)
	}
	pv := &ExtTrashPreview{Broken: oldBroken(broken, s.now(), req.OlderThan), DryRun: req.DryRun}
	pv.Size = brokenSize(pv.Broken)
	var ids []string
	for _, b := range pv.Broken {
		ids = append(ids, b.ID)
	}
	for _, t := range all {
		if req.OlderThan > 0 && s.now().Sub(t.Since()) < req.OlderThan {
			continue
		}
		pv.Items, ids = append(pv.Items, t), append(ids, t.ID)
		pv.Size += t.Size
	}
	res := &ExtTrashEmptyResult{DryRun: req.DryRun, Preview: pv}
	if req.DryRun || len(ids) == 0 {
		return res, review(ctx, c, pv)
	}
	ask := domain.Confirmation{ID: domain.ConfirmExtTrashEmpty, Danger: true, Text: emptyAsk(len(pv.Items), "%d extensión", "%d extensiones",
		len(pv.Broken), pv.Size)}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := s.d.Trash.DeleteExt(context.WithoutCancel(ctx), ids); err != nil {
		return nil, err
	}
	res.Deleted, res.Broken, res.Size = pv.Items, pv.Broken, pv.Size
	return res, nil
}

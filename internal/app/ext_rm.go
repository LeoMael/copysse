package app

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtRemoveRequest pide mover extensiones a la papelera.
type ExtRemoveRequest struct {
	Pick   ExtPick
	DryRun bool
}

// ExtRemovePreview es lo que se va a mover a la papelera.
type ExtRemovePreview struct {
	Account  domain.Account
	Items    []domain.Extension
	Warnings []domain.Warning
	DryRun   bool
}

func (*ExtRemovePreview) isPreview() {}

// ExtRemoveResult es lo movido.
type ExtRemoveResult struct {
	Account domain.Account
	Removed []domain.ExtTrashed
	DryRun  bool
	Preview *ExtRemovePreview
}

// Remove mueve a la papelera extensiones del usuario, de una cuenta o del
// equipo; nunca las de plugins, la nube, el producto, la organización o un
// proyecto, ni las instrucciones (CLAUDE.md, AGENTS.md). Todas o ninguna. De
// paso borra lo que lleva más de 30 días en la papelera.
func (s *Skills) Remove(ctx context.Context, req ExtRemoveRequest, c Confirmer) (*ExtRemoveResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if len(req.Pick.Refs) == 0 {
		return nil, usageError("elige al menos una extensión")
	}
	acc, rows, roots, err := s.removable(ctx, req.Pick)
	if err != nil {
		return nil, err
	}
	pv := &ExtRemovePreview{Account: acc, Items: rows, Warnings: removeExtWarnings(acc, rows, roots), DryRun: req.DryRun}
	res := &ExtRemoveResult{Account: acc, DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return res, review(ctx, c, pv)
	}
	ask := domain.Confirmation{ID: domain.ConfirmExtRm, Text: fmt.Sprintf("¿Mover %s a la papelera? Se puede recuperar durante 30 días.",
		text.Pluralf(len(rows), "%d extensión", "%d extensiones"))}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	if err := s.sameRows(ctx, req.Pick, rows); err != nil {
		return nil, err
	}
	res.Removed, err = s.d.Trash.PutExt(context.WithoutCancel(ctx), s.trashItems(rows))
	if err != nil {
		return nil, err
	}
	_, _, err = s.TrashList(context.WithoutCancel(ctx)) // caduca lo antiguo
	return res, err
}

// removable son las filas elegidas, todas borrables, y las carpetas donde
// pueden estar.
func (s *Skills) removable(ctx context.Context, p ExtPick) (domain.Account, []domain.Extension, []ExtRoot, error) {
	t, acc, rows, err := s.rows(ctx, p)
	if err != nil {
		return acc, nil, nil, err
	}
	for _, x := range rows {
		if err := mayRemove(x); err != nil {
			return acc, nil, nil, err
		}
	}
	roots, err := removableRoots(ctx, t, acc)
	if err != nil {
		return acc, nil, nil, err
	}
	for _, x := range rows {
		if !removableAt(roots, x.Kind, x.Scope, x.Path) {
			return acc, nil, nil, fmt.Errorf("%w: %s no está en una carpeta de extensiones de la cuenta", ErrExtNotYours, x.Key)
		}
	}
	return acc, rows, roots, nil
}

func removableRoots(ctx context.Context, t Tool, acc domain.Account) ([]ExtRoot, error) {
	rm, ok := As[ExtensionRemover](t)
	if !ok {
		return nil, fmt.Errorf("borrar extensiones de %s: %w", acc.Tool, ErrUnsupported)
	}
	return rm.RemovableRoots(ctx, acc)
}

// mayRemove: solo lo del usuario, de una cuenta o del equipo, y nunca reglas.
func mayRemove(x domain.Extension) error {
	why := ""
	switch {
	case x.Kind == domain.ExtRule:
		why = "son instrucciones, y en esta versión no se borran"
	case x.Scope == domain.ScopeProject || x.Origin == domain.OriginProject:
		why = "es de un proyecto: bórrala en su repositorio"
	case x.Origin == domain.OriginPlugin:
		why = "es de un plugin"
	case x.Origin == domain.OriginSynced:
		why = "es de tu cuenta en la nube"
	case x.Origin == domain.OriginBuiltin:
		why = "viene con el producto"
	case x.Origin == domain.OriginManaged:
		why = "es de tu organización"
	case x.Origin != domain.OriginUser || x.Transfer == domain.TransferInfo:
		why = "solo se muestra"
	}
	if why == "" {
		return nil
	}
	return fmt.Errorf("%w: %s %s", ErrExtNotYours, x.Key, why)
}

// sameRows comprueba que lo que se va a mover es lo que se enseñó.
func (s *Skills) sameRows(ctx context.Context, p ExtPick, shown []domain.Extension) error {
	_, now, _, err := s.removable(ctx, p)
	if err != nil {
		return err
	}
	for i, x := range now {
		if i >= len(shown) || x.Path != shown[i].Path || x.Hash != shown[i].Hash {
			return fmt.Errorf("%w (%s): no se borró nada; vuelve a mirarla", ErrExtChanged, x.Key)
		}
	}
	return nil
}

func (s *Skills) trashItems(rows []domain.Extension) []domain.ExtTrashed {
	out := make([]domain.ExtTrashed, 0, len(rows))
	for _, x := range rows {
		out = append(out, domain.ExtTrashed{Tool: x.Tool, Account: x.Account, Kind: x.Kind, Name: x.Name, Scope: x.Scope,
			Description: x.Description, Hash: x.Hash, Size: x.Size, Path: x.Path, DeletedAt: s.now()})
	}
	return out
}

// removeExtWarnings avisa de lo que puede afectar a otras cuentas: lo del
// equipo y lo que está tras una carpeta enlazada.
func removeExtWarnings(acc domain.Account, rows []domain.Extension, roots []ExtRoot) []domain.Warning {
	var shared, linked []string
	for _, x := range rows {
		switch {
		case x.Scope == domain.ScopeMachine:
			shared = append(shared, x.Key)
		case linkedRoot(roots, x):
			linked = append(linked, x.Key)
		}
	}
	var out []domain.Warning
	if len(shared) > 0 {
		out = append(out, domain.Warning{Code: domain.WarnMachineScope, Text: fmt.Sprintf(
			"%s: no es de una cuenta, la usan todas las cuentas de %s de este equipo y dejará de estar en todas",
			strings.Join(shared, ", "), acc.Tool)})
	}
	if len(linked) > 0 {
		out = append(out, domain.Warning{Code: domain.WarnShared, Text: fmt.Sprintf(
			"%s: su carpeta es un enlace a otra, así que también dejará de estar allí (y en las cuentas que la usen)",
			strings.Join(linked, ", "))})
	}
	return out
}

// linkedRoot: la carpeta de ese tipo tiene otra ruta real (es un enlace o
// está detrás de uno).
func linkedRoot(roots []ExtRoot, x domain.Extension) bool {
	n := 0
	for _, r := range roots {
		if r.Kind == x.Kind && r.Scope == x.Scope {
			n++
		}
	}
	return n > 1
}

// ExtRemovable dice si x es de las que se pueden mover a la papelera.
func ExtRemovable(x domain.Extension) bool { return mayRemove(x) == nil }

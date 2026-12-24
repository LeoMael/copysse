package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtRemoteRemoveRequest es `ext remote rm`: borra extensiones del servidor.
// Cada referencia puede llevar la versión que se vio («@N», HubExtLine.Ref).
type ExtRemoteRemoveRequest struct {
	Hub    HubTarget
	Refs   []string
	DryRun bool
}

// ExtRemoteRemovePreview es lo que se va a borrar del servidor. Lo de este
// equipo no se toca.
type ExtRemoteRemovePreview struct {
	Server   domain.Server
	Space    string       // el workspace
	Items    []HubExtLine // su Ref ata el borrado a lo que se enseña
	Freed    int64
	Warnings []domain.Warning
	DryRun   bool
}

func (*ExtRemoteRemovePreview) isPreview() {}

// Refs son las referencias exactas de lo que se va a borrar.
func (pv *ExtRemoteRemovePreview) Refs() []string {
	out := make([]string, 0, len(pv.Items))
	for _, l := range pv.Items {
		out = append(out, l.Ref())
	}
	return out
}

// ExtRemoteRemoveResult es el resultado de RemoteRemove.
type ExtRemoteRemoveResult struct {
	Server string
	Space  string // el workspace
	Rev    int
	// Removed son las borradas, con su estado de ahora: SyncLocalOnly si
	// sigue en este equipo, SyncNone si no y SyncUnknown si no se sabe.
	Removed  []HubExtLine
	Freed    int64
	Warnings []domain.Warning // se borró, pero algo de después falló
	DryRun   bool
	Preview  *ExtRemoteRemovePreview
}

// RemoteRemove borra del servidor extensiones con todas sus versiones; nunca
// las de este equipo. Es irreversible y va como ServerContent.RemoveChats: la
// confirmación de peligro server_ext_rm ata el borrado a las versiones
// enseñadas (aceptada de antemano, cada referencia lleva la suya), el índice
// se confirma antes de borrar ningún objeto y, si otro equipo cambió alguna,
// no se borra nada.
func (s *Skills) RemoteRemove(ctx context.Context, req ExtRemoteRemoveRequest, c Confirmer) (*ExtRemoteRemoveResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if len(req.Refs) == 0 {
		return nil, usageError("elige al menos una extensión")
	}
	v, err := s.d.Hub.openExts(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	exts, pinned, err := pickExts(v.view, req.Refs)
	if err != nil {
		return nil, err
	}
	pv, err := s.remoteRemovePreview(ctx, v, exts)
	if err != nil {
		return nil, err
	}
	pv.DryRun = req.DryRun
	res := &ExtRemoteRemoveResult{Server: v.srv.Name, Space: v.workspace, Rev: v.head.Rev, Freed: pv.Freed, DryRun: req.DryRun, Preview: pv}
	if req.DryRun {
		return res, review(ctx, c, pv)
	}
	if err := requirePinnedExts(c, pv, pinned); err != nil {
		return nil, err
	}
	if err := gateAsk(ctx, c, pv, remoteRemoveAsk(v.view, pv)); err != nil {
		return nil, err
	}
	if err := s.remoteRemoveLoop(ctx, v, exts, res); err != nil {
		return nil, err
	}
	for _, l := range pv.Items {
		l.Status = removedStatus(l)
		res.Removed = append(res.Removed, l)
	}
	if err := s.d.Hub.saveState(ctx, v.view); err != nil {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnStateNotSaved, Text: fmt.Sprintf(
			"se borró del servidor, pero no se pudo anotar en este equipo: %v", err)})
	}
	return res, nil
}

func removedStatus(l HubExtLine) SyncStatus {
	switch l.Status {
	case SyncUnknown:
		return SyncUnknown
	case SyncServerOnly:
		return SyncNone
	}
	return SyncLocalOnly
}

// pickExts son las de refs, sin repetir, y si todas llevan su versión.
func pickExts(v *view, refs []string) (exts []*domain.HubExt, pinned bool, err error) {
	pinned = true
	seen := map[string]bool{}
	for _, ref := range refs {
		x, rev, err := pickExt(v, ref)
		if err == nil {
			err = withRev(x, rev)
		}
		if err != nil {
			return nil, false, err
		}
		pinned = pinned && rev != 0
		if !seen[x.Key()] {
			seen[x.Key()] = true
			exts = append(exts, x)
		}
	}
	return exts, pinned, nil
}

func (s *Skills) remoteRemovePreview(ctx context.Context, v *extView, exts []*domain.HubExt) (*ExtRemoteRemovePreview, error) {
	_, drop, err := withoutExts(v.index, exts)
	if err != nil {
		return nil, err
	}
	pv := &ExtRemoteRemovePreview{Server: v.srv, Space: v.workspace}
	sizes := v.index.ObjectSizes()
	for _, o := range drop {
		pv.Freed += sizes[objectOf(o)]
	}
	loc := s.locals()
	for _, x := range exts {
		pv.Items = append(pv.Items, loc.line(ctx, v.view, x))
	}
	pv.Warnings = remoteRemoveWarnings(pv.Items)
	return pv, ctx.Err()
}

// remoteRemoveWarnings dicen qué se puede perder.
func remoteRemoveWarnings(items []HubExtLine) []domain.Warning {
	var out []domain.Warning
	for _, l := range items {
		switch l.Status {
		case SyncServerOnly:
			out = append(out, domain.Warning{Code: domain.WarnOnlyCopy, Text: l.Key() +
				" no está en este equipo: si ningún otro la bajó, se pierde para siempre"})
		case SyncServerNewer, SyncDiverged:
			out = append(out, domain.Warning{Code: domain.WarnServerNewer, Text: l.Key() +
				" es distinta en este equipo: tráela antes si quieres la del servidor"})
		case SyncUnknown:
			out = append(out, domain.Warning{Code: domain.WarnNotCompared, Text: l.Key() +
				" no se pudo comparar con este equipo: no se sabe si lo del servidor está aquí"})
		}
	}
	return out
}

func requirePinnedExts(c Confirmer, pv *ExtRemoteRemovePreview, pinned bool) error {
	g, ok := c.(*ConfirmGate)
	if pinned || !ok || !g.accept[domain.ConfirmServerExtRm] {
		return nil
	}
	return usageHint("falta decir qué versión de cada extensión se borra", fmt.Sprintf(
		": con --accept %s se nombra cada una con la versión que se vio (ext remote rm --dry-run). Ahora mismo son: %s",
		domain.ConfirmServerExtRm, strings.Join(pv.Refs(), " ")))
}

func remoteRemoveAsk(v *view, pv *ExtRemoteRemovePreview) domain.Confirmation {
	n := len(pv.Items)
	return domain.Confirmation{ID: domain.ConfirmServerExtRm, Danger: true, Text: fmt.Sprintf(
		"Se %s de %s %s, con todas sus versiones. No se puede deshacer. Lo de este equipo no se toca. ¿Borrar?",
		text.Plural(n, "borra", "borran"), storedPlace(v), text.Pluralf(n, "%d extensión", "%d extensiones"))}
}

// remoteRemoveLoop confirma el índice sin ellas y reintenta si otro equipo
// escribió a la vez, siempre que ninguna haya cambiado.
func (s *Skills) remoteRemoveLoop(ctx context.Context, v *extView, exts []*domain.HubExt, res *ExtRemoteRemoveResult) error {
	for try := 1; ; try++ {
		next, drop, err := withoutExts(v.index, exts)
		if err != nil {
			return err
		}
		rev, err := s.d.Hub.commit(ctx, v.view, next, HubCommit{Drop: drop})
		if err != nil && !errors.Is(err, ErrHubStale) {
			rev, err = s.d.Hub.lostExtRemoval(ctx, v, exts, err)
		}
		switch {
		case err == nil:
			res.Rev = rev
			dropStaleExts(v.view)
			return nil
		case !errors.Is(err, ErrHubStale):
			return err
		case try == maxCommitTries:
			return fmt.Errorf("%w: el servidor cambió %d veces mientras se borraba", ErrHubLocked, try)
		}
		if err := s.d.Hub.reloadExts(ctx, v); err != nil {
			return err
		}
	}
}

// lostExtRemoval dice si se borró cuando se perdió la respuesta (lostCommit).
func (h *Hub) lostExtRemoval(ctx context.Context, v *extView, exts []*domain.HubExt, err error) (int, error) {
	for _, e := range notCommitted {
		if errors.Is(err, e) {
			return 0, err
		}
	}
	const look = "se perdió la respuesta del servidor"
	if ctx.Err() != nil || h.reloadExts(ctx, v) != nil {
		return 0, removalUnknown(look+" (míralo con «copysse ext pull --list»)", look+": vuelve a mirar lo que hay en el servidor", err)
	}
	for _, x := range exts {
		if v.index.Exts[x.Key()].Head() != nil {
			const kept = "al volver a mirar seguían en el servidor, pero aún podría borrarse: vuelve a mirar en un momento"
			return 0, removalUnknown(kept, kept, err)
		}
	}
	return v.head.Rev, nil
}

// withoutExts es el índice sin ellas y los objetos que deja de nombrar. Si
// alguna no está como se vio, es ErrExtChanged.
func withoutExts(idx *domain.HubIndex, exts []*domain.HubExt) (*domain.HubIndex, []string, error) {
	next, err := cloneIndex(idx)
	if err != nil {
		return nil, nil, err
	}
	for _, x := range exts {
		now := next.Exts[x.Key()].Head()
		if now == nil || now.Object != x.Head().Object || now.N != x.Head().N {
			return nil, nil, extChanged(x)
		}
		delete(next.Exts, x.Key())
	}
	return next, unreferenced(idx, next), nil
}

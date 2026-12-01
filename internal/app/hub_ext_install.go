package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extkit"
)

// fetchExts baja y abre las extensiones en una carpeta temporal, que se borra
// al volver: sus archivos quedan en memoria. Una que no se puede abrir con
// este copysse se aparta; una que no es lo que dice el índice es un fallo de
// integridad.
func (s *Skills) fetchExts(ctx context.Context, v *extView, items []extPullItem, pv *ExtPullPreview) (_ []extPullItem, err error) {
	if len(items) == 0 {
		return nil, nil
	}
	dir, done, err := s.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	var objs []HubObject
	for _, it := range items {
		o := HubObject{Name: it.x.Head().Object, Size: it.x.Head().Size}
		if !slices.Contains(objs, o) {
			objs = append(objs, o)
		}
	}
	err = s.d.Hub.d.Reader.FetchObjects(ctx, v.srv, v.space, objs, dir)
	if errors.Is(err, ErrObjectGone) {
		err = s.goneExts(ctx, v, items, err)
	}
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].payload, err = s.openExt(ctx, v.view, items[i].x, items[i].x.Head(), dir); err != nil {
			return nil, err
		}
		items[i].line.Code = s.codeHints(items[i].payload.Files)
		items[i].line.RunsCode = items[i].payload.Ext.RunsCode || len(items[i].line.Code) > 0
		items[i].line.Plugin = extkit.IsPlugin(items[i].payload.Files)
	}
	return items, nil
}

// goneExts explica un objeto que falta (como goneObjects).
func (s *Skills) goneExts(ctx context.Context, v *extView, items []extPullItem, err error) error {
	if rerr := s.d.Hub.reloadExts(ctx, v); rerr != nil {
		return rerr
	}
	for _, it := range items {
		if now := v.index.Exts[it.x.Key()].Head(); now == nil || now.Object != it.x.Head().Object {
			return extChanged(it.x)
		}
	}
	return err
}

// openExt descifra y lee el paquete de la versión rev de x (ya bajado en
// dir): tiene que traer justo esa extensión, con el contenido que dice el
// índice. Lo descifrado vive en una carpeta temporal 0700 que se borra.
func (s *Skills) openExt(ctx context.Context, v *view, x *domain.HubExt, rev *domain.HubExtRev, dir string) (_ domain.ExtPayload, err error) {
	h := s.d.Hub
	plainDir, done, err := h.scratch()
	if err != nil {
		return domain.ExtPayload{}, err
	}
	defer done(&err)
	plain := filepath.Join(plainDir, "ext"+BundleExt)
	if err := h.d.Objects.OpenFile(v.identity, filepath.Join(dir, rev.Object+".age"), plain); err != nil {
		return domain.ExtPayload{}, err
	}
	b, err := s.bundles(plainDir).Extract(ctx, plain)
	if err != nil {
		return domain.ExtPayload{}, fmt.Errorf("abrir %s: %w", x.Key(), err)
	}
	defer func() {
		if cerr := b.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	if !b.Manifest().IsExtensions() {
		return domain.ExtPayload{}, integrityError("el objeto de %s no es un paquete de extensiones", x.Key())
	}
	dec, err := decodeExtensions(b)
	if err != nil {
		return domain.ExtPayload{}, integrityError("leer %s: %v", x.Key(), err)
	}
	if len(dec.Payloads) != 1 {
		return domain.ExtPayload{}, integrityError("el objeto de %s no trae una sola extensión", x.Key())
	}
	p := dec.Payloads[0]
	if domain.HubExtKey(p.Ext.Tool, p.Ext.Kind, p.Ext.Name) != x.Key() || len(p.Files) == 0 || p.Ext.Hash != rev.Hash {
		return domain.ExtPayload{}, integrityError("el objeto de %s trae otra cosa", x.Key())
	}
	// De dónde salió no importa aquí: lo que se instala es del usuario.
	p.Ext.Origin, p.Ext.Scope, p.Ext.Project, p.Ext.Path = domain.OriginUser, domain.ScopeAccount, "", ""
	p.Ext.Transfer, p.Ext.Warnings = domain.TransferFiles, nil
	return p, nil
}

// extPullPlan es lo que se va a escribir, junto de todos los destinos.
type extPullPlan struct {
	install fsplan.Plan
	items   []extPullItem // los que se escriben
	asks    []domain.Confirmation
}

// planPull pide el plan a cada destino (las rutas las valida su adaptador) y
// reparte lo elegido: lo que se instala, lo que se conserva y lo que no se
// admite.
func (s *Skills) planPull(ctx context.Context, items []extPullItem, req ExtPullRequest, pv *ExtPullPreview) (*extPullPlan, error) {
	out := &extPullPlan{}
	for _, tg := range pullTargets(items) {
		var group []extPullItem
		var ps []domain.ExtPayload
		for _, it := range items {
			if it.to == tg {
				group, ps = append(group, it), append(ps, it.payload)
			}
		}
		w, dst, err := s.d.Ext.writerFor(ctx, tg)
		if err != nil {
			return nil, err
		}
		plan, err := planInstall(ctx, w, dst, ps, ExtInstallRequest{Replace: req.Replace, AllowPlugin: req.AllowPlugin})
		if err != nil {
			return nil, err
		}
		if len(plan.Summary.Items) != len(group) {
			return nil, fmt.Errorf("el adaptador de %s no dijo qué hace con cada extensión", tg.Tool)
		}
		out.addGroup(group, plan, pv)
		pv.Warnings = append(pv.Warnings, plan.Warnings...)
		pv.Warnings = append(pv.Warnings, machineWarning(plan, tg.Tool)...)
	}
	pv.Warnings = append(pullExtWarnings(pv), dropCode(pv.Warnings)...)
	return out, nil
}

// addGroup reparte los de un destino según lo que hará con ellos.
func (p *extPullPlan) addGroup(group []extPullItem, plan *ExtInstallPlan, pv *ExtPullPreview) {
	for i, it := range group {
		sum := plan.Summary.Items[i]
		it.line.Action, it.line.Dest, it.line.Note = sum.Action, sum.Dest, sum.Reason
		if sum.Scope != "" {
			it.line.Scope = sum.Scope
		}
		switch {
		case sum.Action.installs():
			it.line.Note = ""
			pv.Items = append(pv.Items, it.line)
			p.items = append(p.items, it)
		case sum.Action == ExtSame:
			pv.UpToDate++
		case sum.Action == ExtKeep:
			pv.Kept = append(pv.Kept, it.line)
		default:
			pv.Skipped = append(pv.Skipped, it.line)
		}
	}
	p.install.Ops = append(p.install.Ops, plan.Install.Ops...)
	for _, q := range plan.Confirmations {
		if q.ID != domain.ConfirmRunsCode && !hasAsk(p.asks, q.ID) {
			p.asks = append(p.asks, q)
		}
	}
}

// pluginLines es lo que ejecutarían solas las que se instalan.
func (s *Skills) pluginLines(items []extPullItem) []ExtCodeLine {
	ps := make([]domain.ExtPayload, 0, len(items))
	for _, it := range items {
		ps = append(ps, it.payload)
	}
	return s.d.Ext.pluginLines(ps)
}

// pullTargets son los destinos, en orden y sin repetir.
func pullTargets(items []extPullItem) []Target {
	var out []Target
	for _, it := range items {
		if !slices.Contains(out, it.to) {
			out = append(out, it.to)
		}
	}
	return out
}

func pullExtWarnings(pv *ExtPullPreview) []domain.Warning {
	out := keptWarnings(pv.Kept)
	for _, l := range pv.Skipped {
		out = append(out, domain.Warning{Code: domain.WarnExtSkipped, Text: fmt.Sprintf("%s no se instala: %s", l.Key(), l.Note)})
	}
	return out
}

// dropCode quita los avisos de que algo ejecuta código: ya se dice qué.
func dropCode(ws []domain.Warning) []domain.Warning {
	return slices.DeleteFunc(slices.Clone(ws), func(w domain.Warning) bool { return w.Code == domain.WarnRunsCode })
}

// applyPull instala todo como una unidad (con rollback) y anota lo que quedó.
func (s *Skills) applyPull(ctx context.Context, v *view, plan *extPullPlan, res *ExtPullResult) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("instalación de extensiones: %w", err)
	}
	r, err := s.d.Ext.d.FS.Apply(context.WithoutCancel(ctx), plan.install, fsplan.ApplyOptions{Now: s.now()})
	res.Install = r
	if err != nil {
		return fmt.Errorf("instalar las extensiones: %w", err)
	}
	ctx = context.WithoutCancel(ctx)
	loc := s.locals()
	for _, it := range plan.items {
		key, l := it.x.Key(), it.line
		if conflicted(r, l.Dest) { // apareció otra en su sitio mientras tanto
			l.Action, l.Note = ExtKeep, "apareció otra en el destino y no se tocó"
			res.Kept = append(res.Kept, l)
			continue
		}
		if row, err := loc.find(ctx, it.to, domain.ExtKey(it.x.Kind, it.x.Name)); err == nil && row != nil {
			setExtBase(v, extPlace(it.to.Tool, row.Account, row.Scope), key, it.x.Head(), row.Hash)
		}
		l.Status = SyncUpToDate
		res.Installed = append(res.Installed, l)
	}
	if err := s.d.Hub.saveState(ctx, v); err != nil {
		res.Warnings = append(res.Warnings, domain.Warning{Code: domain.WarnStateNotSaved, Text: fmt.Sprintf(
			"se instaló, pero no se pudo anotar en este equipo: %v", err)})
	}
	return nil
}

// conflicted: algo del destino se conservó al escribir.
func conflicted(r *fsplan.Result, dest string) bool {
	return r != nil && slices.ContainsFunc(r.Conflicts, func(p string) bool {
		return p == dest || len(pathSegments(dest, p)) > 0
	})
}

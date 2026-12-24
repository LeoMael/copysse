package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// ExtPullRequest es `ext pull`: instala aquí extensiones del espacio
// personal. Refs las elige («tipo:nombre» o «herramienta:tipo:nombre», con
// «@versión» para exigir esa última); Fav, las favoritas; All, todas.
type ExtPullRequest struct {
	Hub HubTarget
	// To es dónde: herramienta ("" = la de cada una) y cuenta ("" = la principal).
	To   Target
	Refs []string
	Fav  bool
	All  bool
	// Replace reemplaza, con respaldo, lo que aquí es distinto.
	Replace bool
	// AllowPlugin instala también las que son plugins (ext_plugin, de peligro).
	AllowPlugin bool
	DryRun      bool
}

// ExtPullPreview es lo que va a instalar Pull.
type ExtPullPreview struct {
	Server   domain.Server
	Space    string       // el workspace
	Plain    bool         // va sin cifrar
	Items    []HubExtLine // se instalan (Action y Dest dicen cómo y dónde)
	Kept     []HubExtLine // aquí son distintas y no se pidió reemplazar: no se tocan
	Skipped  []HubExtLine // no se pueden instalar (Note dice por qué)
	UpToDate int
	// Plugins es lo que las que son plugins ejecutarán solas.
	Plugins  []ExtCodeLine
	Replace  bool
	DryRun   bool
	Warnings []domain.Warning
}

func (*ExtPullPreview) isPreview() {}

// ExtPullResult es el resultado de Pull.
type ExtPullResult struct {
	Server    string
	Space     string // el workspace
	Plain     bool   // va sin cifrar
	Rev       int
	Installed []HubExtLine
	Kept      []HubExtLine
	Skipped   []HubExtLine
	UpToDate  int
	// Install es lo que se escribió, con dónde está el respaldo.
	Install  *fsplan.Result
	Warnings []domain.Warning // se instaló, pero algo de después falló
	DryRun   bool
	Preview  *ExtPullPreview
}

// extPullItem es una extensión del servidor frente a un destino de aquí.
type extPullItem struct {
	x       *domain.HubExt
	to      Target
	line    HubExtLine
	payload domain.ExtPayload
}

// Pull instala las extensiones elegidas que no están aquí; las que están con
// otro contenido se conservan, salvo con Replace, que las reemplaza con
// respaldo. Antes de preguntar las baja y las descifra en una carpeta
// temporal, para enseñar qué ejecutan. Se instalan todas o ninguna.
func (s *Skills) Pull(ctx context.Context, req ExtPullRequest, c Confirmer) (res *ExtPullResult, err error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if len(req.Refs) == 0 && !req.Fav && !req.All {
		return nil, usageError("elige qué extensiones traer")
	}
	v, err := s.d.Hub.useExts(ctx, req.Hub)
	if err != nil {
		return nil, err
	}
	exts, missing, err := s.pickPull(ctx, v.view, req)
	if err != nil {
		return nil, err
	}
	pv := &ExtPullPreview{Server: v.srv, Space: v.workspace, Plain: v.plain, Skipped: missing, Replace: req.Replace, DryRun: req.DryRun}
	items := s.pullExtItems(ctx, v.view, exts, req, pv)
	if items, err = s.fetchExts(ctx, v, items, pv); err != nil {
		return nil, err
	}
	plan, err := s.planPull(ctx, items, req, pv)
	if err != nil {
		return nil, err
	}
	pv.Plugins = s.pluginLines(plan.items)
	pv.Warnings = append(pv.Warnings, plainWarnings(v.view, len(pv.Items))...)
	res = &ExtPullResult{Server: v.srv.Name, Space: v.workspace, Plain: v.plain, Rev: v.head.Rev, Kept: pv.Kept, Skipped: pv.Skipped, UpToDate: pv.UpToDate,
		DryRun: req.DryRun, Preview: pv}
	if req.DryRun || len(pv.Items) == 0 {
		return res, review(ctx, c, pv)
	}
	if err := gateAsk(ctx, c, pv, pullExtAsks(pv, plan.asks)...); err != nil {
		return nil, err
	}
	return res, s.applyPull(ctx, v.view, plan, res)
}

// pickPull son las extensiones pedidas del índice; las favoritas que no
// están en el servidor se devuelven aparte.
func (s *Skills) pickPull(ctx context.Context, v *view, req ExtPullRequest) ([]*domain.HubExt, []HubExtLine, error) {
	var out []*domain.HubExt
	var missing []HubExtLine
	seen := map[string]bool{}
	add := func(x *domain.HubExt) {
		if !seen[x.Key()] {
			seen[x.Key()] = true
			out = append(out, x)
		}
	}
	for _, ref := range req.Refs {
		x, rev, err := pickExt(v, ref)
		if err == nil {
			err = withRev(x, rev)
		}
		if err != nil {
			return nil, nil, err
		}
		add(x)
	}
	if req.All {
		for _, x := range v.index.SortedExts() {
			add(x)
		}
	}
	if !req.Fav {
		return out, nil, nil
	}
	favs, err := s.FavoriteList(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range favs {
		found := extRefs(v.index, r.Key())
		for _, x := range found {
			add(x)
		}
		if len(found) == 0 {
			missing = append(missing, HubExtLine{Tool: req.To.Tool, Kind: r.Kind, Name: r.Name, Status: SyncNone,
				Note: "es favorita, pero no está en el servidor"})
		}
	}
	return out, missing, nil
}

// pullExtItems compara cada una con su destino y aparta lo que no se
// instala. Que una no se pueda comparar no impide las demás.
func (s *Skills) pullExtItems(ctx context.Context, v *view, exts []*domain.HubExt, req ExtPullRequest, pv *ExtPullPreview) []extPullItem {
	loc := s.locals()
	var out []extPullItem
	for _, x := range exts {
		it := extPullItem{x: x, to: Target{Tool: x.Tool, Account: req.To.Account}, line: extLine(x)}
		if req.To.Tool != "" {
			it.to.Tool = req.To.Tool
		}
		row, err := s.pullDest(ctx, loc, &it)
		if err != nil {
			it.line.Note = err.Error()
			pv.Skipped = append(pv.Skipped, it.line)
			continue
		}
		it.line.Status = SyncServerOnly
		if row != nil {
			it.line.Account, it.line.Scope = row.Account, row.Scope
			it.line.Status = classifyExt(row.Hash, extBase(v, extPlace(it.to.Tool, row.Account, row.Scope), x.Key()), x.Head())
		}
		switch {
		case it.line.Status == SyncUpToDate:
			pv.UpToDate++
		case it.line.Status != SyncServerOnly && !req.Replace, it.line.Status == SyncLocalNewer && len(req.Refs) == 0:
			pv.Kept = append(pv.Kept, it.line)
		default:
			out = append(out, it)
		}
	}
	return out
}

// pullDest comprueba que el destino existe y admite extensiones, y busca lo
// que ya hay allí.
func (s *Skills) pullDest(ctx context.Context, loc *extLocals, it *extPullItem) (*domain.Extension, error) {
	if _, _, err := port[ExtensionWriter](s.d.Ext.d.Tools, it.to.Tool, "instalar extensiones"); err != nil {
		return nil, err
	}
	acc, err := s.d.Ext.resolve(ctx, it.to)
	if err != nil {
		return nil, err
	}
	it.to.Account, it.line.Account = acc.Name, acc.Name
	return loc.find(ctx, it.to, domain.ExtKey(it.x.Kind, it.x.Name))
}

// pullExtAsks: lo de un plugin y lo que ejecuta código son de peligro, también
// en el espacio personal (como al copiar e importar), las demás del destino
// tal cual y la de instalar.
func pullExtAsks(pv *ExtPullPreview, asks []domain.Confirmation) []domain.Confirmation {
	runs := 0
	for _, l := range pv.Items {
		if l.RunsCode {
			runs++
		}
	}
	out := asks
	if len(pv.Plugins) > 0 {
		out = append(out, pluginAsk(pv.Plugins))
	}
	if runs > 0 {
		out = append(out, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true, Text: text.Pluralf(runs,
			"%d extensión ejecuta código cuando se usa", "%d extensiones ejecutan código cuando se usan") +
			" (arriba se ve qué). ¿Instalarlas?"})
	}
	return append(out, domain.Confirmation{ID: domain.ConfirmExtPull, Text: fmt.Sprintf("¿Instalar %s de %s de %s?",
		text.Pluralf(len(pv.Items), "%d extensión", "%d extensiones"), workspaceLabel(pv.Space), pv.Server.Name)})
}

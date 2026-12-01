package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// ErrNoExtensions: la selección no encontró ninguna extensión que copiar.
var ErrNoExtensions = errors.New("no hay extensiones que copiar")

// validate comprueba la forma de la selección: o referencias o tipos.
func (s ExtSelection) validate() error {
	switch {
	case len(s.Refs) == 0 && len(s.Kinds) == 0:
		return errors.New("indica qué extensiones (por nombre o todas las de un tipo)")
	case len(s.Refs) > 0 && len(s.Kinds) > 0:
		return errors.New("elige extensiones por nombre o por tipo, no las dos cosas")
	}
	for _, k := range s.Kinds {
		if !k.Valid() {
			return fmt.Errorf("tipo de extensión desconocido: %q", k)
		}
	}
	for _, r := range s.Refs {
		if !r.Kind.Valid() || r.Name == "" {
			return fmt.Errorf("extensión no válida: tipo %q, nombre %q", r.Kind, r.Name)
		}
	}
	return nil
}

// query es la consulta al catálogo que cubre la selección: con
// referencias, el proyecto de ellas y las informativas (para explicar por
// qué una no se copia).
func (s ExtSelection) query() (ExtQuery, error) {
	q := ExtQuery{Project: s.Project, Kinds: s.Kinds}
	for _, r := range s.Refs {
		q.IncludeInfoOnly = true
		if r.Project == "" {
			continue
		}
		if q.Project != "" && q.Project != r.Project {
			return q, errors.New("las extensiones de proyecto deben ser de una sola carpeta por operación")
		}
		q.Project = r.Project
	}
	return q, nil
}

// readSource elige y lee las extensiones del origen. Con forExport también
// se admiten las de proyecto; para pasarlas entre cuentas no.
func (e *Extensions) readSource(ctx context.Context, tg Target, sel ExtSelection, forExport bool) (*extSource, error) {
	if err := sel.validate(); err != nil {
		return nil, err
	}
	t, cat, err := port[ExtensionCatalog](e.d.Tools, tg.Tool, "listar extensiones")
	if err != nil {
		return nil, err
	}
	rd, ok := As[ExtensionReader](t)
	if !ok {
		return nil, fmt.Errorf("leer extensiones con %s: %w", tg.Tool, ErrUnsupported)
	}
	acc, err := e.resolve(ctx, tg)
	if err != nil {
		return nil, err
	}
	acc.Tool = tg.Tool
	q, err := sel.query()
	if err != nil {
		return nil, err
	}
	list, err := e.listWith(ctx, t, cat, acc, q)
	if err != nil {
		return nil, err
	}
	items, both, err := pickRows(list.Items, sel, forExport)
	if err != nil {
		return nil, fmt.Errorf("elegir extensiones de %s: %w", tg.Tool, err)
	}
	ps, ws, err := readPayloads(ctx, rd, acc, items)
	if err != nil {
		return nil, err
	}
	markCode(ps, items)
	return &extSource{tool: t, acc: acc, items: items, payloads: ps, warnings: append(append(list.Warnings, both...), ws...)}, nil
}

// pickRows elige de rows lo que pide sel. Por referencia, lo que no se
// puede copiar es un error que dice por qué; por tipo, se omite. Una que está
// en la cuenta y en el equipo va una sola vez por tipo (la de la cuenta) y se
// avisa de la otra; por referencia hay que decir cuál.
func pickRows(rows []domain.Extension, sel ExtSelection, forExport bool) ([]domain.Extension, []domain.Warning, error) {
	if sel.Scope != "" {
		rows = slices.DeleteFunc(slices.Clone(rows), func(x domain.Extension) bool { return x.Scope != sel.Scope })
	}
	if len(sel.Refs) > 0 {
		picked, err := pickRefs(rows, sel.Refs, forExport)
		return picked, nil, err
	}
	var picked []domain.Extension
	var both []string
	for _, x := range rows {
		switch {
		case !extkit.Wanted(sel.Kinds, x.Kind) || copiable(x, forExport) != nil:
		case x.Scope == domain.ScopeMachine && inAccount(rows, x):
			both = append(both, x.Key)
		default:
			picked = append(picked, x)
		}
	}
	if len(picked) == 0 {
		return nil, nil, ErrNoExtensions
	}
	return picked, bothWarning(both), nil
}

// pickRefs son las filas de refs, sin repetir.
func pickRefs(rows []domain.Extension, refs []domain.ExtRef, forExport bool) ([]domain.Extension, error) {
	var picked []domain.Extension
	seen := map[domain.ExtRef]bool{}
	for _, r := range refs {
		x, err := matchRef(rows, r)
		if err == nil {
			err = copiable(x, forExport)
		}
		if err != nil {
			return nil, err
		}
		if !seen[x.Place()] {
			seen[x.Place()] = true
			picked = append(picked, x)
		}
	}
	return picked, nil
}

// inAccount: la misma, del usuario, está también en la cuenta.
func inAccount(rows []domain.Extension, x domain.Extension) bool {
	return slices.ContainsFunc(rows, func(o domain.Extension) bool {
		return o.Key == x.Key && o.Origin == x.Origin && o.Scope == domain.ScopeAccount
	})
}

// bothWarning avisa de las del equipo que no van porque va la de la cuenta.
func bothWarning(keys []string) []domain.Warning {
	if len(keys) == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnExtOtherScope, Text: fmt.Sprintf(
		"%s: está en la cuenta y también en el equipo; va la de la cuenta y la del equipo no (elígela con --scope machine)",
		strings.Join(keys, ", "))}}
}

// bothWarnings son los de bothWarning entre ws.
func bothWarnings(ws []domain.Warning) []domain.Warning {
	return slices.DeleteFunc(slices.Clone(ws), func(w domain.Warning) bool { return w.Code != domain.WarnExtOtherScope })
}

// matchRef busca la extensión que nombra r. Si hay varias con la misma
// clave (p. ej. de usuario y de proyecto) elige la del usuario si es única.
func matchRef(rows []domain.Extension, r domain.ExtRef) (domain.Extension, error) {
	var cands, users []domain.Extension
	for _, x := range rows {
		if !refMatches(r, x) {
			continue
		}
		cands = append(cands, x)
		if x.Origin == domain.OriginUser {
			users = append(users, x)
		}
	}
	switch {
	case len(cands) == 1:
		return cands[0], nil
	case len(cands) == 0:
		return domain.Extension{}, extNotFound("no encuentro %s", r.Key())
	case len(users) == 1:
		return users[0], nil
	case len(users) > 1:
		return domain.Extension{}, usageHint(r.Key()+" está en la cuenta y también en el equipo: elige cuál",
			" (--scope account o --scope machine)")
	}
	origins := make([]string, len(cands))
	for i, x := range cands {
		origins[i] = string(x.Origin)
	}
	return domain.Extension{}, usageError("hay varias %s y ninguna es tuya (origen %s)", r.Key(), strings.Join(origins, ", "))
}

// copiable dice si x se puede leer para copiarla, y si no, por qué.
func copiable(x domain.Extension, forExport bool) error {
	switch {
	case x.Transfer == domain.TransferInfo:
		return fmt.Errorf("%s solo se muestra: no se puede copiar", x.Key)
	case x.Origin != domain.OriginUser && x.Origin != domain.OriginProject:
		return fmt.Errorf("%s es de origen %s (no es tuya): no se copia", x.Key, x.Origin)
	case x.Scope == domain.ScopeProject && !forExport:
		return fmt.Errorf("%s es de un proyecto: ya vale para cualquier cuenta que lo abra; "+
			"para llevarla a otro equipo expórtala", x.Key)
	}
	return nil
}

// readPayloads lee las extensiones de rows y comprueba que llega una carga
// por cada una; devuelve una copia que app puede modificar.
func readPayloads(ctx context.Context, rd ExtensionReader, acc domain.Account, rows []domain.Extension) ([]domain.ExtPayload, []domain.Warning, error) {
	refs := make([]domain.ExtRef, len(rows))
	asked := make(map[domain.ExtRef]domain.Extension, len(rows))
	for i, x := range rows {
		refs[i] = x.Ref()
		asked[x.Place()] = x
	}
	ps, ws, err := rd.ReadExtensions(ctx, acc, refs)
	if err != nil {
		return nil, nil, fmt.Errorf("leer las extensiones de %s: %w", acc.Tool, err)
	}
	if len(ps) != len(refs) {
		return nil, nil, fmt.Errorf("leer las extensiones de %s: pedí %d y el adaptador devolvió %d", acc.Tool, len(refs), len(ps))
	}
	out := append([]domain.ExtPayload(nil), ps...)
	for i := range out {
		row, ok := asked[out[i].Ext.Place()]
		if !ok {
			return nil, nil, fmt.Errorf("leer las extensiones de %s: el adaptador devolvió %q (%s), que no pedí", acc.Tool,
				out[i].Ext.Key, out[i].Ext.Scope)
		}
		delete(asked, row.Place())
		out[i].Ext.RunsCode = out[i].Ext.RunsCode || row.RunsCode
		out[i].Ext.HasSecrets = out[i].Ext.HasSecrets || row.HasSecrets
	}
	return out, ws, nil
}

// prepareSecrets devuelve los nombres de las variables con secreto de las
// cargas y, si no se piden los valores (with), los quita de ellas. values
// dice si queda algún valor secreto en las cargas.
func prepareSecrets(ps []domain.ExtPayload, with bool) (names []string, values bool) {
	seen := map[string]bool{}
	for i := range ps {
		scrubMCP(&ps[i])
		for _, s := range ps[i].Secrets {
			if !seen[s.Name] {
				seen[s.Name] = true
				names = append(names, s.Name)
			}
		}
		if !with {
			ps[i].Secrets = nil
		}
		values = values || len(ps[i].Secrets) > 0
	}
	sort.Strings(names)
	return names, values
}

// ExtCopyable dice si x se puede copiar a otra cuenta y subir al servidor.
func ExtCopyable(x domain.Extension) bool { return copiable(x, false) == nil }

package app

import (
	"context"
	"fmt"
	"sort"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// List devuelve el inventario de extensiones de una cuenta, ordenado por
// tipo, origen y nombre. Si la herramienta no tiene catálogo de extensiones
// devuelve ErrUnsupported.
func (e *Extensions) List(ctx context.Context, tg Target, q ExtQuery) (ExtList, error) {
	t, cat, err := port[ExtensionCatalog](e.d.Tools, tg.Tool, "listar extensiones")
	if err != nil {
		return ExtList{}, err
	}
	acc, err := e.resolve(ctx, tg)
	if err != nil {
		return ExtList{}, err
	}
	acc.Tool = tg.Tool
	return e.listWith(ctx, t, cat, acc, q)
}

// listWith pide el inventario al catálogo, lo filtra, lo completa (la
// herramienta, si se puede borrar) y lo ordena, sin tocar lo que devolvió el
// adaptador. Las descripciones van sin posibles secretos.
func (e *Extensions) listWith(ctx context.Context, t Tool, cat ExtensionCatalog, acc domain.Account, q ExtQuery) (ExtList, error) {
	list, err := cat.ListExtensions(ctx, acc, q)
	if err != nil {
		return ExtList{}, fmt.Errorf("listar las extensiones de %s: %w", acc.Tool, err)
	}
	items := filterExtensions(list.Items, q)
	roots, err := removableRoots(ctx, t, acc)
	if err != nil {
		roots = nil // no borra extensiones
	}
	for i := range items {
		if items[i].Tool == "" {
			items[i].Tool = acc.Tool
		}
		items[i].Description = e.redact(items[i].Description)
		items[i].Removable = mayRemove(items[i]) == nil && removableAt(roots, items[i].Kind, items[i].Scope, items[i].Path)
	}
	sortExtensions(items)
	return ExtList{Tool: acc.Tool, Account: acc.Name, Items: items, Warnings: list.Warnings}, nil
}

// filterExtensions copia items quedándose con lo que pide q: el adaptador
// ya filtra, esto garantiza que nada informativo ni de otro tipo u origen
// llega a quien pidió otra cosa.
func filterExtensions(items []domain.Extension, q ExtQuery) []domain.Extension {
	out := make([]domain.Extension, 0, len(items))
	for _, it := range items {
		switch {
		case it.Transfer == domain.TransferInfo && !q.IncludeInfoOnly:
		case !extkit.Wanted(q.Kinds, it.Kind):
		case !extkit.Wanted(q.Origins, it.Origin):
		default:
			out = append(out, it)
		}
	}
	return out
}

// kindOrder y originOrder fijan el orden de un inventario: lo que más se
// usa primero. Lo desconocido va al final.
var (
	kindOrder = map[domain.ExtKind]int{domain.ExtSkill: 0, domain.ExtCommand: 1, domain.ExtAgent: 2,
		domain.ExtRule: 3, domain.ExtMCP: 4, domain.ExtPlugin: 5, domain.ExtMarketplace: 6, domain.ExtHook: 7}
	originOrder = map[domain.ExtOrigin]int{domain.OriginUser: 0, domain.OriginProject: 1, domain.OriginPlugin: 2,
		domain.OriginSynced: 3, domain.OriginBuiltin: 4, domain.OriginManaged: 5}
)

// rank es la posición de v en order (len(order) si no está).
func rank[K comparable](order map[K]int, v K) int {
	if n, ok := order[v]; ok {
		return n
	}
	return len(order)
}

// sortExtensions ordena por tipo, origen y nombre; la clave, el alcance y
// el proyecto desempatan para que el orden sea estable.
func sortExtensions(items []domain.Extension) {
	sort.SliceStable(items, func(i, j int) bool { return lessExt(items[i], items[j]) })
}

// lessExt es el orden de un inventario (ver sortExtensions).
func lessExt(a, b domain.Extension) bool {
	if ka, kb := rank(kindOrder, a.Kind), rank(kindOrder, b.Kind); ka != kb {
		return ka < kb
	}
	if oa, ob := rank(originOrder, a.Origin), rank(originOrder, b.Origin); oa != ob {
		return oa < ob
	}
	if na, nb := domain.NormalizeExtName(a.Name), domain.NormalizeExtName(b.Name); na != nb {
		return na < nb
	}
	if a.Key != b.Key {
		return a.Key < b.Key
	}
	if a.Scope != b.Scope {
		return a.Scope < b.Scope
	}
	return a.Project < b.Project
}

package claude

import (
	"context"
	"fmt"
	"sort"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// extKinds son los tipos que lista este adaptador, en este orden.
var extKinds = []domain.ExtKind{domain.ExtSkill, domain.ExtCommand, domain.ExtAgent, domain.ExtRule}

// ListExtensions lista las skills, commands, agents y la regla de la cuenta
// (y de q.Project si se pide). No escribe nada. Con q.IncludeInfoOnly añade
// las skills synced de claude.ai (solo informativas). Las skills de plugins
// no se listan: son de la fase 3.
func (t *Tool) ListExtensions(ctx context.Context, acc domain.Account, q app.ExtQuery) (app.ExtList, error) {
	base, err := accountBase(acc)
	if err != nil {
		return app.ExtList{}, err
	}
	var out app.ExtList
	if err := collectExt(ctx, &scanner{base: base}, q, &out); err != nil {
		return app.ExtList{}, err
	}
	if q.Project != "" {
		pb, err := projectBase(q.Project)
		if err != nil {
			return app.ExtList{}, fmt.Errorf("listar extensiones del proyecto: %w", err)
		}
		if err := collectExt(ctx, &scanner{base: pb}, q, &out); err != nil {
			return app.ExtList{}, err
		}
	}
	if q.IncludeInfoOnly && originWanted(q, domain.OriginSynced) && kindWanted(q, domain.ExtSkill) {
		s := &scanner{base: base}
		out.Items = append(out.Items, s.synced()...)
		out.Warnings = append(out.Warnings, s.warns...)
	}
	sortExt(out.Items)
	return out, nil
}

// collectExt añade al inventario las extensiones de una carpeta.
func collectExt(ctx context.Context, s *scanner, q app.ExtQuery, out *app.ExtList) error {
	if !originWanted(q, s.base.origin) {
		return nil
	}
	for _, kind := range extKinds {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !kindWanted(q, kind) {
			continue
		}
		for _, it := range s.scanKind(kind) {
			out.Items = append(out.Items, it.ext)
		}
	}
	out.Warnings = append(out.Warnings, s.warns...)
	return nil
}

func kindWanted(q app.ExtQuery, k domain.ExtKind) bool { return extkit.Wanted(q.Kinds, k) }

func originWanted(q app.ExtQuery, o domain.ExtOrigin) bool { return extkit.Wanted(q.Origins, o) }

// sortExt ordena por tipo, origen y nombre (la app lo vuelve a ordenar para
// mostrarlo; aquí solo se busca un resultado estable).
func sortExt(items []domain.Extension) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.Origin != b.Origin {
			return a.Origin < b.Origin
		}
		return a.Key < b.Key
	})
}

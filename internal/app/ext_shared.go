package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/domain"
)

// sharedAllError es el error de pasar entre cuentas de una misma
// herramienta lo que es del equipo: lo ven todas las cuentas, no hay nada
// que pasar.
func sharedAllError(tool domain.ToolID) error {
	return fmt.Errorf("las extensiones de %s son del equipo, las comparten todas las cuentas: no hay nada que pasar entre cuentas", tool)
}

// dropShared quita de lo leído lo de alcance machine cuando el destino es de la
// misma herramienta y también lo ve: ya está allí. Si no queda nada, es un
// error claro (sharedAllError); si queda algo, avisa de lo omitido.
func (s *extSource) dropShared(ctx context.Context, dst domain.Account) ([]domain.Warning, error) {
	to := dst.Tool
	if s.acc.Tool != to || !seesMachine(ctx, s.tool, dst) {
		return nil, nil
	}
	drop := map[domain.ExtRef]bool{}
	var names []string
	var keep []domain.Extension
	for _, x := range s.items {
		if x.Scope != domain.ScopeMachine {
			keep = append(keep, x)
			continue
		}
		drop[x.Place()] = true
		names = append(names, x.Key)
	}
	switch {
	case len(names) == 0:
		return nil, nil
	case len(keep) == 0:
		return nil, sharedAllError(to)
	}
	s.items = keep
	kept := s.payloads[:0:0]
	for _, p := range s.payloads {
		if !drop[p.Ext.Place()] {
			kept = append(kept, p)
		}
	}
	s.payloads = kept
	return []domain.Warning{{Code: domain.WarnMachineScope, Text: fmt.Sprintf(
		"se omiten %s: son del equipo, las comparten todas las cuentas de %s y no hay nada que pasar", strings.Join(names, ", "), to)}}, nil
}

// seesMachine: la cuenta ve lo del equipo de su herramienta (en Antigravity,
// solo la principal: las añadidas están aisladas). Sin saberlo, sí.
func seesMachine(ctx context.Context, t Tool, acc domain.Account) bool {
	roots, err := removableRoots(ctx, t, acc)
	return err != nil || slices.ContainsFunc(roots, func(r ExtRoot) bool { return r.Scope == domain.ScopeMachine })
}

// sharedOnlyMatrix da el error de comparar varias cuentas de una misma
// herramienta cuando todo lo que tienen es del equipo: saldría una sola
// columna, porque todas ven lo mismo.
func sharedOnlyMatrix(lists []matrixList) error {
	if len(lists) < 2 {
		return nil
	}
	var some bool
	for _, l := range lists {
		if l.tool != lists[0].tool {
			return nil
		}
		for _, x := range l.items {
			if x.Scope != domain.ScopeMachine {
				return nil
			}
			some = true
		}
	}
	if !some {
		return nil
	}
	return fmt.Errorf("comparar cuentas de %s: %w", lists[0].tool, sharedAllError(lists[0].tool))
}

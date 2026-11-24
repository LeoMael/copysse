package app

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// sharedAllError es el error de pasar entre cuentas de una misma
// herramienta lo que es del equipo: lo ven todas las cuentas, no hay nada
// que pasar.
func sharedAllError(tool domain.ToolID) error {
	return fmt.Errorf("las extensiones de %s son del equipo, las comparten todas las cuentas: no hay nada que pasar entre cuentas", tool)
}

// dropShared quita de lo leído lo de alcance machine cuando el destino es la
// misma herramienta: lo comparten todas sus cuentas y ya está en el destino.
// Si no queda nada, es un error claro (sharedAllError); si queda algo, avisa
// de lo omitido.
func (s *extSource) dropShared(to domain.ToolID) ([]domain.Warning, error) {
	if s.acc.Tool != to {
		return nil, nil
	}
	drop := map[string]bool{}
	var names []string
	var keep []domain.Extension
	for _, x := range s.items {
		if x.Scope != domain.ScopeMachine {
			keep = append(keep, x)
			continue
		}
		drop[x.Key] = true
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
		if !drop[p.Ext.Key] {
			kept = append(kept, p)
		}
	}
	s.payloads = kept
	return []domain.Warning{{Code: domain.WarnMachineScope, Text: fmt.Sprintf(
		"se omiten %s: son del equipo, las comparten todas las cuentas de %s y no hay nada que pasar", strings.Join(names, ", "), to)}}, nil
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

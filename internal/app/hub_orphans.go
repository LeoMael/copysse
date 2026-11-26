package app

import (
	"context"
	"slices"
	"time"

	"copysse/internal/domain"
)

// orphanAge: un objeto que ningún índice nombra solo se borra si se subió
// hace más de esto (docs/AUDITORIA_FASE2.md M3).
const orphanAge = time.Hour

// maxOrphans es lo más que se borra en una confirmación (la lista drop de
// una subida tiene un tope de 1 MiB en el servidor).
const maxOrphans = 2000

// orphans son los objetos huérfanos del espacio al confirmar next (ver
// orphanObjects). Si el servidor no sabe listarlos (una puerta antigua) o
// falla, no impide la subida: no se borra ninguno.
func (h *Hub) orphans(ctx context.Context, v *view, next *domain.HubIndex, drop []string) []string {
	list, err := h.d.Reader.ListObjects(ctx, v.srv, v.space)
	if err != nil {
		return nil
	}
	return orphanObjects(list, next, drop, h.now())
}

// orphanObjects son los "objects/<sha>.age" de list que el índice next no
// nombra, que no están ya en drop y que se subieron hace más de orphanAge:
// los de una subida que los mandó sin que su índice los nombrara, que si no
// se quedarían en el disco para siempre. Uno sin fecha no se borra.
func orphanObjects(list []HubObjectInfo, next *domain.HubIndex, drop []string, now time.Time) []string {
	keep := next.Objects()
	var out []string
	for _, o := range list {
		name := "objects/" + o.Name + ".age"
		if keep[o.Name] || o.Uploaded.IsZero() || now.Sub(o.Uploaded) <= orphanAge || slices.Contains(drop, name) {
			continue
		}
		if !domain.ValidObject(o.Name) || len(out) == maxOrphans {
			continue
		}
		out = append(out, name)
	}
	return out
}

package sys

import (
	"context"

	"copysse/internal/domain"
)

// Projects describe carpetas de proyecto de este equipo (app.ProjectProber).
type Projects struct{}

// Project da la ruta física de dir, la raíz del repositorio (o dir si no
// lo es) y su git (nil si no hay), con el git endurecido de este paquete.
func (Projects) Project(ctx context.Context, dir string) (domain.Project, error) {
	real, err := RealPath(dir)
	if err != nil {
		return domain.Project{}, err
	}
	p := domain.Project{Cwd: real, Root: real}
	if g := Git(ctx, real); g != nil {
		p.Git, p.Root = g, g.Root
	}
	return p, nil
}

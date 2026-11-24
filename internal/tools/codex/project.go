package codex

import (
	"context"
	"os"

	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// projectFor describe la carpeta de trabajo de las sesiones exportadas: su
// raíz git (o la propia carpeta) y avisos sobre el estado del repo.
func projectFor(ctx context.Context, cwd string) (domain.Project, []domain.Warning) {
	p := domain.Project{Cwd: cwd, Root: cwd}
	if fi, err := os.Stat(cwd); err != nil || !fi.IsDir() {
		return p, []domain.Warning{warning(domain.WarnGitState,
			"la carpeta original ya no existe en este equipo: no puedo comprobar git")}
	}
	g := sys.Git(ctx, cwd)
	if g == nil {
		return p, nil
	}
	p.Root = g.Root
	p.Git = g
	return p, gitWarnings(g)
}

func gitWarnings(g *domain.GitInfo) []domain.Warning {
	var out []domain.Warning
	if g.Dirty {
		out = append(out, warning(domain.WarnGitState,
			"el repo tiene cambios sin commit: la sesión no lleva el código, haz commit y push"))
	}
	switch {
	case g.Unpushed > 0:
		out = append(out, warning(domain.WarnGitState, text.Plural(g.Unpushed, "hay %d commit sin push", "hay %d commits sin push"), g.Unpushed))
	case g.Unpushed < 0:
		out = append(out, warning(domain.WarnGitState,
			"la rama no tiene remoto: el otro equipo no podrá traer el código con git pull"))
	}
	return out
}

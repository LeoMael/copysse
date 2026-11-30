package claude

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// PlanExport decide qué sesiones, carpetas hermanas, checkpoints y memoria
// van en el paquete. No escribe nada.
func (t *Tool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	home := acc.Home
	projCwd, preferDir, err := exportProjectDir(home, req.ProjectCwd)
	if err != nil {
		return nil, err
	}
	sessions, err := selectSessions(home, req, projCwd, preferDir)
	if err != nil {
		return nil, err
	}
	launch, err := exportLaunchCwd(sessions, projCwd, preferDir)
	if err != nil {
		return nil, err
	}
	plan := &app.ExportPlan{}
	plan.Project, plan.Warnings = exportProject(ctx, launch)
	for _, s := range sessions {
		entries, left, err := sessionEntries(s, sidecarRule(req))
		if err != nil {
			return nil, err
		}
		plan.Warnings = append(plan.Warnings, sidecarLeft(s, left)...)
		plan.Sessions = append(plan.Sessions, toDomain(s))
		plan.Entries = append(plan.Entries, entries...)
	}
	addCheckpoints(plan, home, sessions, req.WithCheckpoints)
	addMemory(plan, home, req.WithMemory)
	plan.Warnings = append(plan.Warnings, sessionWarnings(home, sessions)...)
	plan.Warnings = append(plan.Warnings, gitWarnings(plan.Project.Git)...)
	plan.Warnings = append(plan.Warnings, sizeWarning(plan.TotalSize())...)
	return plan, nil
}

// exportProjectDir convierte la carpeta del proyecto en ruta física y busca
// su carpeta en projects/ ("" si es una ruta larga sin carpeta todavía).
func exportProjectDir(home, cwd string) (real, dir string, err error) {
	if cwd == "" {
		return "", "", nil
	}
	if real, err = sys.RealPath(cwd); err != nil {
		return "", "", err
	}
	dir, err = projectDirName(home, real)
	if errors.Is(err, errNoProjectDir) {
		return real, "", nil
	}
	return real, dir, err
}

// selectSessions elige la más reciente del proyecto (Latest) o las de los
// IDs pedidos, sin repetir, y exige que sean todas del mismo proyecto.
func selectSessions(home string, req app.ExportRequest, projCwd, preferDir string) ([]*session, error) {
	var out []*session
	switch {
	case req.Latest:
		s, err := latestSession(home, projCwd, preferDir)
		if err != nil {
			return nil, err
		}
		out = []*session{s}
	case len(req.IDs) == 0:
		return nil, errors.New("indica qué sesiones exportar (IDs o --latest); míralas con `copysse session list`")
	default:
		var err error
		if out, err = sessionsByID(home, req.IDs, preferDir); err != nil {
			return nil, err
		}
	}
	for _, s := range out[1:] {
		if s.ProjectDir != out[0].ProjectDir {
			return nil, errors.New("todas las sesiones de un paquete deben ser del mismo proyecto")
		}
	}
	return out, nil
}

func latestSession(home, projCwd, preferDir string) (*session, error) {
	if projCwd == "" {
		return nil, errors.New("--latest necesita saber el proyecto (--project)")
	}
	if preferDir == "" {
		return nil, fmt.Errorf("no hay sesiones para %s", projCwd)
	}
	list, err := listSessionsStrict(home, preferDir)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no hay sesiones para %s", projCwd)
	}
	return list[0], nil
}

// sessionsByID busca cada ID; un ID repetido se ignora (duplicaría
// archivos) y uno que está en varios proyectos se desempata con preferDir.
func sessionsByID(home string, ids []string, preferDir string) ([]*session, error) {
	seen := map[string]bool{}
	var out []*session
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		matches, err := findSessions(home, id)
		if err != nil {
			return nil, err
		}
		pick, err := pickSession(id, matches, preferDir)
		if err != nil {
			return nil, err
		}
		out = append(out, pick)
	}
	return out, nil
}

func pickSession(id string, matches []*session, preferDir string) (*session, error) {
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no encontré la sesión %s", id)
	case 1:
		return matches[0], nil
	}
	for _, m := range matches {
		if preferDir != "" && m.ProjectDir == preferDir {
			return m, nil
		}
	}
	return nil, fmt.Errorf("la sesión %s aparece en %d proyectos; indica cuál con --project", id, len(matches))
}

// exportLaunchCwd es la carpeta original desde la que se abrió claude.
func exportLaunchCwd(sessions []*session, projCwd, preferDir string) (string, error) {
	first := sessions[0]
	if first.LaunchCwd != "" {
		return first.LaunchCwd, nil
	}
	if preferDir != "" && preferDir == first.ProjectDir {
		return projCwd, nil
	}
	return "", fmt.Errorf("no pude deducir la carpeta original de la sesión (proyecto %s); indícala con --project", first.ProjectDir)
}

package codex

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/pathmap"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Rutas dentro del paquete .copysse.
const (
	bundleSessions = "codex/sessions/"           // + ruta relativa a sessions/
	bundleIndex    = "codex/session_index.jsonl" // líneas de índice de las sesiones del paquete
)

// PlanExport elige las sesiones pedidas (con sus subagentes) y describe qué
// empaquetar. Todas deben compartir la carpeta de trabajo. No escribe nada.
func (t *Tool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	all, scanWarns, err := scanHome(acc.Home)
	if err != nil {
		return nil, err
	}
	chosen, err := selectSessions(all, req, acc.Home)
	if err != nil {
		return nil, err
	}
	files := withSubagents(all, chosen, req.NoSubagents)
	cwd, warns, err := checkExportFiles(files)
	if err != nil {
		return nil, err
	}
	proj, gitWarns := projectFor(ctx, cwd)
	plan := &app.ExportPlan{Project: proj, Warnings: append(append(scanWarns, warns...), gitWarns...)}
	for _, r := range files {
		plan.Sessions = append(plan.Sessions, toSession(r))
		plan.Entries = append(plan.Entries, app.ExportEntry{Src: r.Path, Dst: bundleSessions + bundleRel(r), CutPartialLine: true})
	}
	idx, err := exportIndex(acc.Home, files)
	if err != nil {
		return nil, err
	}
	if len(idx) > 0 {
		plan.Entries = append(plan.Entries, app.ExportEntry{Data: idx, Dst: bundleIndex})
	}
	plan.Warnings = append(plan.Warnings, warning(domain.WarnSessionRunning,
		"si alguna sesión sigue abierta en Codex, se copia hasta el último mensaje completo"))
	return plan, ctx.Err()
}

// selectSessions resuelve req.Latest o req.IDs.
func selectSessions(all []*rollout, req app.ExportRequest, home string) ([]*rollout, error) {
	if req.Latest {
		return latestSession(all, req.ProjectCwd)
	}
	if len(req.IDs) == 0 {
		return nil, errors.New("indica qué sesiones exportar (IDs o --latest); míralas con `copysse session list --tool codex`")
	}
	var out []*rollout
	seen := map[string]bool{}
	for _, id := range req.IDs {
		if !IsSessionID(id) {
			return nil, errors.New("id de sesión de Codex no válido: " + text.Sanitize(id))
		}
		if seen[strings.ToLower(id)] {
			continue
		}
		seen[strings.ToLower(id)] = true
		r, err := uniqueSession(all, id, home)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// latestSession es la sesión principal más reciente abierta en projectCwd.
func latestSession(all []*rollout, projectCwd string) ([]*rollout, error) {
	if projectCwd == "" {
		return nil, errors.New("--latest necesita saber el proyecto (--project)")
	}
	cwd, err := sys.RealPath(projectCwd)
	if err != nil {
		return nil, err
	}
	for _, r := range all { // scanHome ya ordena por mtime
		if !r.Archived && !r.isSubagent() && pathmap.EqualPath(r.Cwd, cwd) {
			return []*rollout{r}, nil
		}
	}
	return nil, fmt.Errorf("no hay sesiones de Codex para %s: %w", text.Sanitize(cwd), app.ErrNoSessions)
}

func uniqueSession(all []*rollout, id, home string) (*rollout, error) {
	matches := matchID(all, id)
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("no encontré la sesión %s en %s", strings.ToLower(id), home)
	case 1:
		return matches[0], nil
	}
	return nil, fmt.Errorf("la sesión %s aparece %d veces en %s; no sé cuál exportar", strings.ToLower(id), len(matches), home)
}

// withSubagents añade a las sesiones elegidas sus subagentes (sin repetir).
func withSubagents(all, chosen []*rollout, none bool) []*rollout {
	out := append([]*rollout(nil), chosen...)
	if none {
		return out
	}
	in := map[string]bool{}
	for _, r := range chosen {
		in[r.ID] = true
	}
	for _, r := range chosen {
		for _, c := range subagentsOf(all, r.ID) {
			if !in[c.ID] {
				in[c.ID] = true
				out = append(out, c)
			}
		}
	}
	return out
}

// checkExportFiles exige un mismo cwd absoluto en todas y reúne avisos.
func checkExportFiles(files []*rollout) (string, []domain.Warning, error) {
	cwd := ""
	var warns []domain.Warning
	for _, r := range files {
		switch {
		case r.Cwd == "":
			return "", nil, fmt.Errorf("la sesión %s no tiene cabecera session_meta con cwd: no sé de qué carpeta es", r.ID)
		case !isAbsAny(r.Cwd):
			return "", nil, fmt.Errorf("la sesión %s tiene un cwd que no es una ruta absoluta", r.ID)
		case cwd == "":
			cwd = r.Cwd
		case r.Cwd != cwd:
			return "", nil, errors.New("todas las sesiones de un paquete deben ser de la misma carpeta (cwd); expórtalas por separado")
		}
		warns = append(warns, fileWarnings(r)...)
	}
	return cwd, warns, nil
}

func fileWarnings(r *rollout) []domain.Warning {
	var out []domain.Warning
	if r.Archived {
		out = append(out, warning(domain.WarnGeneric,
			"la sesión %s está archivada: en el destino quedará como sesión normal", short(r.ID)))
	}
	if r.MetaID != "" && !strings.EqualFold(r.MetaID, r.ID) {
		out = append(out, warning(domain.WarnGeneric,
			"la sesión %s tiene en su cabecera otro id (%s)", short(r.ID), text.Sanitize(short(r.MetaID))))
	}
	return out
}

// bundleRel es la ruta relativa a sessions/ con la que viaja r. Las
// archivadas se colocan en YYYY/MM/DD según la fecha de su nombre.
func bundleRel(r *rollout) string {
	if r.Archived {
		if _, rel, ok := ParseRolloutName(filepath.Base(r.Path)); ok {
			return rel
		}
	}
	return r.RelPath
}

func warning(code, format string, args ...any) domain.Warning {
	return domain.Warning{Code: code, Text: fmt.Sprintf(format, args...)}
}

package claude

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// Rutas dentro del paquete (compatibles con los paquetes ya existentes).
const (
	bundleSessions    = "claude/session"
	bundleCheckpoints = "claude/file-history"
	bundleMemory      = "claude/memory"
)

// largeExport es el tamaño a partir del cual se avisa del consumo de límite.
const largeExport = 20 << 20

// exportProject describe la carpeta de lanzamiento y su repositorio. La
// raíz es la de git (la memoria se comparte entre worktrees) o la propia
// carpeta.
func exportProject(ctx context.Context, launch string) (domain.Project, []domain.Warning) {
	p := domain.Project{Cwd: launch, Root: launch}
	if !isDir(launch) {
		return p, []domain.Warning{{Code: domain.WarnGitState,
			Text: "la carpeta original ya no existe en este equipo: no puedo comprobar git"}}
	}
	if g := sys.Git(ctx, launch); g != nil {
		p.Root = g.Root
		p.Git = g
	}
	return p, nil
}

// sessionEntries son el .jsonl (sin una última línea a medias) y su carpeta
// hermana. Con noSubagents, la hermana va sin subagents/ (si desapareció,
// solo el .jsonl; si no se puede leer, es un error).
func sessionEntries(s *session, noSubagents bool) ([]app.ExportEntry, error) {
	out := []app.ExportEntry{{Src: s.Path, Dst: path.Join(bundleSessions, s.ID+".jsonl"), CutPartialLine: true}}
	if s.SidecarDir == "" {
		return out, nil
	}
	dst := path.Join(bundleSessions, s.ID)
	if !noSubagents {
		return append(out, app.ExportEntry{Src: s.SidecarDir, Dst: dst}), nil
	}
	entries, err := os.ReadDir(s.SidecarDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("leer la carpeta de la sesión %s: %w", short(s.ID), err)
	}
	for _, e := range entries {
		if e.Name() != "subagents" && (e.IsDir() || e.Type().IsRegular()) {
			out = append(out, app.ExportEntry{Src: filepath.Join(s.SidecarDir, e.Name()), Dst: path.Join(dst, e.Name())})
		}
	}
	return out, nil
}

// addCheckpoints añade file-history/<id> de cada sesión si se pidió.
func addCheckpoints(plan *app.ExportPlan, home string, sessions []*session, want bool) {
	if !want {
		return
	}
	for _, s := range sessions {
		d := filepath.Join(home, "file-history", s.ID)
		if isDir(d) {
			plan.Entries = append(plan.Entries, app.ExportEntry{Src: d, Dst: path.Join(bundleCheckpoints, s.ID)})
			plan.WithCheckpoints = true
		}
	}
}

// addMemory añade la memoria de la raíz del proyecto si se pidió y existe.
func addMemory(plan *app.ExportPlan, home string, want bool) {
	if !want {
		return
	}
	enc, err := projectDirName(home, plan.Project.Root)
	if err != nil && !errors.Is(err, errNoProjectDir) {
		plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: "pediste --with-memory pero no pude buscar la memoria del proyecto: " + text.Sanitize(err.Error())})
		return
	}
	d := filepath.Join(projectsDir(home), enc, "memory")
	if err != nil || !hasFiles(d) {
		plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnGeneric,
			Text: "pediste --with-memory pero este proyecto no tiene memoria"})
		return
	}
	plan.Entries = append(plan.Entries, app.ExportEntry{Src: d, Dst: bundleMemory})
	plan.WithMemory = true
}

// sessionWarnings avisa de sesiones abiertas y de líneas ilegibles.
func sessionWarnings(home string, sessions []*session) []domain.Warning {
	var out []domain.Warning
	running := runningSessionIDs(home)
	for _, s := range sessions {
		if pid, ok := running[s.ID]; ok {
			out = append(out, domain.Warning{Code: domain.WarnSessionRunning, Text: fmt.Sprintf(
				"la sesión %s está abierta ahora (pid %d): se copia hasta el último mensaje completo; lo que escribas después no viajará", short(s.ID), pid)})
		}
		if s.BadLines > 0 {
			out = append(out, domain.Warning{Code: domain.WarnInvalidLines,
				Text: fmt.Sprintf(text.Plural(s.BadLines, "la sesión %s tiene %d línea ilegible", "la sesión %s tiene %d líneas ilegibles"), short(s.ID), s.BadLines)})
		}
	}
	return out
}

// gitWarnings avisa de lo que no viaja con la sesión (código sin commit o sin push).
func gitWarnings(g *domain.GitInfo) []domain.Warning {
	if g == nil {
		return nil
	}
	var out []domain.Warning
	if g.Dirty {
		out = append(out, domain.Warning{Code: domain.WarnGitState,
			Text: "el repo tiene cambios sin commit: la sesión no lleva el código, haz commit y push"})
	}
	switch {
	case g.Unpushed > 0:
		out = append(out, domain.Warning{Code: domain.WarnGitState, Text: text.Pluralf(g.Unpushed, "hay %d commit sin push", "hay %d commits sin push")})
	case g.Unpushed < 0:
		out = append(out, domain.Warning{Code: domain.WarnGitState,
			Text: "la rama no tiene remoto: el otro equipo no podrá traer el código con git pull"})
	}
	return out
}

func sizeWarning(total int64) []domain.Warning {
	if total <= largeExport {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnGeneric, Text: fmt.Sprintf(
		"las sesiones pesan %s: reanudar una sesión larga consume bastante límite", text.HumanSize(total))}}
}

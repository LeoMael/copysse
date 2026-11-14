package codex

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// scanHome lee todos los rollouts de home (sessions/ y archived_sessions/),
// con su título del índice, del más reciente (mtime) al más antiguo. Si las
// carpetas no existen devuelve una lista vacía. Un rollout que no se puede
// leer se omite con un aviso (WarnPartial).
func scanHome(home string) ([]*rollout, []domain.Warning, error) {
	paths, archived, err := listRollouts(home)
	if err != nil {
		return nil, nil, err
	}
	index, err := readIndex(home)
	if err != nil {
		return nil, nil, err
	}
	out := make([]*rollout, 0, len(paths))
	var warns []domain.Warning
	for _, p := range paths {
		r, err := readRollout(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue // desapareció entre el listado y la lectura
		}
		if err != nil {
			warns = append(warns, warning(domain.WarnPartial, "se omite %s: %s", text.Sanitize(p), text.Sanitize(err.Error())))
			continue
		}
		r.Archived = archived[p]
		if !r.Archived {
			// Ruta real dentro de sessions/ (puede no seguir YYYY/MM/DD).
			if rel, err := filepath.Rel(filepath.Join(home, SessionsDir), r.Path); err == nil {
				r.RelPath = filepath.ToSlash(rel)
			}
		}
		r.Title = index[r.ID].ThreadName
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ModTime.After(out[j].ModTime) })
	return out, warns, nil
}

// scanHomeStrict es scanHome sin omitir nada: un rollout ilegible es un
// error (al importar hay que ver todos los IDs para no repetir ninguno).
func scanHomeStrict(home string) ([]*rollout, error) {
	all, warns, err := scanHome(home)
	if err == nil && len(warns) > 0 {
		err = errors.New(warns[0].Text)
	}
	return all, err
}

// listRollouts devuelve las rutas de los rollouts y cuáles están archivados.
func listRollouts(home string) ([]string, map[string]bool, error) {
	var paths []string
	archived := map[string]bool{}
	for _, dir := range []string{SessionsDir, ArchivedDir} {
		found, err := walkRollouts(filepath.Join(home, dir))
		if err != nil {
			return nil, nil, fmt.Errorf("recorrer %s: %w", filepath.Join(home, dir), err)
		}
		for _, p := range found {
			archived[p] = dir == ArchivedDir
		}
		paths = append(paths, found...)
	}
	return paths, archived, nil
}

// walkRollouts busca rollout-*.jsonl bajo root, saltando carpetas ocultas
// (temporales de importación) y lo que no sea un archivo normal.
func walkRollouts(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil && errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return err
		case d.IsDir() && p != root && strings.HasPrefix(d.Name(), "."):
			return filepath.SkipDir
		case d.Type().IsRegular() && rolloutRe.MatchString(d.Name()):
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// subagentsOf devuelve, de all, los descendientes (hijos, nietos…) de id.
func subagentsOf(all []*rollout, id string) []*rollout {
	var out []*rollout
	seen := map[string]bool{id: true}
	for queue := []string{id}; len(queue) > 0; queue = queue[1:] {
		for _, r := range all {
			if r.ParentID == queue[0] && !seen[r.ID] {
				seen[r.ID] = true
				out = append(out, r)
				queue = append(queue, r.ID)
			}
		}
	}
	return out
}

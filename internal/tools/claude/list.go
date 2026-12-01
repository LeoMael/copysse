package claude

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// listSessions lista las sesiones de un proyecto, o de todos si projectDir
// es "". projectDir puede ser el nombre codificado o una ruta absoluta. Si
// la carpeta no existe devuelve una lista vacía. El resultado va del más
// reciente al más antiguo y con Running marcado. Una carpeta de proyecto o
// una sesión que no se pueden leer se omiten con un aviso (WarnPartial).
func listSessions(home, projectDir string) ([]*session, []domain.Warning, error) {
	dirs, err := projectDirs(home, projectDir)
	if err != nil {
		return nil, nil, err
	}
	var paths []string
	var warns []domain.Warning
	for _, d := range dirs {
		ps, err := sessionFiles(d)
		if err != nil {
			warns = append(warns, skipWarning(d, err))
			continue
		}
		paths = append(paths, ps...)
	}
	sessions, skipped := scanAll(paths)
	markRunning(home, sessions)
	sort.SliceStable(sessions, func(i, j int) bool {
		return sessions[i].ModTime.After(sessions[j].ModTime)
	})
	return sessions, append(warns, skipped...), nil
}

// listSessionsStrict es listSessions sin omitir nada: lo ilegible es un error.
func listSessionsStrict(home, projectDir string) ([]*session, error) {
	return strict(listSessions(home, projectDir))
}

// strict convierte el primer aviso de lo que se omitió en un error.
func strict(list []*session, warns []domain.Warning, err error) ([]*session, error) {
	if err == nil && len(warns) > 0 {
		err = errors.New(warns[0].Text)
	}
	return list, err
}

func skipWarning(path string, err error) domain.Warning {
	return domain.Warning{Code: domain.WarnPartial,
		Text: "se omite " + text.Sanitize(path) + ": " + text.Sanitize(err.Error())}
}

// projectDirs resuelve qué carpetas de proyecto hay que leer.
func projectDirs(home, projectDir string) ([]string, error) {
	root := projectsDir(home)
	switch {
	case filepath.IsAbs(projectDir):
		return []string{projectDir}, nil
	case projectDir != "":
		return []string{filepath.Join(root, projectDir)}, nil
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	return dirs, nil
}

// sessionFiles devuelve los <uuid>.jsonl de una carpeta de proyecto.
func sessionFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.Type().IsRegular() && strings.HasSuffix(name, ".jsonl") && isSessionID(strings.TrimSuffix(name, ".jsonl")) {
			out = append(out, filepath.Join(dir, name))
		}
	}
	return out, nil
}

// maxReaders es cuántos registros se leen a la vez: cada uno puede tener en
// memoria su línea más larga (varios MB), así que no tantos como procesadores.
func maxReaders() int { return min(4, runtime.NumCPU()) }

// scanAll lee varios .jsonl en paralelo. Un archivo que desaparece entre el
// listado y la lectura se omite; uno que no se puede leer, con un aviso.
func scanAll(paths []string) ([]*session, []domain.Warning) {
	out := make([]*session, len(paths))
	errs := make([]error, len(paths))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(maxReaders(), len(paths)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i], errs[i] = scanSession(paths[i])
			}
		}()
	}
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	sessions := make([]*session, 0, len(paths))
	var warns []domain.Warning
	for i, s := range out {
		switch {
		case errors.Is(errs[i], fs.ErrNotExist):
		case errs[i] != nil:
			warns = append(warns, skipWarning(paths[i], errs[i]))
		default:
			sessions = append(sessions, s)
		}
	}
	return sessions, warns
}

// findSessions busca un ID en todos los proyectos. Puede haber más de una
// coincidencia (Claude Code se niega a reanudar IDs ambiguos). Una
// coincidencia que no se puede leer es un error.
func findSessions(home, id string) ([]*session, error) {
	if !isSessionID(id) {
		return nil, errors.New("id de sesión inválido: " + text.Sanitize(id))
	}
	dirs, err := projectDirs(home, "")
	if err != nil {
		return nil, err
	}
	var matches []string
	for _, d := range dirs {
		p := filepath.Join(d, id+".jsonl")
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			matches = append(matches, p)
		}
	}
	sort.Strings(matches)
	found, warns := scanAll(matches)
	sessions, err := strict(found, warns, nil)
	if err != nil {
		return nil, err
	}
	markRunning(home, sessions)
	return sessions, nil
}

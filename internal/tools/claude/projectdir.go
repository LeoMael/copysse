package claude

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// errNoProjectDir indica que la carpeta de proyecto de una ruta larga (con
// hash) no existe todavía.
var errNoProjectDir = errors.New("la ruta es tan larga que Claude le pone un hash no documentado y no encontré su carpeta: abre `claude` una vez en esa carpeta y repite")

// projectDirName devuelve el nombre de la carpeta de projects/ que Claude
// Code usa para cwd. Si el nombre codificado cabe, lo devuelve tal cual
// (exista o no). Si es demasiado largo, busca la carpeta existente que
// empiece por truncatedPrefix; errNoProjectDir si no la encuentra.
func projectDirName(home, cwd string) (string, error) {
	enc, tooLong := encodeProjectDir(cwd)
	if !tooLong {
		return enc, nil
	}
	return findTruncated(home, cwd, enc)
}

// findTruncated busca la carpeta de un nombre codificado largo. Como dos
// rutas largas pueden compartir los 200 primeros caracteres, una candidata
// solo vale si alguna de sus sesiones se abrió en cwd o si no tiene
// sesiones con cwd (p. ej. solo memoria).
func findTruncated(home, cwd, enc string) (string, error) {
	prefix := truncatedPrefix(enc)
	entries, err := os.ReadDir(projectsDir(home))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("leer las carpetas de proyecto: %w", err)
	}
	var found []string
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		ok, err := candidateFor(home, e.Name(), cwd)
		if err != nil {
			return "", err
		}
		if ok {
			found = append(found, e.Name())
		}
	}
	switch len(found) {
	case 0:
		return "", errNoProjectDir
	case 1:
		return found[0], nil
	}
	return "", errors.New("hay varias carpetas de proyecto con hash para esa ruta tan larga y no sé cuál es la buena")
}

// candidateFor indica si las sesiones de projects/<dir> son de cwd (o no
// dicen de dónde son).
func candidateFor(home, dir, cwd string) (bool, error) {
	list, err := listSessionsStrict(home, filepath.Join(projectsDir(home), dir))
	if err != nil {
		return false, err
	}
	ok := true
	for _, s := range list {
		if len(s.Cwds) == 0 {
			continue
		}
		if slices.Contains(s.Cwds, cwd) {
			return true, nil
		}
		ok = false
	}
	return ok, nil
}

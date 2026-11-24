package codex

import (
	"copysse/internal/infra/extfs"

	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// errOutside indica un archivo cuyo enlace simbólico sale de su carpeta.
var errOutside = errors.New("el enlace simbólico sale de la carpeta")

// readInside lee rel dentro de root sin salir de ella: sigue los enlaces
// simbólicos pero solo si el destino sigue dentro de root. Un archivo
// inexistente envuelve fs.ErrNotExist; uno que no es normal o pasa de
// maxExtFileBytes es un error. Solo lee.
func readInside(root, rel string) ([]byte, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolver %s: %w", root, err)
	}
	p, err := filepath.EvalSymlinks(filepath.Join(realRoot, rel))
	if err != nil {
		return nil, fmt.Errorf("resolver %s: %w", rel, err)
	}
	if !extfs.IsUnder(realRoot, p) {
		return nil, fmt.Errorf("%s: %w", rel, errOutside)
	}
	return extfs.ReadLimited(p, maxExtFileBytes)
}

// isDirEntry indica si la entrada de root es una carpeta (o un enlace a una).
func isDirEntry(root string, e fs.DirEntry) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&fs.ModeSymlink == 0 {
		return false
	}
	fi, err := os.Stat(filepath.Join(root, e.Name()))
	return err == nil && fi.IsDir()
}

// collapse deja un texto en una sola línea.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

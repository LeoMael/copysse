package extfs

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// IsUnder indica si p está dentro de root (o es root). Ambas deben venir ya
// resueltas (sin enlaces simbólicos): solo compara rutas.
func IsUnder(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// ReadLimited lee un archivo normal de hasta max bytes. Falla si no es un
// archivo normal o pasa de max (ErrTreeTooLarge).
func ReadLimited(p string, max int64) ([]byte, error) {
	data, _, err := ReadLimitedMode(p, max)
	return data, err
}

// ReadLimitedMode es ReadLimited y además devuelve los permisos del archivo.
// Comprueba sobre el descriptor abierto que sigue siendo un archivo normal.
func ReadLimitedMode(p string, max int64) ([]byte, fs.FileMode, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	return readOpen(f, max)
}

// readOpen lee un archivo ya abierto: debe ser normal y no pasar de max.
func readOpen(f *os.File, max int64) ([]byte, fs.FileMode, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	if !fi.Mode().IsRegular() {
		return nil, 0, fmt.Errorf("no es un archivo normal")
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, 0, err
	}
	if int64(len(data)) > max {
		return nil, 0, fmt.Errorf("pasa de %s: %w", sizeLabel(max), ErrTreeTooLarge)
	}
	return data, fi.Mode().Perm(), nil
}

func sizeLabel(n int64) string {
	if n >= 1<<20 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d KiB", n>>10)
}

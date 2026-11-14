package sys

import (
	"context"
	"os"
)

// Files borra archivos del usuario (app.FileRemover).
type Files struct{}

// Remove borra path (un archivo; nunca una carpeta con contenido).
func (Files) Remove(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Remove(path)
}

// TempWorkDir crea una carpeta temporal nueva (0700) con el prefijo dado y
// devuelve su ruta y la función que la borra con todo su contenido.
func TempWorkDir(prefix string) (string, func() error, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", nil, err
	}
	return dir, func() error { return os.RemoveAll(dir) }, nil
}

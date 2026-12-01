package sys

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"copysse/internal/infra/scratch"
)

// Files borra archivos del usuario (app.FileRemover) y dice si existen
// (app.OutputChecker).
type Files struct{}

// Exists indica si hay algo (archivo, carpeta o enlace) en path.
func (Files) Exists(ctx context.Context, path string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// Remove borra path (un archivo; nunca una carpeta con contenido).
func (Files) Remove(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Remove(path)
}

// TempWorkDir crea una carpeta temporal nueva (0700) con el prefijo dado y
// devuelve su ruta y la función que la borra con todo su contenido
// (infra/scratch: si este proceso muere sin borrarla, la barre el siguiente).
func TempWorkDir(prefix string) (string, func() error, error) {
	return scratch.New("", prefix)
}

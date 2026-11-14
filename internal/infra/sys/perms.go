package sys

import (
	"os"
	"runtime"

	"copysse/internal/app"
)

// FilePerms implementa app.FilePerms con el sistema de archivos real.
type FilePerms struct{}

var _ app.FilePerms = FilePerms{}

// Stat devuelve si path es una carpeta y sus permisos (sigue enlaces). Si
// no existe, el error cumple errors.Is(err, fs.ErrNotExist).
func (FilePerms) Stat(path string) (app.FileStat, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return app.FileStat{}, err
	}
	return app.FileStat{IsDir: fi.IsDir(), Perm: fi.Mode().Perm()}, nil
}

// UnixPerms es false en Windows, donde los permisos Unix no significan nada.
func (FilePerms) UnixPerms() bool { return runtime.GOOS != "windows" }

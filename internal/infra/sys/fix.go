package sys

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"copysse/internal/app"
)

// Chmoder cambia permisos en el sistema de archivos real (app.PermFixer).
type Chmoder struct{}

var _ app.PermFixer = Chmoder{}

// Chmod deja path con mode (sigue enlaces, como os.Chmod).
func (Chmoder) Chmod(path string, mode fs.FileMode) error { return os.Chmod(path, mode) }

// CLIBeside es el `copysse` (copysse.exe en Windows) que está en la misma
// carpeta que el ejecutable de la app de escritorio, y su destino en
// ~/.local/bin (app.CLISource). Los campos nil usan los del sistema.
type CLIBeside struct {
	Executable func() (string, error)
	Home       func() (string, error)
}

var _ app.CLISource = CLIBeside{}

// Source devuelve el binario y su destino; ok = false si no hay binario
// junto a la app o si ya es el mismo archivo que el destino.
func (c CLIBeside) Source() (src, dst string, ok bool) {
	exe, home := c.Executable, c.Home
	if exe == nil {
		exe = os.Executable
	}
	if home == nil {
		home = os.UserHomeDir
	}
	self, err := exe()
	if err != nil {
		return "", "", false
	}
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	h, err := home()
	if err != nil {
		return "", "", false
	}
	name := "copysse"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	src, dst = filepath.Join(filepath.Dir(self), name), filepath.Join(h, ".local", "bin", name)
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() || src == self {
		return "", "", false
	}
	if same, err := os.Stat(dst); err == nil && os.SameFile(fi, same) {
		return "", "", false
	}
	return src, dst, true
}

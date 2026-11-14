package sys

import (
	"errors"
	"os"
	"runtime"

	"golang.org/x/term"

	"copysse/internal/domain"
)

// IsTerminal indica si f es una terminal interactiva.
func IsTerminal(f *os.File) bool {
	return f != nil && term.IsTerminal(int(f.Fd()))
}

// ErrNotInstalled indica que el ejecutable no está en el PATH.
var ErrNotInstalled = errors.New("no está en el PATH")

// CurrentShell es el intérprete de las líneas que se muestran (reanudar,
// variables de entorno): PowerShell en Windows y sh en el resto.
func CurrentShell() domain.Shell { return shellFor(runtime.GOOS) }

func shellFor(goos string) domain.Shell {
	if goos == "windows" {
		return domain.ShellPowerShell
	}
	return domain.ShellSh
}

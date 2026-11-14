//go:build windows

package fsx

import (
	"errors"
	"io/fs"
	"syscall"

	"golang.org/x/sys/windows"
)

// isTransientRename detecta los bloqueos pasajeros típicos de Windows
// (antivirus, indexador, otro proceso con el archivo abierto).
func isTransientRename(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) ||
		errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}

// isCrossDevice indica que el rename falló por ser otra unidad.
func isCrossDevice(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE) || errors.Is(err, syscall.EXDEV)
}

// setPerm no hace nada en Windows: los bits Unix solo controlarían el
// atributo de solo lectura, que impediría luego mover o borrar el archivo.
func setPerm(string, fs.FileMode) error { return nil }

// syncDir no aplica en Windows.
func syncDir(string) {}

//go:build !windows

package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
)

// isTransientRename: en Unix ningún error de rename merece reintento.
func isTransientRename(error) bool { return false }

// isCrossDevice indica que el rename falló por ser otro sistema de archivos.
func isCrossDevice(err error) bool { return errors.Is(err, syscall.EXDEV) }

// setPerm fija los permisos de path. Se llama siempre después de escribir.
func setPerm(path string, perm fs.FileMode) error {
	if err := os.Chmod(path, perm); err != nil {
		return fmt.Errorf("no pude fijar los permisos de %s: %w", path, err)
	}
	return nil
}

// syncDir sincroniza la carpeta para que un rename sobreviva a un corte de
// luz. Es de mejor esfuerzo.
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

//go:build !windows

package sys

import (
	"os"
	"path/filepath"
)

// DocumentsDir es la carpeta Documentos del usuario (~/Documents fuera de
// Windows; en Windows se respeta la redirección a OneDrive).
func DocumentsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents"), nil
}

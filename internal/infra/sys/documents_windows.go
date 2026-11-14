//go:build windows

package sys

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// DocumentsDir es la carpeta Documentos del usuario. En Windows se pregunta al
// sistema por la carpeta conocida (FOLDERID_Documents), que respeta la
// redirección a OneDrive; si falla, se usa %USERPROFILE%\Documents.
func DocumentsDir() (string, error) {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DEFAULT); err == nil && p != "" {
		return p, nil
	}
	if up := os.Getenv("USERPROFILE"); up != "" && filepath.IsAbs(up) {
		return filepath.Join(up, "Documents"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents"), nil
}

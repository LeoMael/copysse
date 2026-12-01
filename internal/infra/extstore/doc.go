// Package extstore guarda en este equipo lo que copysse sabe de las
// extensiones: la papelera (<config>/ext-trash) y las favoritas
// (<config>/ext-favorites.json). Carpetas 0700 y archivos propios 0600. Lo
// que está en la papelera conserva sus permisos, dentro de una carpeta 0700.
package extstore

import (
	"path/filepath"

	"copysse/internal/infra/sys"
)

// configPath es dir o, si está vacío, <config>/name.
func configPath(dir, name string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	c, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(c, name), nil
}

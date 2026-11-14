// Package setupmark guarda si la preparación del equipo (app.Setup) ya se
// completó: un archivo `setup-done` en la carpeta de configuración de
// copysse (sin secretos).
package setupmark

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/sys"
)

// FileName es el nombre de la marca.
const FileName = "setup-done"

// Marker es app.SetupMarker. Dir "" = sys.ConfigDir().
type Marker struct{ Dir string }

var _ app.SetupMarker = Marker{}

func (m Marker) path() (string, error) {
	dir := m.Dir
	if dir == "" {
		d, err := sys.ConfigDir()
		if err != nil {
			return "", err
		}
		dir = d
	}
	return filepath.Join(dir, FileName), nil
}

// Done dice si la marca existe.
func (m Marker) Done() (bool, error) {
	p, err := m.path()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("comprobar %s: %w", p, err)
}

// MarkDone escribe la marca (con la fecha, solo informativa).
func (m Marker) MarkDone() error {
	p, err := m.path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("crear %s: %w", filepath.Dir(p), err)
	}
	return fsx.WriteAtomic(p, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0o600)
}

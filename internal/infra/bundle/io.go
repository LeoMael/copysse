package bundle

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
)

// IO es el app.BundleIO de copysse. El valor cero es válido.
type IO struct {
	// Version es la versión de copysse que se anota en el manifiesto.
	Version string
	// MaxBytes y MaxEntries limitan la extracción (0 = DefaultMaxBytes y
	// DefaultMaxEntries).
	MaxBytes   int64
	MaxEntries int
	// TempDir es donde Extract crea su carpeta ("" = os.TempDir()).
	TempDir string
	// Hostname y Home describen este equipo en el manifiesto (nil =
	// os.Hostname y os.UserHomeDir).
	Hostname func() string
	Home     func() (string, error)
}

var _ app.BundleIO = IO{}

func (b IO) limits() (int64, int) {
	maxBytes, maxEntries := b.MaxBytes, b.MaxEntries
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}
	return maxBytes, maxEntries
}

func (b IO) hostname() string {
	if b.Hostname != nil {
		return b.Hostname()
	}
	h, _ := os.Hostname()
	return h
}

// home es la carpeta personal tal cual ("" si no se sabe).
func (b IO) home() string {
	h, _ := b.HostHome()
	return h
}

// manifestHome es la carpeta personal como ruta física: las carpetas de
// proyecto del manifiesto también lo son, y si $HOME es un enlace (Fedora
// Atomic: /home → /var/home) la traducción en destino no casaría.
func (b IO) manifestHome() string {
	h := b.home()
	if h == "" {
		return ""
	}
	if r, err := sys.RealPath(h); err == nil {
		return r
	}
	return h
}

var _ app.LocalHost = IO{}

// HostHome es la carpeta personal de este equipo.
func (b IO) HostHome() (string, error) {
	f := b.Home
	if f == nil {
		f = os.UserHomeDir
	}
	return f()
}

// RealPath es sys.RealPath: absoluta y sin enlaces simbólicos.
func (IO) RealPath(p string) (string, error) { return sys.RealPath(p) }

var _ app.OutputChecker = IO{}

// Exists indica si ya hay algo (archivo, carpeta o enlace) en path.
func (b IO) Exists(_ context.Context, path string) (bool, error) {
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

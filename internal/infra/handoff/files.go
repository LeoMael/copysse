package handoff

import (
	"fmt"
	"io"
	"os"

	"copysse/internal/app"
)

// rename mueve una pieza a su nombre final (en la misma carpeta privada).
func rename(from, to string) error {
	if from == to {
		return nil
	}
	return os.Rename(from, to)
}

// openRegular abre un archivo normal (no un enlace ni una carpeta).
func openRegular(p string) (*os.File, error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s no es un archivo normal", p)
	}
	return os.Open(p)
}

// limitedWriter escribe en w como mucho max bytes (el resto se descarta).
type limitedWriter struct {
	w      io.Writer
	n, max int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if room := l.max - l.n; room > 0 {
		if len(p) < room {
			room = len(p)
		}
		if _, err := l.w.Write(p[:room]); err != nil {
			return 0, err
		}
		l.n += room
	}
	return len(p), nil
}

// checkWithFile: un --with-file es un archivo normal (no un enlace) de como
// mucho app.MaxWithFile.
func checkWithFile(p string) error {
	fi, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() || fi.Size() > app.MaxWithFile {
		return fmt.Errorf("%w: --with-file %s tiene que ser un archivo normal de como mucho %d MiB", app.ErrUsage, p,
			app.MaxWithFile>>20)
	}
	return nil
}

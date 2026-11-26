package sys

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SweepStale borra de dir las carpetas prefix* de este usuario en las que
// nada ha cambiado en más de maxAge: las que dejó un copysse que no pudo
// borrarlas (SIGKILL, un corte de luz), con paquetes en claro dentro. No
// sigue enlaces: un enlace con ese nombre, una carpeta de otro usuario o una
// que aún se usa (algo de dentro cambió hace poco) no se tocan. Devuelve
// cuántas borró; lo que no puede mirar o borrar lo deja.
func SweepStale(dir, prefix string, maxAge time.Duration, now time.Time) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if !ownedByMe(p) || !idleSince(p, now.Add(-maxAge)) {
			continue
		}
		if os.RemoveAll(p) == nil {
			n++
		}
	}
	return n
}

// idleSince: nada en p (sin seguir enlaces) cambió después de t.
func idleSince(p string, t time.Time) bool {
	idle := true
	err := filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if fi.ModTime().After(t) {
			idle = false
			return filepath.SkipAll
		}
		return nil
	})
	return idle && err == nil
}

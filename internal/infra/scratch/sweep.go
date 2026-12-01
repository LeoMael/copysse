package scratch

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"copysse/internal/infra/lockfile"
)

// Rule dice qué carpetas de New se pueden borrar. Se borra solo lo que consta
// que creó copysse; ante la duda, se deja.
type Rule struct {
	// Prefix es el que se le dio a New; detrás, solo las cifras de
	// os.MkdirTemp.
	Prefix string
	// MaxAge: las que llevan la marca pero no tienen candado (un disco sin
	// candados) se borran si nada cambió en este tiempo.
	MaxAge time.Duration
	// Unmarked: las que no llevan la marca (las de una versión anterior), si
	// nada cambió en este tiempo, son privadas (0700) y no tienen enlaces
	// dentro; 0 = nunca.
	Unmarked time.Duration
	// Mine dice si una ruta es de este usuario (sin seguir enlaces); nil =
	// no se mira (lo de otro no se puede ni abrir).
	Mine func(string) bool
	// Remove borra una carpeta entera (nil = os.RemoveAll).
	Remove func(string) error
}

// Sweep borra de dir las carpetas de New con alguna de esas reglas cuyo
// proceso ya no existe (Reap). Devuelve cuántas borró; lo que no puede mirar o
// borrar lo deja.
func Sweep(dir string, now time.Time, rules ...Rule) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		for _, r := range rules {
			if ok, _ := r.Reap(filepath.Join(dir, e.Name()), now); ok {
				n++
				break
			}
		}
	}
	return n
}

// Reap borra p si es una carpeta de New con esta regla y su proceso ya no
// existe: su candado está libre. Devuelve si la borró; de un enlace, de lo que
// no consta que sea de copysse o de una carpeta en uso, no.
func (r Rule) Reap(p string, now time.Time) (bool, error) {
	if !isDir(p) || !madeBy(r.Prefix, filepath.Base(p)) || r.Mine != nil && !r.Mine(p) {
		return false, nil
	}
	rm := r.Remove
	if rm == nil {
		rm = os.RemoveAll
	}
	if marked(p) {
		return r.reapMarked(p, now, rm)
	}
	if r.Unmarked <= 0 || exists(filepath.Join(p, lockName)) || !private(p) || !idleSince(p, now.Add(-r.Unmarked), false) {
		return false, nil
	}
	if err := rm(p); err != nil {
		return false, err
	}
	return true, nil
}

// reapMarked borra una con marca, si nadie tiene su candado y no hay en ella
// nada más que lo de New.
func (r Rule) reapMarked(p string, now time.Time, rm func(string) error) (bool, error) {
	if !onlyOurs(p) {
		return false, nil
	}
	lock := filepath.Join(p, lockName)
	l, err := lockfile.TryExisting(lock)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if !idleSince(p, now.Add(-r.MaxAge), true) {
			return false, nil
		}
	case err != nil:
		return false, nil // en uso, o no se puede saber
	case runtime.GOOS == "windows":
		l.Release()
		// Falla si alguien lo tiene abierto: entonces está en uso.
		if os.Remove(lock) != nil {
			return false, nil
		}
		l = nil
	}
	// Al final, os.Remove: si entre medias apareció algo más, se queda.
	if err := remove(p, l, rm, os.Remove); err != nil {
		return false, err
	}
	return true, nil
}

// madeBy: name es prefix y detrás lo que pone os.MkdirTemp (un uint32).
func madeBy(prefix, name string) bool {
	tail, ok := strings.CutPrefix(name, prefix)
	if !ok || prefix == "" {
		return false
	}
	n, err := strconv.ParseUint(tail, 10, 32)
	return err == nil && strconv.FormatUint(n, 10) == tail
}

// marked: p lleva la marca de New, hecha para p (una copia de la carpeta con
// otro nombre no es de copysse).
func marked(p string) bool {
	path := filepath.Join(p, markName)
	want := markText(filepath.Base(p))
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() || fi.Size() != int64(len(want)) {
		return false
	}
	data, err := os.ReadFile(path)
	return err == nil && string(data) == want
}

// onlyOurs: en p no hay nada que no pusiera New.
func onlyOurs(p string) bool {
	entries, err := os.ReadDir(p)
	for _, e := range entries {
		switch e.Name() {
		case lockName, markName:
		case workName:
			if !e.IsDir() {
				return false
			}
		default:
			return false
		}
	}
	return err == nil
}

// private: solo su usuario puede entrar en p (en Windows no se mira: los
// permisos no están en el modo).
func private(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && (runtime.GOOS == "windows" || fi.Mode().Perm() == 0o700)
}

// isDir: p es una carpeta (no un enlace a una).
func isDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// idleSince: nada en p (sin seguir enlaces) cambió después de t y, sin links,
// no hay ningún enlace.
func idleSince(p string, t time.Time, links bool) bool {
	idle := true
	err := filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		if fi.ModTime().After(t) || !links && !d.IsDir() && !d.Type().IsRegular() {
			idle = false
			return filepath.SkipAll
		}
		return nil
	})
	return idle && err == nil
}

// Package owned dice qué archivos de una cuenta existen de los que le tocan
// a una conversación (app.SessionPurge) y cuánto ocupan, sin seguir enlaces
// ni salir de la carpeta de la cuenta. Solo lee.
package owned

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
)

// Lister mira dentro de Base. Recuerda las carpetas que ya leyó: sirve para
// una sola orden, no se guarda.
type Lister struct {
	base string
	dirs map[string][]string
}

// New crea un Lister de la carpeta base (absoluta).
func New(base string) *Lister {
	return &Lister{base: filepath.Clean(base), dirs: map[string][]string{}}
}

// Files es lo que existe de p, sin repetir.
func (l *Lister) Files(p app.SessionPurge) (*app.OwnedFiles, error) {
	out := &app.OwnedFiles{}
	seen := map[string]bool{}
	for _, path := range p.Paths {
		if err := l.add(out, seen, path); err != nil {
			return nil, err
		}
	}
	for _, m := range p.Match {
		names, err := l.matching(out, m)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			if err := l.add(out, seen, filepath.Join(m.Dir, n)); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func (l *Lister) add(out *app.OwnedFiles, seen map[string]bool, path string) error {
	path = filepath.Clean(path)
	if seen[path] {
		return nil
	}
	seen[path] = true
	ok, err := Reachable(l.base, path)
	if err != nil {
		return err
	}
	fi, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case !ok || err == nil && !fi.IsDir() && !fi.Mode().IsRegular():
		out.Skipped = append(out.Skipped, path)
	case err != nil:
		return err
	case fi.IsDir():
		size, mod := measureTree(path, fi.ModTime())
		out.Files = append(out.Files, app.OwnedFile{Path: path, Size: size, Dir: true, Mod: mod})
	default:
		out.Files = append(out.Files, app.OwnedFile{Path: path, Size: fi.Size(), Mod: fi.ModTime()})
	}
	return nil
}

// matching son los nombres de m.Dir que encajan con m.
func (l *Lister) matching(out *app.OwnedFiles, m app.PurgeMatch) ([]string, error) {
	if m.Prefix == "" || strings.ContainsAny(m.Prefix+m.Suffix, `/\`) {
		return nil, fmt.Errorf("nombre no válido en %s", m.Dir)
	}
	names, err := l.names(out, m.Dir)
	var got []string
	for _, n := range names {
		if len(n) >= len(m.Prefix)+len(m.Suffix) && strings.HasPrefix(n, m.Prefix) && strings.HasSuffix(n, m.Suffix) {
			got = append(got, n)
		}
	}
	return got, err
}

// names son los archivos (no las carpetas) de dir.
func (l *Lister) names(out *app.OwnedFiles, dir string) ([]string, error) {
	if names, ok := l.dirs[dir]; ok {
		return names, nil
	}
	if ok, err := Reachable(l.base, filepath.Join(dir, "x")); err != nil {
		return nil, err
	} else if !ok {
		out.Skipped, l.dirs[dir] = append(out.Skipped, dir), nil
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	l.dirs[dir] = names
	return names, nil
}

// Reachable dice si a path, que tiene que estar dentro de base (si no, es un
// error), se llega solo por carpetas de verdad. Lo que falta no es un enlace.
func Reachable(base, path string) (bool, error) {
	rel, err := filepath.Rel(base, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return false, fmt.Errorf("%s está fuera de la carpeta de la cuenta (%s)", path, base)
	}
	for dir := filepath.Dir(path); dir != base && len(dir) > len(base); dir = filepath.Dir(dir) {
		fi, err := os.Lstat(dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		if err == nil && !fi.IsDir() {
			return false, nil
		}
	}
	return true, nil
}

// measureTree es lo que ocupan los archivos normales bajo dir y la fecha más
// reciente (mod, la de dir, o la de algo de dentro); lo que no se puede
// medir no suma.
func measureTree(dir string, mod time.Time) (int64, time.Time) {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			n += fi.Size()
		}
		if fi.ModTime().After(mod) {
			mod = fi.ModTime()
		}
		return nil
	})
	return n, mod
}

package trash

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

// readEntry lee el manifiesto de la entrada dir y mira cómo está lo suyo.
func readEntry(dir string) (*domain.TrashEntry, error) {
	e, err := readManifest(dir)
	if err != nil {
		return nil, err
	}
	e.Check = newMover(Store{}, dir, *e).check()
	return e, nil
}

// readManifest lee y valida el manifiesto de la entrada dir (también el de
// una a medio mover).
func readManifest(dir string) (*domain.TrashEntry, error) {
	p := filepath.Join(dir, manifestName)
	bad := fmt.Errorf("%s está dañado o es de otra versión de copysse", p)
	fi, err := os.Lstat(p)
	if err != nil {
		return nil, fmt.Errorf("papelera: %w", err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxManifest {
		return nil, bad
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("papelera: %w", err)
	}
	var e domain.TrashEntry
	if json.Unmarshal(data, &e) != nil || !validManifest(e, strings.TrimPrefix(filepath.Base(dir), moving)) {
		return nil, bad
	}
	e.Stamp = fi.ModTime()
	return &e, nil
}

// validManifest: de esta versión, de la entrada id y sin rutas que se salgan.
func validManifest(e domain.TrashEntry, id string) bool {
	if e.Format != domain.TrashFormat || e.ID != id || !filepath.IsAbs(e.Base) || len(e.Files) == 0 {
		return false
	}
	for _, rel := range relPaths(e) {
		if !filepath.IsLocal(filepath.FromSlash(rel)) || rel == "." {
			return false
		}
	}
	return true
}

func relPaths(e domain.TrashEntry) []string {
	var out []string
	for _, f := range e.Files {
		out = append(out, f.Path)
	}
	for _, l := range e.Lines {
		out = append(out, l.Path)
	}
	return out
}

// writeManifest no escribe uno que luego no se podría leer.
func writeManifest(dir string, e domain.TrashEntry) error {
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	if len(data) >= maxManifest {
		return errors.New("lo que habría que apuntar en la papelera es demasiado grande")
	}
	return fsx.WriteAtomic(filepath.Join(dir, manifestName), append(data, '\n'), 0o600)
}

// check compara lo que dice el manifiesto con lo que hay.
func (m *mover) check() domain.TrashCheck {
	var out domain.TrashCheck
	for _, f := range m.e.Files {
		stored, live := there(m.stored(f)), there(m.live(f))
		switch {
		case stored && live:
			out.Conflicts = append(out.Conflicts, f.Path)
		case live:
			out.InPlace = append(out.InPlace, f.Path)
		case !stored:
			out.Missing = append(out.Missing, f.Path)
		}
	}
	return out
}

// there dice si en p hay algo (o no se puede saber).
func there(p string) bool {
	_, err := os.Lstat(p)
	return !errors.Is(err, fs.ErrNotExist)
}

package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Put (app.TrashStore): mide, anota el manifiesto, comprueba, mueve, vuelve
// a comprobar y quita las líneas de los registros compartidos. Si algo falla
// lo devuelve todo a su sitio y la entrada desaparece; si no se puede
// devolver, la entrada se queda (restaurarla lo arregla).
func (s Store) Put(ctx context.Context, p app.TrashPut) (*domain.TrashEntry, error) {
	e, err := s.describe(ctx, p)
	if err != nil {
		return nil, err
	}
	dir, err := s.create(*e)
	if err != nil {
		return nil, err
	}
	m := &mover{s: s, dir: dir, base: e.Base}
	if err := s.move(context.WithoutCancel(ctx), m, e, p); err != nil {
		return nil, errors.Join(err, m.rollback(*e))
	}
	return e, nil
}

// rollback lo devuelve todo y borra la entrada; si algo queda en ella (no se
// pudo devolver, o es la copia de algo que no se terminó de mover), se deja.
func (m *mover) rollback(e domain.TrashEntry) error {
	err := errors.Join(m.undo(), putLines(e))
	if err == nil && !holdsFiles(filepath.Join(m.dir, filesName)) {
		return os.RemoveAll(m.dir)
	}
	return errors.Join(err, fmt.Errorf("no se pudo deshacer todo: revisa la papelera (%s)", m.dir))
}

// holdsFiles dice si bajo dir queda algo que no sea una carpeta (o no se sabe).
func holdsFiles(dir string) bool {
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			return fs.ErrExist
		}
		return err
	})
	return err != nil && !errors.Is(err, fs.ErrNotExist)
}

// describe completa el manifiesto con lo que existe.
func (s Store) describe(ctx context.Context, p app.TrashPut) (*domain.TrashEntry, error) {
	e := p.Entry
	e.Format, e.Base = domain.TrashFormat, filepath.Clean(e.Base)
	if !filepath.IsAbs(e.Base) {
		return nil, fmt.Errorf("carpeta de cuenta no válida: %q", e.Base)
	}
	found, err := s.Measure(ctx, e.Base, p.Files.Owned)
	if err != nil {
		return nil, err
	}
	log := filepath.Clean(p.Files.Log)
	if !slices.ContainsFunc(found.Files, func(f app.OwnedFile) bool { return f.Path == log && !f.Dir }) {
		return nil, fmt.Errorf("%s no se puede mover: no existe, no es un archivo normal o está tras un enlace", log)
	}
	for _, f := range found.Files {
		rel, err := filepath.Rel(e.Base, f.Path)
		if err != nil {
			return nil, err
		}
		tf := domain.TrashFile{Path: filepath.ToSlash(rel), Size: f.Size, Dir: f.Dir}
		if f.Path == log {
			e.Files = append([]domain.TrashFile{tf}, e.Files...) // el registro, el primero
		} else {
			e.Files = append(e.Files, tf)
		}
	}
	e.Size = found.Size()
	return &e, nil
}

// create crea la carpeta de la entrada (nueva) con su manifiesto.
func (s Store) create(e domain.TrashEntry) (string, error) {
	dir, err := s.entryDir(e.ID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return "", fmt.Errorf("crear la papelera: %w", err)
	}
	if err := realDir(filepath.Dir(dir)); err != nil {
		return "", err
	}
	if err := os.Chmod(filepath.Dir(dir), 0o700); err != nil {
		return "", fmt.Errorf("permisos de la papelera: %w", err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", fmt.Errorf("crear la papelera: %w", err)
	}
	if err := writeManifest(dir, e); err != nil {
		return "", errors.Join(err, os.RemoveAll(dir))
	}
	return dir, nil
}

func (s Store) move(ctx context.Context, m *mover, e *domain.TrashEntry, p app.TrashPut) error {
	if err := p.Check(ctx); err != nil {
		return err
	}
	for _, f := range e.Files {
		if err := m.out(f); err != nil {
			return fmt.Errorf("mover a la papelera: %w", err)
		}
	}
	if err := p.Check(ctx); err != nil {
		return err
	}
	return dropLines(m.dir, e, p.Files.Owned.Lines)
}

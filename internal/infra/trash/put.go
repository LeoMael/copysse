package trash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Put (app.TrashStore): de cada una comprueba, mide, anota el manifiesto,
// mueve, vuelve a comprobar y quita las líneas de los registros compartidos.
// Si algo falla lo devuelve todo a su sitio y las entradas desaparecen; lo
// que no se puede devolver se queda en la papelera, a la vista.
func (s Store) Put(ctx context.Context, ps ...app.TrashPut) ([]domain.TrashEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	l, err := s.lock(ctx, s.wait())
	if err != nil {
		return nil, err
	}
	defer l.Release()
	var batch []*mover
	for _, p := range ps {
		m, err := s.putOne(ctx, p)
		if m != nil {
			batch = append(batch, m)
		}
		if err != nil {
			return nil, errors.Join(err, rollbackAll(batch))
		}
	}
	for _, m := range batch {
		if err := m.publish(); err != nil {
			return nil, errors.Join(err, rollbackAll(batch))
		}
	}
	out := make([]domain.TrashEntry, len(batch))
	for i, m := range batch {
		out[i] = m.e
	}
	return out, nil
}

// putOne mueve p a una entrada oculta. Devuelve el mover si llegó a crearla.
func (s Store) putOne(ctx context.Context, p app.TrashPut) (*mover, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := p.Check(ctx); err != nil {
		return nil, err
	}
	e, err := s.describe(ctx, p)
	if err != nil {
		return nil, err
	}
	dir, err := s.create(*e)
	if err != nil {
		return nil, err
	}
	m := newMover(s, dir, *e)
	return m, m.move(context.WithoutCancel(ctx), p)
}

func (m *mover) move(ctx context.Context, p app.TrashPut) error {
	for _, f := range m.e.Files {
		if err := m.out(f); err != nil {
			return fmt.Errorf("mover a la papelera: %w", err)
		}
	}
	if err := p.Check(ctx); err != nil {
		return err
	}
	if c := m.check(); len(c.Conflicts)+len(c.InPlace) > 0 {
		return app.ErrChatTouched // el agente volvió a crear algo
	}
	return dropLines(m.dir, &m.e, p.Files.Owned.Lines)
}

func rollbackAll(batch []*mover) error {
	var errs []error
	for _, m := range slices.Backward(batch) {
		errs = append(errs, m.rollback())
	}
	return errors.Join(errs...)
}

// rollback lo devuelve todo y borra la entrada; si algo queda en ella (no se
// pudo devolver, o en su sitio hay otra cosa), se queda a la vista.
func (m *mover) rollback() error {
	m.dropParts()
	p, err := m.plan(keep)
	err = errors.Join(err, p.apply(), p.finish(), putLines(m.e))
	if err == nil && !holdsFiles(filepath.Join(m.dir, filesName)) {
		return os.RemoveAll(m.dir)
	}
	return errors.Join(err, m.publish(), fmt.Errorf("%w: lo que falta está en la papelera (%s)", app.ErrTrashLeft, m.e.ID))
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
	if p.Seen != nil && !p.Seen.Same(*found) {
		return nil, app.ErrChatTouched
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

// create crea la carpeta de la entrada (nueva y oculta) con su manifiesto.
func (s Store) create(e domain.TrashEntry) (string, error) {
	dir, err := s.entryDir(e.ID)
	if err != nil {
		return "", err
	}
	root := filepath.Dir(dir)
	if there(dir) {
		return "", fmt.Errorf("%s ya está en la papelera", e.ID)
	}
	dir = filepath.Join(root, moving+e.ID)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", fmt.Errorf("crear la papelera: %w", err)
	}
	if err := realDir(root); err != nil {
		return "", err
	}
	if err := os.Chmod(root, 0o700); err != nil {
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

package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/fsplan"
)

// committer ejecuta las fases de respaldo e instalación y sabe deshacerlas.
type committer struct {
	mv      Mover
	res     *fsplan.Result
	items   []*item
	created []string // carpetas creadas al instalar (de fuera hacia dentro)
}

// backupAll respalda todos los destinos existentes que van a cambiar: los
// mueve (o, con AppendMissingLines, los copia) a BackupRoot.
func (c *committer) backupAll(root string) error {
	for _, it := range c.items {
		if it.decision != dWrite || !it.exists {
			continue
		}
		if err := c.ensureBackupDir(root); err != nil {
			return err
		}
		if err := c.backup(it); err != nil {
			return fmt.Errorf("no pude respaldar %s: %w", it.dst, err)
		}
	}
	return nil
}

func (c *committer) ensureBackupDir(root string) error {
	if c.res.BackupDir != "" {
		return nil
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return fmt.Errorf("no pude crear la carpeta de respaldo %s: %w", root, err)
	}
	c.res.BackupDir = root
	return nil
}

func (c *committer) backup(it *item) error {
	rel := backupRel(it.dst)
	if it.kind != kindAppend {
		p, err := c.mv.MoveAside(it.dst, c.res.BackupDir, rel)
		if err != nil {
			return err
		}
		it.backup = p
		c.res.MovedToBackup = append(c.res.MovedToBackup, it.dst)
		return nil
	}
	p := filepath.Join(c.res.BackupDir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if err := copyFile(it.dst, p, 0o600); err != nil {
		return err
	}
	it.backup, it.copied = p, true
	c.res.CopiedToBackup = append(c.res.CopiedToBackup, it.dst)
	return nil
}

// backupRel convierte una ruta absoluta en relativa dentro del respaldo,
// conservando la unidad en Windows (C:\a\b → C\a\b).
func backupRel(p string) string {
	vol := filepath.VolumeName(p)
	clean := strings.Map(func(r rune) rune {
		if r == ':' || r == '\\' || r == '/' {
			return '_'
		}
		return r
	}, strings.Trim(vol, `\/`))
	clean = strings.TrimSuffix(clean, "_")
	rest := strings.TrimLeft(p[len(vol):], `\/`)
	return filepath.Join(clean, rest)
}

// commitAll instala lo preparado. Si algo falla, deshace todo.
func (c *committer) commitAll() error {
	for _, it := range c.items {
		if it.decision != dWrite || it.kind == kindMove {
			continue
		}
		if err := c.commit(it); err != nil {
			return errors.Join(err, c.rollback())
		}
		c.res.Written = append(c.res.Written, it.dst)
	}
	return nil
}

func (c *committer) commit(it *item) error {
	dirs, err := mkdirAllTracked(filepath.Dir(it.dst), it.dirPerm)
	c.created = append(c.created, dirs...)
	if err != nil {
		return fmt.Errorf("no pude crear la carpeta de %s: %w", it.dst, err)
	}
	if !it.copied {
		if _, err := os.Lstat(it.dst); err == nil {
			return fmt.Errorf("%s apareció mientras se instalaba: %w", it.dst, fsplan.ErrExists)
		}
	}
	if err := c.mv.renameRetry(it.staged, it.dst); err != nil {
		return fmt.Errorf("no pude instalar %s: %w", it.dst, err)
	}
	it.committed = true
	return nil
}

// rollback deshace la instalación: quita lo instalado, devuelve los
// originales desde el respaldo y borra las carpetas creadas (si quedaron
// vacías). Deja en Result solo lo que no pudo deshacer.
func (c *committer) rollback() error {
	var errs []error
	for i := len(c.items) - 1; i >= 0; i-- {
		if err := c.undo(c.items[i]); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(c.created) - 1; i >= 0; i-- {
		_ = os.Remove(c.created[i])
	}
	c.res.Written = pathsWhere(c.items, func(it *item) bool { return it.committed })
	c.res.MovedToBackup = pathsWhere(c.items, func(it *item) bool { return it.backup != "" && !it.copied })
	c.res.RolledBack = true
	if len(errs) > 0 {
		return fmt.Errorf("no se pudo deshacer todo (revisa %s): %w", c.res.BackupDir, errors.Join(errs...))
	}
	return nil
}

func (c *committer) undo(it *item) error {
	if it.committed && !it.copied {
		if err := os.RemoveAll(it.dst); err != nil {
			return fmt.Errorf("no pude quitar %s: %w", it.dst, err)
		}
		it.committed = false
	}
	if it.copied {
		if it.committed {
			if err := c.restoreCopy(it.backup, it.dst, it.perm); err != nil {
				return err
			}
			it.committed = false
		}
		return nil
	}
	if it.backup != "" {
		if err := c.mv.move(it.backup, it.dst); err != nil {
			return fmt.Errorf("no pude devolver %s desde el respaldo: %w", it.dst, err)
		}
		it.backup = ""
	}
	return nil
}

func (c *committer) restoreCopy(backup, dst string, perm fs.FileMode) error {
	data, err := os.ReadFile(backup)
	if err != nil {
		return fmt.Errorf("no pude leer el respaldo de %s: %w", dst, err)
	}
	return c.mv.WriteAtomicHook(dst, data, perm, nil)
}

func pathsWhere(items []*item, keep func(*item) bool) []string {
	var out []string
	for _, it := range items {
		if keep(it) {
			out = append(out, it.dst)
		}
	}
	return out
}

// mkdirAllTracked es os.MkdirAll que devuelve las carpetas que creó (de la
// más externa a la más interna), para poder deshacerlo.
func mkdirAllTracked(dir string, perm fs.FileMode) ([]string, error) {
	var missing []string
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(d); err == nil {
			break
		}
		missing = append(missing, d)
		if filepath.Dir(d) == d {
			break
		}
	}
	var created []string
	for i := len(missing) - 1; i >= 0; i-- {
		if err := os.Mkdir(missing[i], perm|0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return created, err
		}
		created = append(created, missing[i])
	}
	return created, nil
}

// touchAll pone now como fecha de acceso y modificación a todo lo escrito.
// Los fallos no son fatales: se informan como avisos.
func touchAll(items []*item, now time.Time, res *fsplan.Result) {
	for _, it := range items {
		if !it.committed {
			continue
		}
		err := filepath.WalkDir(it.dst, func(p string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			return os.Chtimes(p, now, now)
		})
		if err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("no pude actualizar la fecha de %s: %v", it.dst, err))
		}
	}
}

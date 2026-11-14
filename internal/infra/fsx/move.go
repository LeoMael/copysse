package fsx

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/fsplan"
)

// Mover hace los renombrados y movimientos de fsx. Sus campos permiten
// inyectar fallos en las pruebas (EXDEV, bloqueos de Windows, disco lleno);
// un campo nil o vacío usa el valor por defecto, así que el valor cero de
// Mover es el comportamiento real. No hay estado global: cada Applier lleva
// su Mover.
type Mover struct {
	// Rename renombra src a dst (nil = os.Rename).
	Rename func(src, dst string) error
	// IsTransient decide si un error de Rename merece reintento (nil = en
	// Unix nunca; en Windows, ante bloqueos pasajeros).
	IsTransient func(error) bool
	// RetryDelays son las esperas entre reintentos (nil = DefaultRetryDelays;
	// un slice vacío no nil = sin reintentos).
	RetryDelays []time.Duration
	// Sleep espera entre reintentos (nil = time.Sleep).
	Sleep func(time.Duration)
}

// DefaultRetryDelays devuelve las esperas por defecto entre reintentos de
// rename (una copia nueva en cada llamada).
func DefaultRetryDelays() []time.Duration {
	return []time.Duration{
		10 * time.Millisecond, 30 * time.Millisecond, 100 * time.Millisecond,
		300 * time.Millisecond, time.Second,
	}
}

// NewMover devuelve el Mover real con todos los campos rellenos.
func NewMover() Mover { return Mover{}.withDefaults() }

// withDefaults rellena los campos vacíos con los valores reales.
func (m Mover) withDefaults() Mover {
	if m.Rename == nil {
		m.Rename = os.Rename
	}
	if m.IsTransient == nil {
		m.IsTransient = isTransientRename
	}
	if m.RetryDelays == nil {
		m.RetryDelays = DefaultRetryDelays()
	}
	if m.Sleep == nil {
		m.Sleep = time.Sleep
	}
	return m
}

// renameRetry renombra y, si el error es pasajero (Windows), reintenta.
func (m Mover) renameRetry(src, dst string) error {
	m = m.withDefaults()
	err := m.Rename(src, dst)
	for _, d := range m.RetryDelays {
		if err == nil || !m.IsTransient(err) {
			break
		}
		m.Sleep(d)
		err = m.Rename(src, dst)
	}
	return err
}

// MoveAside es Mover{}.MoveAside (el Mover real).
func MoveAside(src, backupDir, rel string) (string, error) {
	return Mover{}.MoveAside(src, backupDir, rel)
}

// MoveAside mueve src a backupDir/rel (rel relativa y sin "..") y devuelve la
// ruta nueva. Si el rename falla por ser otro sistema de archivos (EXDEV en
// Unix, ERROR_NOT_SAME_DEVICE en Windows), copia el árbol y borra el
// original; si la copia falla, el original queda intacto. Nunca pisa un
// respaldo existente.
func (m Mover) MoveAside(src, backupDir, rel string) (string, error) {
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("ruta de respaldo no válida: %q", rel)
	}
	dst := filepath.Join(backupDir, rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return "", fmt.Errorf("no pude crear la carpeta de respaldo: %w", err)
	}
	if _, err := os.Lstat(dst); err == nil {
		return "", fmt.Errorf("el respaldo %s ya existe: %w", dst, fsplan.ErrExists)
	}
	if err := m.move(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// move renombra src a dst con la reserva copiar+borrar entre sistemas de
// archivos distintos.
func (m Mover) move(src, dst string) error {
	err := m.renameRetry(src, dst)
	if err == nil {
		return nil
	}
	if !isCrossDevice(err) {
		return fmt.Errorf("no pude mover %s a %s: %w", src, dst, err)
	}
	if cerr := copyTree(src, dst); cerr != nil {
		if rerr := os.RemoveAll(dst); rerr != nil {
			cerr = errors.Join(cerr, fmt.Errorf("y no pude borrar la copia a medias %s: %w", dst, rerr))
		}
		return fmt.Errorf("no pude mover %s (%v) ni copiarlo: %w", src, err, cerr)
	}
	if rerr := os.RemoveAll(src); rerr != nil {
		return fmt.Errorf("copié %s a %s pero no pude borrar el original: %w", src, dst, rerr)
	}
	return nil
}

// copyTree copia src (archivo, enlace o carpeta) en dst conservando permisos.
// Los enlaces simbólicos se copian como enlaces; si el sistema no deja
// crearlos (Windows sin privilegios), se copia el archivo al que apuntan.
// Sockets y FIFOs se ignoran.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		case d.Type()&fs.ModeSymlink != 0:
			return copySymlink(p, target)
		case d.Type().IsRegular():
			return copyFile(p, target, info.Mode().Perm())
		}
		return nil
	})
}

func copySymlink(p, target string) error {
	link, err := os.Readlink(p)
	if err != nil {
		return err
	}
	if err := os.Symlink(link, target); err == nil {
		return nil
	}
	fi, err := os.Stat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("no pude copiar el enlace simbólico %s", p)
	}
	return copyFile(p, target, fi.Mode().Perm())
}

// copyFile copia src en dst (nuevo: O_EXCL) y fija perm al terminar.
func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return setPerm(dst, perm|0o600)
}

// errIsNotExist es errors.Is(err, fs.ErrNotExist).
func errIsNotExist(err error) bool { return errors.Is(err, fs.ErrNotExist) }

package accountsrepo

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/sys"
)

// Homes crea, comprueba y archiva carpetas de cuenta (app.HomeStore).
type Homes struct {
	// NewBackupDir crea la carpeta de respaldo de Archive; nil = sys.NewBackupDir.
	NewBackupDir func() (string, error)
}

var _ app.HomeStore = Homes{}

// Exists indica si hay algo (carpeta, archivo o enlace) en dir.
func (Homes) Exists(_ context.Context, dir string) (bool, error) {
	_, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Create crea dir con permisos 0700 (y sus carpetas padre que falten, 0700).
// Falla si dir ya existe: nunca reutiliza una carpeta ajena.
func (Homes) Create(ctx context.Context, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if dir == "" || !filepath.IsAbs(dir) {
		return fmt.Errorf("la carpeta de la cuenta no es una ruta absoluta: %q", dir)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	return os.Mkdir(dir, 0o700)
}

// Archive mueve dir a una carpeta de respaldo nueva de copysse (nunca la
// borra; si el respaldo está en otro sistema de archivos se copia y luego se
// borra el original). Si eso falla, la renombra en su sitio a
// <dir>.removed-<fecha>. Devuelve la ruta nueva.
func (h Homes) Archive(ctx context.Context, dir string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	newDir := h.NewBackupDir
	if newDir == nil {
		newDir = sys.NewBackupDir
	}
	bk, err := newDir()
	if err == nil {
		var dst string
		if dst, err = fsx.MoveAside(dir, bk, filepath.Base(dir)); err == nil {
			return dst, nil
		}
		_ = os.Remove(bk) // solo si quedó vacía
	}
	dst := dir + ".removed-" + time.Now().Format("20060102-150405")
	if err2 := os.Rename(dir, dst); err2 != nil {
		return "", fmt.Errorf("no pude mover %s: %v; %v", dir, err, err2)
	}
	return dst, nil
}

// Discard deshace un Create que falló a medias: si en dir no quedó ningún
// archivo (solo carpetas vacías) la borra; si quedó alguno, la archiva como
// Archive. Devuelve el respaldo ("" si se borró).
func (h Homes) Discard(ctx context.Context, dir string) (string, error) {
	if dir == "" || !filepath.IsAbs(dir) {
		return "", fmt.Errorf("la carpeta de la cuenta no es una ruta absoluta: %q", dir)
	}
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if onlyDirs(dir) {
		return "", os.RemoveAll(dir)
	}
	return h.Archive(ctx, dir)
}

// onlyDirs indica si bajo dir no hay más que carpetas (sin archivos,
// enlaces ni nada que no se pueda leer).
func onlyDirs(dir string) bool {
	clean := true
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			clean = false
			return filepath.SkipAll
		}
		return nil
	})
	return err == nil && clean
}

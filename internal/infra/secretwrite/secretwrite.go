// Package secretwrite es el único escritor de archivos de secretos de
// copysse (credenciales, auth.json, tokens, el registro de cuentas, los
// respaldos de secretos): respaldo exclusivo del contenido anterior y
// escritura atómica, ambos con permisos 0600 y el FileHook inyectado (en
// Windows, la ACL solo para el usuario). infra/secret delega aquí sus
// funciones de archivo.
package secretwrite

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/infra/fsx"
)

// secretPerm son los permisos de todo archivo de secretos.
const secretPerm = 0o600

// ErrNoBackupDir indica que el Writer no tiene con qué crear la carpeta de
// respaldo (falta inyectar Backup).
var ErrNoBackupDir = errors.New("falta la carpeta de respaldo de secretos (secretwrite.Writer.Backup)")

// Writer escribe secretos. Se construye en cmd/copysse/wire.go y se inyecta
// en los adaptadores.
type Writer struct {
	// Backup crea una carpeta de respaldo nueva y devuelve su ruta.
	Backup func() (string, error)
	// Hook prepara cada archivo recién creado antes de escribirlo (p. ej. la
	// ACL en Windows); nil = solo permisos 0600.
	Hook fsx.FileHook
	// DirHook restringe la carpeta de un secreto en WritePrivate (0700 o, en
	// Windows, la ACL solo para el usuario); nil = no se toca.
	DirHook func(dir string) error
}

// Replace sustituye path por data de forma atómica (temporal en la misma
// carpeta, 0600 + Hook, rename) sin respaldar lo anterior. Crea la carpeta
// (0700) si falta, pero no cambia los permisos de una que ya existe (p. ej.
// ~/.claude).
func (w Writer) Replace(path string, data []byte) error {
	return fsx.WriteAtomicHook(path, data, secretPerm, w.Hook)
}

// WritePrivate es Replace en una carpeta privada de copysse: la crea con
// 0700 y, si ya existía, la vuelve a restringir con DirHook.
func (w Writer) WritePrivate(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("crear la carpeta %s: %w", dir, err)
	}
	if w.DirHook != nil {
		if err := w.DirHook(dir); err != nil {
			return fmt.Errorf("restringir la carpeta %s: %w", dir, err)
		}
	}
	return w.Replace(path, data)
}

// ReplaceWithBackup sustituye path por data (escritura atómica, 0600 +
// Hook). Si path ya existía, antes copia su contenido a una carpeta de
// respaldo nueva (O_EXCL, 0600 + Hook) y devuelve la ruta de esa copia; si
// el respaldo falla, no toca path. Crea la carpeta de path (0700) si falta,
// pero no cambia los permisos de una que ya existe.
func (w Writer) ReplaceWithBackup(path string, data []byte) (backupPath string, err error) {
	old, err := os.ReadFile(path)
	switch {
	case err == nil:
		backupPath, err = w.BackupData(BackupName(path), old)
		if err != nil {
			return "", fmt.Errorf("respaldar %s: %w", path, err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return "", fmt.Errorf("leer el contenido actual de %s: %w", path, err)
	}
	if err := w.Replace(path, data); err != nil {
		return backupPath, err
	}
	return backupPath, nil
}

// WriteNew crea path con data (O_EXCL, 0600 + Hook): falla si ya existe, así
// que nunca pisa nada ni sigue un enlace simbólico.
func (w Writer) WriteNew(path string, data []byte) error {
	return fsx.WriteExclusiveHook(path, data, secretPerm, w.Hook)
}

// BackupData guarda data como name en una carpeta de respaldo nueva (O_EXCL,
// 0600 + Hook) y devuelve su ruta. Sirve para secretos que no están en un
// archivo (p. ej. una entrada del Llavero o un token).
func (w Writer) BackupData(name string, data []byte) (string, error) {
	if w.Backup == nil {
		return "", ErrNoBackupDir
	}
	dir, err := w.Backup()
	if err != nil {
		return "", fmt.Errorf("crear la carpeta de respaldo: %w", err)
	}
	safe := SafeName(name)
	if safe == "" {
		safe = "secreto"
	}
	p := filepath.Join(dir, safe)
	if err := w.WriteNew(p, data); err != nil {
		return "", err
	}
	return p, nil
}

// BackupName es el nombre del respaldo de path: su carpeta y su nombre, sin
// separadores ni punto inicial (~/.codex-x/auth.json → codex-x-auth.json).
func BackupName(path string) string {
	dir := SafeName(filepath.Base(filepath.Dir(filepath.Clean(path))))
	base := SafeName(filepath.Base(path))
	if dir == "" {
		return base
	}
	return dir + "-" + base
}

// SafeName deja s apto como nombre de archivo: sin separadores, dos puntos
// ni punto inicial.
func SafeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' {
			return '-'
		}
		return r
	}, s)
	return strings.TrimLeft(s, ".")
}

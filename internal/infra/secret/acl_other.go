//go:build !windows

package secret

import "os"

// restrictOpenFile deja el archivo recién creado con permisos 0600 y devuelve
// el mismo descriptor.
func restrictOpenFile(f *os.File) (*os.File, error) {
	return f, f.Chmod(0o600)
}

// restrictDir deja la carpeta con permisos 0700 (la corrige si era más
// abierta).
func restrictDir(dir string) error {
	return os.Chmod(dir, 0o700)
}

// OnlyCurrentUser indica si solo el dueño puede acceder a path (sin permisos
// para el grupo ni para otros).
func OnlyCurrentUser(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return fi.Mode().Perm()&0o077 == 0, nil
}

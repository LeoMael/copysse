package fsx

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// FileHook prepara un archivo recién creado antes de escribir en él (p. ej.
// restringir su ACL). Puede devolver otro *os.File si necesita reabrirlo.
type FileHook func(f *os.File) (*os.File, error)

// WriteAtomic escribe data en path sin que nadie vea nunca un archivo a
// medias: temporal en la misma carpeta, fsync, permisos y rename (con
// reintentos en Windows). Crea la carpeta (0700) si no existe. perm 0 = 0600.
func WriteAtomic(path string, data []byte, perm fs.FileMode) error {
	return Mover{}.WriteAtomicHook(path, data, perm, nil)
}

// WriteAtomicHook es WriteAtomic llamando a hook sobre el temporal antes de
// escribir el contenido.
func WriteAtomicHook(path string, data []byte, perm fs.FileMode, hook FileHook) error {
	return Mover{}.WriteAtomicHook(path, data, perm, hook)
}

// WriteAtomicHook es el WriteAtomicHook del paquete con los renombrados de m.
func (m Mover) WriteAtomicHook(path string, data []byte, perm fs.FileMode, hook FileHook) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("no pude crear la carpeta %s: %w", dir, err)
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("no pude crear un temporal junto a %s: %w", path, err)
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if f, err = runHook(f, hook); err != nil {
		return err
	}
	if err = writeSyncClose(f, data); err != nil {
		return fmt.Errorf("no pude escribir %s: %w", path, err)
	}
	if err = setPerm(tmp, defaultPerm(perm, 0o600)); err != nil {
		return err
	}
	if err = m.renameRetry(tmp, path); err != nil {
		return fmt.Errorf("no pude reemplazar %s: %w", path, err)
	}
	syncDir(dir)
	return nil
}

// WriteExclusive crea path con data y falla si ya existe (O_EXCL: nunca pisa
// nada ni sigue un enlace simbólico). Si algo falla, borra lo creado.
// perm 0 = 0600.
func WriteExclusive(path string, data []byte, perm fs.FileMode) error {
	return WriteExclusiveHook(path, data, perm, nil)
}

// WriteExclusiveHook es WriteExclusive llamando a hook sobre el archivo
// recién creado antes de escribir el contenido.
func WriteExclusiveHook(path string, data []byte, perm fs.FileMode, hook FileHook) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("no pude crear %s: %w", path, err)
	}
	defer func() {
		if err != nil {
			_ = f.Close()
			_ = os.Remove(path)
		}
	}()
	if f, err = runHook(f, hook); err != nil {
		return err
	}
	if err = writeSyncClose(f, data); err != nil {
		return fmt.Errorf("no pude escribir %s: %w", path, err)
	}
	return setPerm(path, defaultPerm(perm, 0o600))
}

func runHook(f *os.File, hook FileHook) (*os.File, error) {
	if hook == nil {
		return f, nil
	}
	nf, err := hook(f)
	if err != nil {
		return f, fmt.Errorf("no pude preparar %s: %w", f.Name(), err)
	}
	return nf, nil
}

func writeSyncClose(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return f.Close()
}

func defaultPerm(p, def fs.FileMode) fs.FileMode {
	if p == 0 {
		return def
	}
	return p.Perm()
}

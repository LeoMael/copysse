package shell

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/infra/fsx"
	"copysse/internal/infra/sys"
)

// prepareTarget deja lista la escritura de p.Target y devuelve sus permisos:
// si existe, guarda un respaldo (O_EXCL: nunca pisa uno ni sigue un enlace)
// en una carpeta de respaldo nueva; si no, crea su carpeta (el perfil de
// PowerShell suele no tenerla).
func prepareTarget(p *RCPlan, res *RCResult) (fs.FileMode, error) {
	if !p.Exists {
		dir := filepath.Dir(p.Target)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, fmt.Errorf("crear %s: %w", dir, err)
		}
		return 0o644, nil
	}
	fi, err := os.Stat(p.Target)
	if err != nil {
		return 0, err
	}
	mode := fi.Mode().Perm()
	bk, err := sys.NewBackupDir()
	if err != nil {
		return 0, fmt.Errorf("no se pudo crear la carpeta de respaldo: %w", err)
	}
	bkFile := filepath.Join(bk, filepath.Base(p.RC))
	if err := fsx.WriteExclusive(bkFile, p.old, mode); err != nil {
		return 0, fmt.Errorf("no se pudo crear el respaldo: %w", err)
	}
	res.Backup = bkFile
	return mode, nil
}

// writeKeepDir escribe de forma atómica sin cambiar los permisos de la
// carpeta (el archivo de arranque vive en $HOME): temporal en la misma
// carpeta con los permisos finales, fsync y rename.
func writeKeepDir(path string, data []byte, mode fs.FileMode) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".copysse-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(tmp)
		}
	}()
	if err = f.Chmod(mode); err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

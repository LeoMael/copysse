package extstore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/fsx"
)

// moveBack mueve data de la entrada dir a dst, donde no puede haber nada, y
// quita la entrada (que ya no tiene contenido).
func (t Trash) moveBack(dir, dst string) error {
	if there(dst) {
		return exists(dst)
	}
	dropPartsFor(dir, dst)
	if err := t.dataBack(dir, dst); err != nil {
		return err
	}
	_ = dropEmpty(dir) // ya volvió; si quedara algo que no es suyo, no se borra
	return nil
}

// dataBack mueve el contenido de la entrada dir a dst.
func (t Trash) dataBack(dir, dst string) error {
	src := filepath.Join(dir, dataName)
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	mv := t.Mover
	mv.Part = partPrefix(dir)
	if fi.IsDir() {
		_, err = mv.MoveAside(src, filepath.Dir(dst), filepath.Base(dst)) // una carpeta nunca pisa otra con contenido
	} else {
		err = fileBack(mv, src, dst, fi)
	}
	return err
}

// partPrefix es el principio del nombre de las copias a medias de la entrada
// dir (visible o a medio mover).
func partPrefix(dir string) string {
	return fsx.DefaultPart + strings.TrimPrefix(filepath.Base(dir), moving) + "-"
}

// dropPartsFor borra las copias a medias que dejó junto a dst una vuelta entre
// discos que murió; su original sigue entero. Las versiones anteriores las
// marcaban también con .new-.
func dropPartsFor(dir, dst string) {
	dropPartsOf(filepath.Dir(dst), partPrefix(dir))
	id := strings.TrimPrefix(filepath.Base(dir), moving)
	dropPartsOf(filepath.Dir(dst), fsx.DefaultPart+moving+id+"-")
	dropAside(dir, dst, filepath.Join(dir, dataName))
}

// fileBack devuelve un archivo o un enlace sin pisar nada, ni aunque aparezca
// algo en su sitio ahora mismo.
func fileBack(mv fsx.Mover, src, dst string, fi fs.FileInfo) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	var err error
	if fi.Mode()&fs.ModeSymlink != 0 {
		var to string
		if to, err = os.Readlink(src); err == nil {
			err = os.Symlink(to, dst)
		}
	} else {
		err = os.Link(src, dst)
	}
	switch {
	case err == nil:
		return os.Remove(src)
	case errors.Is(err, fs.ErrExist):
		return exists(dst)
	}
	// Otro disco, o un sistema sin enlaces duros.
	_, err = mv.MoveAside(src, filepath.Dir(dst), filepath.Base(dst))
	return err
}

func exists(dst string) error { return fmt.Errorf("%s: %w", dst, fsplan.ErrExists) }

// whole dice si lo guardado de una skill es lo que entró (por su hash). De un
// archivo suelto o de un enlace no hay con qué compararlo: se mueven enteros.
func whole(dir string, it domain.ExtTrashed) error {
	if it.Link || it.Hash == "" || it.Kind != domain.ExtSkill {
		return nil
	}
	files, _, err := extfs.ReadTree(filepath.Join(dir, dataName), extfs.Limits{})
	if err != nil || extkit.HashTree(files) != it.Hash {
		return fmt.Errorf("%s: %w", it.Key(), app.ErrExtTrashDamaged)
	}
	return nil
}

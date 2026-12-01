package extstore

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/fsx"
)

// Entre discos, mover es copiar y borrar el original: si copysse muere
// borrándolo, la extensión está en los dos sitios y uno de ellos a medias.

// half dice cómo quedó la entrada dir frente a lo que hay en dst.
type half int

const (
	halfNone   half = iota // no es una mitad: lo de dst es otra cosa
	halfBack               // ya volvió: en la papelera queda parte de lo mismo
	halfLeaves             // se estaba yendo: en dst queda parte de lo mismo
)

func halfOf(dir, dst string, it domain.ExtTrashed) half {
	data := filepath.Join(dir, dataName)
	switch {
	case isWhole(dst, it) && within(data, dst):
		return halfBack
	case isWhole(data, it) && within(dst, data):
		return halfLeaves
	}
	return halfNone
}

// isWhole dice si en p está lo que entró. De un archivo suelto o un enlace no
// hay hash, pero se mueven enteros; una carpeta sin hash no se sabe.
func isWhole(p string, it domain.ExtTrashed) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	if !fi.IsDir() {
		return true
	}
	files, _, err := extfs.ReadTree(p, extfs.Limits{})
	return err == nil && it.Hash != "" && extkit.HashTree(files) == it.Hash
}

// within dice si todo lo de a (archivos, enlaces y carpetas) está igual en b.
func within(a, b string) bool {
	err := filepath.WalkDir(a, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(a, p)
		if err != nil {
			return err
		}
		if !same(p, filepath.Join(b, rel)) {
			return fs.ErrInvalid
		}
		return nil
	})
	return err == nil
}

// same dice si en p y en q hay lo mismo (una carpeta, sin mirar dentro).
func same(p, q string) bool {
	a, err1 := os.Lstat(p)
	b, err2 := os.Lstat(q)
	if err1 != nil || err2 != nil || a.Mode().Type() != b.Mode().Type() {
		return false
	}
	switch {
	case a.IsDir():
		return true
	case a.Mode()&fs.ModeSymlink != 0:
		x, err1 := os.Readlink(p)
		y, err2 := os.Readlink(q)
		return err1 == nil && err2 == nil && x == y
	case !a.Mode().IsRegular() || a.Size() != b.Size():
		return false
	}
	x, err1 := os.ReadFile(p)
	y, err2 := os.ReadFile(q)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// asidePart es el principio del nombre de la carpeta donde se aparta lo que
// quedaba de una que se estaba yendo.
const asidePart = ".copysse-old-"

// finishHalf termina una mitad: si ya volvió, quita la entrada; si se estaba
// yendo, aparta lo que quedaba (que está también en la papelera), la trae y
// borra lo apartado. Lo que cambie mientras tanto no se toca.
func (t Trash) finishHalf(dir, dst string, it domain.ExtTrashed) error {
	switch halfOf(dir, dst, it) {
	case halfBack:
		dropPartsFor(dir, dst)
		return remove(dir)
	case halfNone:
		return exists(dst)
	}
	dropPartsFor(dir, dst)
	aside, err := os.MkdirTemp(filepath.Dir(dst), asidePart+filepath.Base(dir)+"-")
	if err != nil {
		return err
	}
	rest := filepath.Join(aside, filepath.Base(dst))
	if err = fsx.Rename(dst, rest); err == nil {
		if err = exists(dst); within(rest, filepath.Join(dir, dataName)) {
			err = t.dataBack(dir, dst)
		}
		if err != nil && !there(dst) {
			err = errors.Join(err, fsx.Rename(rest, dst))
		}
	}
	if err != nil {
		_ = os.Remove(aside) // si quedó algo dentro, no se borra
		return err
	}
	if err := removeTree(aside); err != nil {
		return err
	}
	_ = dropEmpty(dir)
	return nil
}

// dropAside borra lo que apartó para la entrada dir una orden que murió, si
// está igual en whole.
func dropAside(dir, dst, whole string) {
	parent := filepath.Dir(dst)
	ents, _ := os.ReadDir(parent)
	for _, e := range ents {
		old := filepath.Join(parent, e.Name())
		switch {
		case !e.IsDir() || !strings.HasPrefix(e.Name(), asidePart+filepath.Base(dir)+"-"):
		case within(filepath.Join(old, filepath.Base(dst)), whole):
			_ = removeTree(old)
		default:
			_ = os.Remove(old) // solo si está vacía
		}
	}
}

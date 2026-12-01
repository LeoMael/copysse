package extstore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/lockfile"
)

// noWait es un solo intento de coger el candado.
const noWait = time.Duration(-1)

func (t Trash) wait() time.Duration {
	if t.Wait == 0 {
		return lockfile.DefaultWait
	}
	return t.Wait
}

// lock coge el candado de la papelera y arregla lo que una orden que murió
// dejó a medias. El archivo va al lado de la carpeta, no dentro.
func (t Trash) lock(ctx context.Context, wait time.Duration) (string, *lockfile.Lock, error) {
	root, err := t.root()
	if err != nil {
		return "", nil, err
	}
	if fi, err := os.Lstat(root); err == nil && !fi.IsDir() {
		return "", nil, fmt.Errorf("%s no es una carpeta (¿un enlace?): no la uso", root)
	}
	l, err := lockfile.Acquire(ctx, root+".lock", wait)
	if errors.Is(err, lockfile.ErrBusy) {
		return "", nil, app.ErrTrashBusy
	}
	if err != nil {
		return "", nil, fmt.Errorf("candado de la papelera: %w", err)
	}
	settle(root)
	return root, l, nil
}

// lockEntry coge el candado y da la carpeta de la entrada id.
func (t Trash) lockEntry(ctx context.Context, id string) (string, *lockfile.Lock, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	if !validID(id) {
		return "", nil, fmt.Errorf("entrada de la papelera no válida: %q", id)
	}
	root, err := t.root()
	if err != nil {
		return "", nil, err
	}
	dir := filepath.Join(root, id)
	if !there(dir) {
		return "", nil, fmt.Errorf("%s no está en la papelera", id)
	}
	_, l, err := t.lock(ctx, t.wait())
	if err != nil {
		return "", nil, err
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		l.Release()
		return "", nil, fmt.Errorf("%s ya no está en la papelera", id)
	}
	return dir, l, nil
}

// settle arregla, con el candado cogido (así que nadie está en ello), lo que
// quedó a medias: termina los borrados, hace visibles las entradas a medio
// mover que tienen su contenido y quita las que no. Lo que no puede, lo deja.
func settle(root string) {
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		dir := filepath.Join(root, e.Name())
		if id, ok := strings.CutPrefix(e.Name(), deleting); ok && validID(id) {
			_ = removeTree(dir)
			continue
		}
		id, fresh := strings.CutPrefix(e.Name(), moving)
		if e.IsDir() && validID(id) {
			settleEntry(root, id, dir, fresh)
		}
	}
}

// settleEntry arregla una entrada. Una ya visible sin contenido solo se quita
// si lo suyo volvió a su sitio o si no le queda nada; si no, sigue a la vista
// como un aviso.
func settleEntry(root, id, dir string, fresh bool) {
	full := there(filepath.Join(dir, dataName))
	switch {
	case full && fresh:
		dropParts(dir)
		_ = publish(root, id)
	case full:
	case fresh:
		_ = dropEmpty(dir)
	default:
		if it, _ := readMeta(dir); it.Path != "" && there(it.Path) {
			dropAside(dir, it.Path, it.Path)
			_ = dropEmpty(dir)
		} else if empty(dir) {
			_ = os.RemoveAll(dir)
		}
	}
}

// publish da a una entrada a medio mover su nombre: desde ahora se ve.
func publish(root, id string) error {
	src, dst := filepath.Join(root, moving+id), filepath.Join(root, id)
	if !there(src) {
		return nil
	}
	if there(dst) {
		return fmt.Errorf("%s ya está en la papelera", id)
	}
	if err := fsx.Rename(src, dst); err != nil {
		return fmt.Errorf("guardar %s en la papelera: %w", id, err)
	}
	return nil
}

// dropEmpty quita una entrada sin contenido: lo que anota copysse y la carpeta,
// solo si no queda nada más.
func dropEmpty(dir string) error {
	if there(filepath.Join(dir, dataName)) {
		return fmt.Errorf("%s tiene contenido: no se borra", dir)
	}
	dropParts(dir)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if e.Name() == metaName || strings.HasPrefix(e.Name(), "."+metaName) {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return os.Remove(dir)
}

// dropParts borra las copias a medias entre discos que dejó una orden que
// murió: el original de cada una sigue entero.
func dropParts(dir string) { dropPartsOf(dir, fsx.DefaultPart) }

func dropPartsOf(dir, prefix string) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if e.IsDir() && strings.HasPrefix(e.Name(), prefix) {
			_ = removeTree(filepath.Join(dir, e.Name()))
		}
	}
}

// empty dice si en dir no hay nada.
func empty(dir string) bool {
	ents, err := os.ReadDir(dir)
	return err == nil && len(ents) == 0
}

func there(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

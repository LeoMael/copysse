package trash

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
	"copysse/internal/infra/lockfile"
)

// noWait es un solo intento de coger el candado.
const noWait = time.Duration(-1)

func (s Store) wait() time.Duration {
	if s.Wait == 0 {
		return lockfile.DefaultWait
	}
	return s.Wait
}

// lock coge el candado de la papelera y arregla lo que una orden que murió
// dejó a medias. El archivo va al lado de la carpeta, no dentro.
func (s Store) lock(ctx context.Context, wait time.Duration) (*lockfile.Lock, error) {
	root, err := s.root()
	if err != nil {
		return nil, err
	}
	if err := realDir(root); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	l, err := lockfile.Acquire(ctx, root+".lock", wait)
	if errors.Is(err, lockfile.ErrBusy) {
		return nil, app.ErrTrashBusy
	}
	if err != nil {
		return nil, fmt.Errorf("candado de la papelera: %w", err)
	}
	settle(root)
	return l, nil
}

// lockEntry coge el candado y da la carpeta de la entrada id. Sin papelera
// no crea nada.
func (s Store) lockEntry(ctx context.Context, id string) (string, *lockfile.Lock, error) {
	dir, err := s.entryDir(id)
	if err != nil {
		return "", nil, err
	}
	if !there(filepath.Dir(dir)) {
		return "", nil, fmt.Errorf("%s %w", id, app.ErrTrashMissing)
	}
	l, err := s.lock(ctx, s.wait())
	if err != nil {
		return "", nil, err
	}
	if dir, err = s.load(ctx, id); err != nil {
		l.Release()
		return "", nil, err
	}
	return dir, l, nil
}

// settle arregla, con el candado cogido (así que nadie está en ello), lo que
// quedó a medias: termina los borrados, hace visibles las entradas a medio
// mover que tienen algo y quita las que no tienen ni manifiesto ni ningún
// archivo (una restauración que murió al borrarlas). Lo que no puede, lo deja.
func settle(root string) {
	dirs, _ := os.ReadDir(root)
	for _, d := range dirs {
		dir := filepath.Join(root, d.Name())
		if strings.HasPrefix(d.Name(), deleting) {
			_ = os.RemoveAll(dir)
		}
		if d.IsDir() && domain.ValidTrashID(d.Name()) == nil && !holdsFiles(dir) {
			_ = remove(dir)
		}
		if id, ok := strings.CutPrefix(d.Name(), moving); ok && d.IsDir() && domain.ValidTrashID(id) == nil {
			settleNew(dir)
		}
	}
}

func settleNew(dir string) {
	files := filepath.Join(dir, filesName)
	e, err := readManifest(dir)
	if err != nil {
		if !holdsFiles(files) {
			_ = os.RemoveAll(dir) // murió antes de apuntar nada
		}
		return
	}
	m := newMover(Store{}, dir, *e)
	m.dropParts()
	if !holdsFiles(files) && putLines(*e) == nil {
		_ = os.RemoveAll(dir)
		return
	}
	_ = m.publish()
}

// publish da a una entrada a medio mover su nombre: desde ahora se ve.
func (m *mover) publish() error {
	root, name := filepath.Split(m.dir)
	id, ok := strings.CutPrefix(name, moving)
	if !ok {
		return nil
	}
	dst := filepath.Join(root, id)
	if there(dst) {
		return fmt.Errorf("%s ya está en la papelera", id)
	}
	if err := fsx.Rename(m.dir, dst); err != nil {
		return fmt.Errorf("guardar %s en la papelera: %w", id, err)
	}
	m.dir = dst
	return nil
}

// holdsFiles dice si bajo dir queda algo que no sea una carpeta (o no se sabe).
func holdsFiles(dir string) bool {
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			return fs.ErrExist
		}
		return err
	})
	return err != nil && !errors.Is(err, fs.ErrNotExist)
}

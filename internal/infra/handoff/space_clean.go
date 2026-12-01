package handoff

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/scratch"
	"copysse/internal/infra/sys"
)

// removeTree borra p entero sin seguir enlaces (un enlace se borra como
// enlace). Antes da u+rwx a cada carpeta de dentro, como `go clean
// -modcache`: la caché de módulos de Go (0555) o lo que el agente dejara de
// solo lectura no impide borrar. chmod sigue un enlace que aparezca entre
// medias, pero solo puede cambiar lo que ya es de este mismo usuario.
func removeTree(p string) error {
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	case !fi.IsDir():
		return os.Remove(p)
	}
	_ = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if info, ierr := d.Info(); ierr == nil && info.Mode().Perm()&0o700 != 0o700 {
			_ = os.Chmod(path, info.Mode().Perm()|0o700)
		}
		return nil
	})
	return os.RemoveAll(p)
}

// rmdirEmpty quita la carpeta d si está vacía (rmdir: nunca borra lo que
// tenga dentro ni un archivo que ocupe su lugar). Mejor esfuerzo: si no
// está vacía o ya no está, se deja.
func rmdirEmpty(d string) { _ = syscall.Rmdir(d) }

// Sweep borra las carpetas temporales (in-*) del almacén de un accept o un
// pack que murió a medias, con la llave, la foto o la conversación en claro:
// enseguida si su candado quedó libre (Scratch) y, sin marca (de una versión
// anterior), si nada cambió en age. Lo que no tiene la forma de las de copysse
// se deja (infra/scratch). Borra también las llaves (<id>.token) sin estado de más de age: las de un accept que
// murió antes de guardarlo (auditoría B-7; ahora el estado va antes).
func (s Space) Sweep(hubDir string, age time.Duration) error {
	dir, err := s.statesIn(hubDir) // sin carpeta no hay nada que barrer, y no se crea
	if err != nil || dir == "" {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		switch {
		case scratchPrefix(e.Name()) != "":
			rule := scratch.Rule{Prefix: scratchPrefix(e.Name()), MaxAge: age, Unmarked: age, Mine: sys.OwnedByMe, Remove: removeTree}
			_, err := rule.Reap(p, time.Now())
			errs = append(errs, err)
		case orphanToken(dir, e, age):
			errs = append(errs, ignoreMissing(os.Remove(p)))
		}
	}
	return errors.Join(errs...)
}

// scratchPrefix es el prefijo que Scratch dio a name («in-accept-», «in-ID-»);
// "" si no puede ser suya.
func scratchPrefix(name string) string {
	i := strings.LastIndexByte(name, '-')
	id, ok := strings.CutPrefix(name[:max(i, 0)], "in-")
	if !ok || id != "accept" && domain.ValidHandoffID(id) != nil {
		return ""
	}
	return name[:i+1]
}

// orphanToken: e es la llave <id>.token de un traspaso sin <id>.json y
// lleva más de age sin cambios.
func orphanToken(dir string, e fs.DirEntry, age time.Duration) bool {
	id, ok := strings.CutSuffix(e.Name(), ".token")
	if !ok || domain.ValidHandoffID(id) != nil || !e.Type().IsRegular() {
		return false
	}
	if _, err := os.Lstat(filepath.Join(dir, id+".json")); !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	info, err := e.Info()
	return err == nil && time.Since(info.ModTime()) >= age
}

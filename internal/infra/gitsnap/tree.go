package gitsnap

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"copysse/internal/domain"
)

// Límites del árbol entero (rsync): conviene un tope aunque respete
// .gitignore.
const (
	maxTreeFiles = 200_000
	maxTreeBytes = int64(16) << 30
)

// treeFile es un archivo normal del árbol (los enlaces y los especiales no
// viajan).
type treeFile struct {
	rel  string // con «/»
	size int64
	exec bool
}

// treeList es el árbol de una carpeta, sin .git ni los archivos sensibles.
type treeList struct {
	list      []treeFile
	sensitive []string // no viajan sin --with-file
	size      int64
}

// walkOpts es lo que walkTree deja fuera.
type walkOpts struct {
	skip    []string          // rutas exactas (los --with-file)
	ignored ignoreSet         // lo que .gitignore deja fuera (ignoredTree)
	keep    map[string]string // nunca se ignoran: la base con la que llegó el proyecto
	// sensitive: los sensibles van en el árbol (la vuelta: este equipo los
	// retiene, auditoría N-6); si no, se apartan en treeList.sensitive.
	sensitive bool
	// repo se llama con cada carpeta que tiene un .git (la raíz, un
	// repositorio anidado o un submódulo) y puede rechazar la foto.
	repo func(dir string) error
}

// walkTree recorre root sin seguir enlaces y sin entrar en .git.
func walkTree(root string, o walkOpts) (*treeList, error) {
	out := &treeList{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		switch {
		case rel == ".":
			return nil
		case strings.EqualFold(d.Name(), ".git"):
			return o.gitEntry(p, d)
		case d.IsDir() && o.ignores(rel, true):
			return filepath.SkipDir
		case o.leaves(rel, d):
			return nil
		case sensitive(rel) && !o.sensitive:
			if len(out.sensitive) < maxListed {
				out.sensitive = append(out.sensitive, rel)
			}
			return nil
		}
		return out.add(d, rel)
	})
	sort.Slice(out.list, func(i, j int) bool { return out.list[i].rel < out.list[j].rel })
	return out, err
}

// leaves dice si rel no viaja: no es un archivo normal (las carpetas se
// recorren), es un --with-file, está ignorado o su nombre no es válido.
func (o walkOpts) leaves(rel string, d fs.DirEntry) bool {
	return !d.Type().IsRegular() || contains(o.skip, rel) || o.ignores(rel, false) || domain.ValidRelPath(rel, false) != nil
}

// gitEntry: un .git (carpeta o archivo) nunca viaja; su carpeta es un
// repositorio que o.repo puede rechazar.
func (o walkOpts) gitEntry(p string, d fs.DirEntry) error {
	if o.repo != nil {
		if err := o.repo(filepath.Dir(p)); err != nil {
			return err
		}
	}
	if d.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

// ignores dice si rel queda fuera por .gitignore. Una carpeta con algo de
// la base dentro no se salta entera: sus archivos se miran uno a uno.
func (o walkOpts) ignores(rel string, dir bool) bool {
	if !o.ignored.has(rel, dir) {
		return false
	}
	if !dir {
		_, inBase := o.keep[rel]
		return !inBase
	}
	for k := range o.keep {
		if strings.HasPrefix(k, rel+"/") {
			return false
		}
	}
	return true
}

func (t *treeList) add(d fs.DirEntry, rel string) error {
	fi, err := d.Info()
	if err != nil {
		return err
	}
	t.list = append(t.list, treeFile{rel: rel, size: fi.Size(), exec: fi.Mode()&0o111 != 0})
	t.size += fi.Size()
	if len(t.list) > maxTreeFiles || t.size > maxTreeBytes {
		return fmt.Errorf("el proyecto es demasiado grande para llevarlo entero (más de %d archivos o %d GiB): usa git",
			maxTreeFiles, maxTreeBytes>>30)
	}
	return nil
}

// manifest es el sha256 de cada archivo del árbol.
func (t *treeList) manifest(root string) (map[string]string, error) {
	m := make(map[string]string, len(t.list))
	for _, f := range t.list {
		sum, err := fileSHA(filepath.Join(root, filepath.FromSlash(f.rel)))
		if err != nil {
			return nil, err
		}
		m[f.rel] = sum
	}
	return m, nil
}

func fileSHA(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// tarOpts es qué archivos de un treeList van en el tar y qué se anuncia.
type tarOpts struct {
	want func(rel string) bool // nil: todos
	// declared (la foto de ida) es el sha256 del manifiesto de cada
	// archivo, que viaja en su cabecera (paxSHA): el servidor lo toma como
	// base aunque el archivo cambiara aquí entre la foto y el tar
	// (auditoría N-5). Lo que se borró entretanto no viaja.
	declared map[string]string
}

// paxSHA es el registro PAX con el sha256 que anuncia la foto de ida.
const paxSHA = "COPYSSE.sha256"

// writeTar escribe en dst los archivos de t que cumplan o.want.
func writeTar(root string, t *treeList, dst string, o tarOpts) (err error) {
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	tw := tar.NewWriter(out)
	for _, f := range t.list {
		if o.want != nil && !o.want(f.rel) {
			continue
		}
		err := addTar(tw, root, f, o.declared)
		if errors.Is(err, os.ErrNotExist) && o.declared != nil {
			continue
		}
		if err != nil {
			return err
		}
	}
	return tw.Close()
}

func addTar(tw *tar.Writer, root string, f treeFile, declared map[string]string) error {
	src, err := os.Open(filepath.Join(root, filepath.FromSlash(f.rel)))
	if err != nil {
		return err
	}
	defer src.Close()
	h := &tar.Header{Name: f.rel, Mode: 0o644, Size: f.size, Typeflag: tar.TypeReg}
	if f.exec {
		h.Mode = 0o755
	}
	if sum := declared[f.rel]; sum != "" {
		h.Format, h.PAXRecords = tar.FormatPAX, map[string]string{paxSHA: sum}
	}
	if err := tw.WriteHeader(h); err != nil {
		return err
	}
	_, err = io.CopyN(tw, src, f.size)
	return err
}

// errBadTar: el tar trae algo que no es un archivo normal con una ruta
// relativa válida, o un nombre repetido.
var errBadTar = errors.New("el paquete del proyecto no es válido")

// readTar saca src en dst (una carpeta nueva): solo archivos normales con
// rutas relativas válidas, sin repetir, con los topes del árbol. Nunca crea
// enlaces, así que nada se escribe fuera de dst. Devuelve cada nombre con
// el sha256 que anuncia su cabecera ("" si no anuncia ninguno).
func readTar(src, dst string) (map[string]string, error) {
	in, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	tr := tar.NewReader(in)
	seen := map[string]string{}
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return seen, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", errBadTar, err)
		}
		total += h.Size
		_, dup := seen[h.Name]
		if h.Typeflag != tar.TypeReg || domain.ValidRelPath(h.Name, false) != nil || dup ||
			len(seen) >= maxTreeFiles || total > maxTreeBytes {
			return nil, fmt.Errorf("%w: %q", errBadTar, h.Name)
		}
		seen[h.Name] = h.PAXRecords[paxSHA]
		if err := extractOne(tr, h, dst); err != nil {
			return nil, err
		}
	}
}

func extractOne(tr *tar.Reader, h *tar.Header, dst string) (err error) {
	p := filepath.Join(dst, filepath.FromSlash(h.Name))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if h.Mode&0o111 != 0 {
		perm = 0o755
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = io.CopyN(f, tr, h.Size)
	return err
}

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

// Límites del árbol entero (rsync): un proyecto así se lleva tal cual, sin
// el filtro de .gitignore, así que conviene un tope.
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

// walkTree recorre root sin seguir enlaces y sin entrar en .git.
func walkTree(root string, skip ...string) (*treeList, error) {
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
		case d.IsDir() && strings.EqualFold(d.Name(), ".git"):
			return filepath.SkipDir
		case !d.Type().IsRegular() || contains(skip, rel) || domain.ValidRelPath(rel, false) != nil:
			return nil
		case sensitive(rel):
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

// writeTar escribe en dst los archivos de t que cumplan want (todos si
// want es nil).
func writeTar(root string, t *treeList, dst string, want func(string) bool) (err error) {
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
		if want != nil && !want(f.rel) {
			continue
		}
		if err := addTar(tw, root, f); err != nil {
			return err
		}
	}
	return tw.Close()
}

func addTar(tw *tar.Writer, root string, f treeFile) error {
	src, err := os.Open(filepath.Join(root, filepath.FromSlash(f.rel)))
	if err != nil {
		return err
	}
	defer src.Close()
	mode := int64(0o644)
	if f.exec {
		mode = 0o755
	}
	if err := tw.WriteHeader(&tar.Header{Name: f.rel, Mode: mode, Size: f.size, Typeflag: tar.TypeReg}); err != nil {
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
// enlaces, así que nada se escribe fuera de dst.
func readTar(src, dst string) (map[string]bool, error) {
	in, err := os.Open(src)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	tr := tar.NewReader(in)
	seen := map[string]bool{}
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
		if h.Typeflag != tar.TypeReg || domain.ValidRelPath(h.Name, false) != nil || seen[h.Name] ||
			len(seen) >= maxTreeFiles || total > maxTreeBytes {
			return nil, fmt.Errorf("%w: %q", errBadTar, h.Name)
		}
		seen[h.Name] = true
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

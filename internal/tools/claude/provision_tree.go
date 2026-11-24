package claude

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/text"
)

// addTree añade un fsplan.Put por cada archivo regular de src (la raíz se sigue
// aunque sea un enlace), con sus permisos (el bit de ejecución de los hooks
// se conserva). Omite los nombres de neverCopy y sus carpetas, y las rutas de
// skip (relativas a src, con '/'). Un enlace
// simbólico a un archivo se copia como archivo; los demás enlaces y los
// archivos especiales se omiten.
func (b *builder) addTree(src, dst string, skip []string) error {
	root, err := filepath.EvalSymlinks(src)
	if err != nil {
		return fmt.Errorf("leer %s: %w", src, err)
	}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if neverCopy[d.Name()] || isSkipped(rel, skip) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		return b.addTreeFile(p, filepath.Join(dst, rel), d)
	})
	if err != nil {
		return fmt.Errorf("recorrer %s: %w", src, err)
	}
	return nil
}

func (b *builder) addTreeFile(p, target string, d fs.DirEntry) error {
	var fi fs.FileInfo
	var err error
	switch {
	case d.Type()&fs.ModeSymlink != 0:
		fi, err = os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() {
			b.skipLink(p, target, fi, err)
			return nil
		}
	case d.Type().IsRegular():
		if fi, err = d.Info(); err != nil {
			return err
		}
	default:
		return nil // sockets, fifos…
	}
	b.pp.Install.Ops = append(b.pp.Install.Ops,
		fsplan.Put{Dst: target, Src: p, Perm: fi.Mode().Perm(), Policy: fsplan.FailIfExists})
	return nil
}

// skipLink avisa de un enlace que no se copia: roto, a algo que no es un
// archivo o a una carpeta (p. ej. una skill enlazada). copysse no crea
// enlaces, así que para una carpeta da el `ln -s` que lo recrea en la cuenta
// nueva, apuntando dentro de ella si el destino está en lo que se copia.
func (b *builder) skipLink(p, target string, fi fs.FileInfo, statErr error) {
	msg := fmt.Sprintf("se omite el enlace %s: no apunta a un archivo", p)
	if statErr != nil {
		msg = fmt.Sprintf("se omite el enlace %s: está roto (su destino no existe)", p)
	} else if fi.IsDir() {
		dest := b.linkTarget(p)
		msg = fmt.Sprintf("se omite el enlace %s: apunta a la carpeta %s y copysse no crea enlaces; para tenerlo "+
			"también en la cuenta nueva: ln -s %s %s", p, dest, text.QuoteSh(b.retarget(dest)), text.QuoteSh(target))
	}
	b.pp.Warnings = append(b.pp.Warnings, domain.Warning{Code: domain.WarnGeneric, Text: msg})
}

// linkTarget es el destino absoluto del enlace p.
func (b *builder) linkTarget(p string) string {
	link, err := os.Readlink(p)
	if err != nil {
		return p
	}
	if !filepath.IsAbs(link) {
		link = filepath.Join(filepath.Dir(p), link)
	}
	return filepath.Clean(link)
}

// retarget lleva dest a la cuenta nueva si está dentro de un elemento que
// se copia de la de origen; si no, lo deja igual (sigue existiendo).
func (b *builder) retarget(dest string) string {
	rel, err := filepath.Rel(b.from, dest)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return dest
	}
	first := strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]
	for key := range b.copied {
		if it, ok := provisionItemByKey(key); ok && it.Path == first {
			return filepath.Join(b.to, rel)
		}
	}
	return dest
}

// isSkipped indica si la ruta rel (relativa a la raíz copiada) es una de las
// de skip. Compara sin distinguir mayúsculas: en macOS y Windows "Synced" es
// la misma carpeta que "synced".
func isSkipped(rel string, skip []string) bool {
	rel = filepath.ToSlash(rel)
	for _, s := range skip {
		if strings.EqualFold(rel, s) {
			return true
		}
	}
	return false
}

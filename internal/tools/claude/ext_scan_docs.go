package claude

import (
	"io/fs"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// mdFile es un archivo Markdown leído de commands/ o agents/.
type mdFile struct {
	rel  string // ruta relativa a la carpeta, con '/'
	path string
	data []byte
}

// singleFile es el contenido canónico de una extensión de un solo archivo:
// la ruta no depende de dónde estaba y el permiso se fija, así el hash es el
// mismo en cualquier cuenta o herramienta.
func singleFile(path string, data []byte) []domain.PayloadFile {
	return []domain.PayloadFile{{Path: path, Mode: 0o644, Data: data}}
}

// walkMarkdown lee los .md de dir (recursivo), sin salir de ella: un enlace
// que apunta fuera se omite con aviso. keep decide por la ruta relativa si
// vale la pena leer el archivo (nil = todos).
func (s *scanner) walkMarkdown(dir string, keep func(rel string) bool) []mdFile {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil // no existe: no hay nada que leer
	}
	var out []mdFile
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			s.warn(domain.WarnPartial, "no pude leer %s: %v", p, werr)
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil || p == root {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if extkit.IsEphemeral(rel) || d.IsDir() || !strings.HasSuffix(rel, mdExt) {
			return skipIfEphemeralDir(d, rel)
		}
		if keep != nil && !keep(rel) {
			return nil
		}
		if data, ok := s.readDoc(root, p, rel); ok {
			out = append(out, mdFile{rel: rel, path: p, data: data})
		}
		return nil
	})
	if err != nil {
		s.warn(domain.WarnPartial, "no pude recorrer %s: %v", dir, err)
	}
	return out
}

func skipIfEphemeralDir(d fs.DirEntry, rel string) error {
	if d.IsDir() && extkit.IsEphemeral(rel) {
		return fs.SkipDir
	}
	return nil
}

// readDoc lee un archivo normal de hasta maxDocBytes. Un enlace simbólico solo
// se sigue si el destino es un archivo dentro de root.
func (s *scanner) readDoc(root, p, rel string) ([]byte, bool) {
	target, err := filepath.EvalSymlinks(p)
	if err != nil {
		s.warn(domain.WarnNotIncluded, "el enlace %s está roto y se omite", rel)
		return nil, false
	}
	if !extfs.IsUnder(root, target) {
		s.warn(domain.WarnNotIncluded, "el enlace %s apunta fuera de la carpeta y se omite", rel)
		return nil, false
	}
	data, err := extfs.ReadLimited(target, maxDocBytes)
	if err != nil {
		s.warn(domain.WarnNotIncluded, "se omite %s: %v", rel, err)
		return nil, false
	}
	return data, true
}

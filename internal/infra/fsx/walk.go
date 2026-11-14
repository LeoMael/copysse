package fsx

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/fsplan"
)

// walkSource recorre la carpeta de origen root y llama a visit con la ruta
// relativa (con '/'), la ruta a leer y si es carpeta. Los enlaces simbólicos
// a archivos dentro de root se leen a través de su destino; el resto de
// enlaces y los archivos especiales se omiten con aviso en res (nunca hacen
// fallar la operación).
func walkSource(root string, res *fsplan.Result, visit func(rel, full string, isDir bool) error) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("no puedo leer el origen %s: %w", root, err)
	}
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("recorriendo %s: %w", p, err)
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return fmt.Errorf("recorriendo %s: %w", p, err)
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			return visit(rel, p, true)
		}
		full, ok := sourceFile(realRoot, p, d, res)
		if !ok {
			return nil
		}
		return visit(rel, full, false)
	})
}

// sourceFile decide qué leer para una entrada que no es carpeta.
func sourceFile(realRoot, p string, d fs.DirEntry, res *fsplan.Result) (string, bool) {
	if d.Type().IsRegular() {
		return p, true
	}
	if d.Type()&fs.ModeSymlink == 0 {
		skipSource(res, p, "no es un archivo normal")
		return "", false
	}
	target, err := filepath.EvalSymlinks(p)
	if err != nil || !within(realRoot, target) {
		skipSource(res, p, "es un enlace simbólico roto o que apunta fuera del origen")
		return "", false
	}
	if fi, err := os.Stat(target); err != nil || !fi.Mode().IsRegular() {
		skipSource(res, p, "es un enlace simbólico que no apunta a un archivo")
		return "", false
	}
	return target, true
}

func skipSource(res *fsplan.Result, p, why string) {
	res.Skipped = append(res.Skipped, p)
	res.Warnings = append(res.Warnings, fmt.Sprintf("se omite %s: %s", p, why))
}

// within indica si p está dentro de root (o es root).
func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

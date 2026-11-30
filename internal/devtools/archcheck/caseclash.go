package main

import (
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// moduleExts son las extensiones que un import de TS/JS puede omitir; las
// compuestas van antes que su sufijo.
var moduleExts = []string{".d.ts", ".tsx", ".ts", ".mts", ".cts", ".jsx", ".js", ".mjs", ".cjs"}

// unversionedDirs no se miran al buscar choques: no las sigue git. Las demás
// (también testdata y .github) sí, porque se copian a Windows y macOS.
var unversionedDirs = map[string]bool{".git": true, ".claude": true, "node_modules": true, "vendor": true, "dist": true}

// checkCaseClash busca en todo el módulo (no solo en el Go) rutas que chocan
// en sistemas que no distinguen mayúsculas, como Windows y macOS.
func checkCaseClash(p *project) ([]Violation, error) {
	paths, err := treePaths(p.root)
	if err != nil {
		return nil, err
	}
	return caseClashes(paths), nil
}

// treePaths lista archivos y carpetas relativos a root, con '/'.
func treePaths(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == root {
			return nil
		}
		if d.IsDir() && unversionedDirs[d.Name()] {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return fmt.Errorf("ruta %s: %w", name, err)
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("recorrer %s: %w", root, err)
	}
	return out, nil
}

// caseClashes da una violación por ruta que choca con otra anterior: la misma
// ruta sin mayúsculas, o el mismo módulo de TS/JS escrito con otras mayúsculas.
func caseClashes(paths []string) []Violation {
	paths = append([]string(nil), paths...)
	sort.Strings(paths)
	byPath, byModule := map[string]string{}, map[string]string{}
	var out []Violation
	for _, file := range paths {
		if other, ok := claim(byPath, file); !ok {
			out = append(out, clash(file, "es la misma ruta que "+other))
			continue
		}
		for _, module := range moduleNames(file) {
			if other, ok := claim(byModule, module); !ok {
				out = append(out, clash(file, "su import también resuelve a "+other+" (sin extensión)"))
			}
		}
	}
	return out
}

// claim apunta name en seen; si ya estaba con otras mayúsculas, devuelve esa
// grafía y false.
func claim(seen map[string]string, name string) (string, bool) {
	key := strings.ToLower(name)
	other, ok := seen[key]
	if !ok {
		seen[key] = name
		return name, true
	}
	return other, other == name
}

// moduleNames son los nombres con los que se puede importar un archivo de
// TS/JS sin extensión; dir/index.ts también se importa como dir.
func moduleNames(file string) []string {
	lower := strings.ToLower(file)
	for _, ext := range moduleExts {
		if !strings.HasSuffix(lower, ext) {
			continue
		}
		module := file[:len(file)-len(ext)]
		if strings.EqualFold(path.Base(module), "index") && path.Dir(module) != "." {
			return []string{module, path.Dir(module)}
		}
		return []string{module}
	}
	return nil
}

func clash(file, why string) Violation {
	return newViolation(ruleCaseClash, file, 1, 0, 0, "en Windows y macOS (sin distinguir mayúsculas) "+why)
}

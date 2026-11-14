package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// source es un archivo Go analizado (sin tests ni testdata).
type source struct {
	rel   string // ruta relativa a la raíz del módulo, con '/'
	dir   string // directorio relativo: identifica el paquete
	lines int
	file  *ast.File
}

// project reúne los archivos analizados de un módulo.
type project struct {
	root   string
	module string
	fset   *token.FileSet
	files  []source
}

// cleanArg convierte "./..." o "internal/..." en un directorio recorrible.
func cleanArg(arg string) string {
	arg = strings.TrimSuffix(arg, "...")
	arg = strings.TrimSuffix(arg, "/")
	if arg == "" {
		return "."
	}
	return filepath.FromSlash(arg)
}

// findModule sube desde start hasta encontrar go.mod.
func findModule(start string) (root, module string, err error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", "", fmt.Errorf("ruta %s: %w", start, err)
	}
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		dir = filepath.Dir(dir)
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir, modulePath(data), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", errors.New("no se encontró go.mod")
		}
		dir = parent
	}
}

func modulePath(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`)
		}
	}
	return ""
}

func loadProject(root, module string, args []string) (*project, error) {
	p := &project{root: root, module: module, fset: token.NewFileSet()}
	seen := map[string]bool{}
	for _, arg := range args {
		start, err := filepath.Abs(cleanArg(arg))
		if err != nil {
			return nil, fmt.Errorf("ruta %s: %w", arg, err)
		}
		if err := p.walk(start, seen); err != nil {
			return nil, err
		}
	}
	sort.Slice(p.files, func(i, j int) bool { return p.files[i].rel < p.files[j].rel })
	return p, nil
}

func (p *project) walk(start string, seen map[string]bool) error {
	return filepath.WalkDir(start, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return skipDir(name, start, d.Name())
		}
		if !isSource(d.Name()) || seen[name] {
			return nil
		}
		seen[name] = true
		return p.parse(name)
	})
}

// skippedDirs no son código del módulo: datos de prueba, dependencias de
// terceros (Go vendorizado o paquetes de npm que traen .go) y salidas de
// compilación.
var skippedDirs = map[string]bool{"testdata": true, "vendor": true, "node_modules": true, "dist": true}

func skipDir(name, start, base string) error {
	if name == start {
		return nil
	}
	if skippedDirs[base] || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") {
		return filepath.SkipDir
	}
	return nil
}

func isSource(base string) bool {
	return strings.HasSuffix(base, ".go") && !strings.HasSuffix(base, "_test.go")
}

func (p *project) parse(name string) error {
	f, err := parser.ParseFile(p.fset, name, nil, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("analizar %s: %w", name, err)
	}
	rel, err := filepath.Rel(p.root, name)
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("%s está fuera del módulo %s", name, p.root)
	}
	rel = filepath.ToSlash(rel)
	lines := p.fset.File(f.Pos()).LineCount()
	p.files = append(p.files, source{rel: rel, dir: path.Dir(rel), lines: lines, file: f})
	return nil
}

func (p *project) line(pos token.Pos) int {
	return p.fset.Position(pos).Line
}

// funcLines cuenta desde la línea de `func` hasta la de la llave de cierre.
func (p *project) funcLines(fn *ast.FuncDecl) int {
	return p.line(fn.End()) - p.line(fn.Pos()) + 1
}

// funcDecls devuelve las funciones y métodos con cuerpo.
func funcDecls(f *ast.File) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			out = append(out, fn)
		}
	}
	return out
}

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	return typeName(fn.Recv.List[0].Type) + "." + fn.Name.Name
}

func typeName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.IndexExpr:
		return typeName(t.X)
	case *ast.IndexListExpr:
		return typeName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

// underDir dice si dir es prefix o está dentro de prefix.
func underDir(dir, prefix string) bool {
	return dir == prefix || strings.HasPrefix(dir, prefix+"/")
}

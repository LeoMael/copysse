package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"sort"
	"strconv"
	"strings"
)

type funcInfo struct {
	rel, dir, name string
	line, lines    int
}

// checkDuplication agrupa funciones de ≥ minDupLines líneas por la forma de
// su AST (identificadores renombrados, literales sin valor) y señala los
// grupos que cruzan paquetes.
func checkDuplication(p *project) []Violation {
	groups := map[string][]funcInfo{}
	for _, src := range p.files {
		for _, fn := range funcDecls(src.file) {
			lines := p.funcLines(fn)
			if lines < minDupLines {
				continue
			}
			h := shapeHash(fn)
			groups[h] = append(groups[h], funcInfo{
				rel: src.rel, dir: src.dir, name: funcName(fn), line: p.line(fn.Pos()), lines: lines,
			})
		}
	}
	var out []Violation
	for _, g := range groups {
		if v, ok := dupViolation(g); ok {
			out = append(out, v)
		}
	}
	return out
}

func dupViolation(g []funcInfo) (Violation, bool) {
	if !multiDir(g) {
		return Violation{}, false
	}
	sort.Slice(g, func(i, j int) bool {
		if g[i].rel != g[j].rel {
			return g[i].rel < g[j].rel
		}
		return g[i].line < g[j].line
	})
	first := g[0]
	others := make([]string, 0, len(g)-1)
	for _, f := range g[1:] {
		others = append(others, fmt.Sprintf("%s:%d %s", f.rel, f.line, f.name))
	}
	detail := fmt.Sprintf("%s igual a %s", first.name, strings.Join(others, ", "))
	return newViolation(ruleDuplication, first.rel, first.line, first.lines, minDupLines, detail), true
}

func multiDir(g []funcInfo) bool {
	for _, f := range g[1:] {
		if f.dir != g[0].dir {
			return true
		}
	}
	return false
}

// shapeHash serializa la firma y el cuerpo con cada identificador
// sustituido por su orden de aparición, y devuelve su SHA-256.
func shapeHash(fn *ast.FuncDecl) string {
	var b strings.Builder
	ids := map[string]int{}
	visit := func(n ast.Node) bool {
		if n == nil {
			b.WriteByte(')')
			return false
		}
		fmt.Fprintf(&b, "(%T", n)
		b.WriteString(nodeDetail(n, ids))
		return true
	}
	ast.Inspect(fn.Type, visit)
	ast.Inspect(fn.Body, visit)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func nodeDetail(n ast.Node, ids map[string]int) string {
	switch x := n.(type) {
	case *ast.Ident:
		if _, ok := ids[x.Name]; !ok {
			ids[x.Name] = len(ids)
		}
		return " v" + strconv.Itoa(ids[x.Name])
	case *ast.BasicLit:
		return " " + x.Kind.String()
	case *ast.BinaryExpr:
		return " " + x.Op.String()
	case *ast.UnaryExpr:
		return " " + x.Op.String()
	case *ast.AssignStmt:
		return " " + x.Tok.String()
	case *ast.IncDecStmt:
		return " " + x.Tok.String()
	case *ast.BranchStmt:
		return " " + x.Tok.String()
	}
	return ""
}

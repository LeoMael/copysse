package main

import (
	"go/ast"
	"go/token"
)

// checkMetrics aplica los límites de tamaño y complejidad.
func checkMetrics(p *project) []Violation {
	var out []Violation
	for _, src := range p.files {
		if src.lines > maxFileLines {
			out = append(out, newViolation(ruleFileLength, src.rel, 1, src.lines, maxFileLines,
				"archivo demasiado largo"))
		}
		for _, fn := range funcDecls(src.file) {
			out = append(out, funcMetrics(p, src, fn)...)
		}
	}
	return out
}

func funcMetrics(p *project, src source, fn *ast.FuncDecl) []Violation {
	var out []Violation
	line := p.line(fn.Pos())
	name := funcName(fn)
	if n := p.funcLines(fn); n > maxFuncLines {
		out = append(out, newViolation(ruleFuncLength, src.rel, line, n, maxFuncLines, name))
	}
	if c := complexity(fn); c > maxComplexity {
		out = append(out, newViolation(ruleComplexity, src.rel, line, c, maxComplexity, name))
	}
	return out
}

// complexity: 1 + if, for, range, case y comm-clause (sin default), && y ||.
// Incluye las funciones literales anidadas.
func complexity(fn *ast.FuncDecl) int {
	c := 1
	ast.Inspect(fn, func(n ast.Node) bool {
		if decisionPoint(n) {
			c++
		}
		return true
	})
	return c
}

func decisionPoint(n ast.Node) bool {
	switch x := n.(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
		return true
	case *ast.CaseClause:
		return x.List != nil
	case *ast.CommClause:
		return x.Comm != nil
	case *ast.BinaryExpr:
		return x.Op == token.LAND || x.Op == token.LOR
	}
	return false
}

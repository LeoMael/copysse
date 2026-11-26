package main

import (
	"go/ast"
	"strings"
)

// testHookSuffix marca los ganchos de las pruebas (p. ej.
// secret.CheapScryptForTests, que baja el coste de scrypt).
const testHookSuffix = "ForTests"

// checkTestHooks: un gancho de las pruebas solo se usa desde un _test.go.
// archcheck solo lee archivos sin _test, así que cualquier uso que vea aquí
// es un incumplimiento; la declaración del gancho no cuenta.
func checkTestHooks(p *project) []Violation {
	var out []Violation
	for _, src := range p.files {
		decl := map[*ast.Ident]bool{}
		for _, fn := range funcDecls(src.file) {
			decl[fn.Name] = true
		}
		ast.Inspect(src.file, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if ok && !decl[id] && strings.HasSuffix(id.Name, testHookSuffix) && id.Name != testHookSuffix {
				out = append(out, newViolation(ruleTestHook, src.rel, p.line(id.Pos()), 0, 0,
					id.Name+" es un gancho de las pruebas: solo se usa desde un _test.go"))
			}
			return true
		})
	}
	return out
}

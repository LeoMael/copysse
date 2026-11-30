package app

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// cliRe: una orden de copysse («copysse server …») o una opción (--x).
var cliRe = regexp.MustCompile(`copysse (account|auth|doctor|ext|handoff|help|pull|push|server|session|setup|shell-init|team|ui)\b|` +
	`(^|[\s(«])--[a-z]`)

func namesCLI(s string) bool { return cliRe.MatchString(s) }

// hintCalls construyen un error con pista: el argumento que lee la app no
// nombra la CLI (los demás, sí pueden).
var hintCalls = map[string]int{"usageHint": 0, "WithSteps": 1, "app.WithSteps": 1, "hintContext": 1, "flagsError": 1}

// errorCalls construyen un error sin pista: la app lo enseña tal cual.
var errorCalls = map[string]bool{"fmt.Errorf": true, "errors.New": true, "usageError": true, "integrityError": true}

// hintDebt son los errores sin pista de otras pantallas (cuentas, sesiones,
// traspasos…): archivo → cuántos. Solo puede bajar.
var hintDebt = map[string]int{"accounts_add.go": 4, "accounts_remove.go": 1, "auth_import.go": 3, "ext_transfer.go": 1,
	"handoff_auth.go": 1, "handoff_plan.go": 1, "import_dest.go": 1, "team.go": 2}

// TestNoBareCLIErrors recorre el código en busca de errores que nombren la
// CLI sin pista (usageHint, WithSteps…): la app los enseñaría con la orden.
func TestNoBareCLIErrors(t *testing.T) {
	for _, dir := range []string{".", "../domain", "../infra/hub", "../infra/hubstate", "../infra/serverrepo"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %v %v", dir, files, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			if found := bareCLI(t, f); len(found) > hintDebt[f] {
				t.Errorf("%d errores nombran la CLI sin pista para la app (se admiten %d):\n%s", len(found), hintDebt[f],
					strings.Join(found, "\n"))
			}
		}
	}
}

func bareCLI(t *testing.T, file string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	check := func(n ast.Node) {
		if s := literals(n); namesCLI(s) {
			out = append(out, fmt.Sprintf("%s: %s", fset.Position(n.Pos()), s))
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if i, ok := hintCalls[callName(x)]; ok && i < len(x.Args) {
				check(x.Args[i])
				return false
			}
			if errorCalls[callName(x)] {
				check(x)
			}
		case *ast.KeyValueExpr: // CheckFailed{First: …}
			if id, ok := x.Key.(*ast.Ident); ok && id.Name == "First" {
				check(x.Value)
			}
		}
		return true
	})
	return out
}

func callName(c *ast.CallExpr) string {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if p, ok := f.X.(*ast.Ident); ok {
			return p.Name + "." + f.Sel.Name
		}
	}
	return ""
}

// literals son los textos literales de n, seguidos.
func literals(n ast.Node) string {
	var out strings.Builder
	ast.Inspect(n, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
			if s, err := strconv.Unquote(l.Value); err == nil {
				out.WriteString(s)
			}
		}
		return true
	})
	return out.String()
}

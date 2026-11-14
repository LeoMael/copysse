package main

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const fixture = "testdata/repo"

// runJSON ejecuta archcheck -json y decodifica el resultado.
func runJSON(t *testing.T, args ...string) (*result, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(append([]string{"-json"}, args...), &out, &errOut)
	if code == 2 {
		t.Fatalf("run %v: código 2: %s", args, errOut.String())
	}
	var r result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out.String())
	}
	return &r, code
}

func countByRuleFile(vs []Violation) map[string]int {
	got := map[string]int{}
	for _, v := range vs {
		got[v.Rule+" "+v.File]++
	}
	return got
}

// writeModule crea un módulo temporal con los archivos dados.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module example.com/tmp\n\ngo 1.22\n"
	for name, body := range files {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestFixtureViolations(t *testing.T) {
	r, code := runJSON(t, fixture)
	if code != 0 {
		t.Fatalf("modo informe debe salir con 0, salió con %d", code)
	}
	want := map[string]int{
		"cmd-io cmd/copysse/main.go":                4,
		"import internal/app/app.go":                3,
		"import internal/domain/domain.go":          3,
		"import internal/infra/fsx/fsx.go":          1,
		"complexity internal/metrics/metrics.go":    1,
		"duplication internal/tools/claude/copy.go": 1,
	}
	if got := countByRuleFile(r.Violations); !reflect.DeepEqual(got, want) {
		t.Errorf("violaciones:\n got %v\nwant %v", got, want)
	}
	if r.Summary[ruleImport] != 7 || r.Summary[ruleFuncLength] != 0 {
		t.Errorf("resumen inesperado: %v", r.Summary)
	}
	if r.Violations[0].Severity != sevHigh || r.Violations[len(r.Violations)-1].Rule != ruleDuplication {
		t.Errorf("orden por severidad incorrecto: %+v", r.Violations)
	}
}

func TestFixtureDetails(t *testing.T) {
	r, _ := runJSON(t, fixture)
	for _, v := range r.Violations {
		switch v.Rule {
		case ruleComplexity:
			if v.Value != 13 || v.Limit != maxComplexity || v.Line != 5 {
				t.Errorf("complejidad: %+v", v)
			}
		case ruleDuplication:
			if !strings.Contains(v.Detail, "internal/tools/codex/copy.go:7 glue") {
				t.Errorf("duplicación: %+v", v)
			}
		}
	}
}

func TestExitCodes(t *testing.T) {
	clean := writeModule(t, map[string]string{"a/a.go": "package a\n\nfunc A() {}\n"})
	cases := []struct {
		args []string
		want int
	}{
		{[]string{fixture}, 0},
		{[]string{"-strict", fixture}, 1},
		{[]string{"-strict", "-json", fixture}, 1},
		{[]string{"-strict", clean}, 0},
		{[]string{"-nope"}, 2},
		{[]string{"-allow", filepath.Join(clean, "no-existe.txt"), fixture}, 2},
	}
	for _, c := range cases {
		var out, errOut bytes.Buffer
		if got := run(c.args, &out, &errOut); got != c.want {
			t.Errorf("run %v = %d, want %d (%s)", c.args, got, c.want, errOut.String())
		}
	}
}

func TestForbiddenImport(t *testing.T) {
	const m = "copysse"
	cases := []struct {
		dir, imp string
		bad      bool
	}{
		{"internal/claude", "copysse/cmd/copysse", true},
		{"internal/claude", "copysse/internal/ui", true},
		{"internal/ui/widgets", "copysse/internal/ui", false},
		{"internal/ui", "copysse/internal/ui/widgets", false},
		{"cmd/copysse", "copysse/internal/ui", false},
		{"internal/app", "copysse/internal/tools/claude", true},
		{"internal/app/contracttest", "copysse/internal/tools/codex", true},
		{"internal/app", "copysse/internal/tools", false},
		{"internal/app", "copysse/internal/infra/fsx", true},
		{"internal/app", "copysse/internal/fsplan", false},
		{"internal/app/contracttest", "copysse/internal/infra/fsx", true},
		{"internal/app/contracttest", "copysse/internal/infra/installer", false},
		{"internal/present", "copysse/internal/infra/fsx", true},
		{"internal/tools/claude", "copysse/internal/infra/fsx", true},
		{"internal/tools", "copysse/internal/infra/fsx", true},
		{"internal/toolsx", "copysse/internal/infra/fsx", false},
		{"internal/infra/installer", "copysse/internal/infra/fsx", false},
		{"internal/infra/secretwrite", "copysse/internal/infra/fsx", false},
		{"internal/compose", "copysse/internal/infra/fsx", false},
		{"internal/fsplan", "io/fs", false},
		{"internal/fsplan", "time", false},
		{"internal/fsplan", "os", true},
		{"internal/fsplan", "os/exec", true},
		{"internal/fsplan", "copysse/internal/domain", true},
		{"internal/app", "os", false},
		{"internal/domain", "os/exec", true},
		{"internal/domain", "io/fs", true},
		{"internal/domain", "net/http", true},
		{"internal/domain", "path", false},
		{"internal/domain", "copysse/internal/infra/text", true},
		{"internal/domain/ids", "copysse/internal/domain", false},
		{"internal/tools/claude", "os", false},
	}
	for _, c := range cases {
		if got := forbiddenImport(c.dir, c.imp, m) != ""; got != c.bad {
			t.Errorf("forbiddenImport(%q, %q) = %v, want %v", c.dir, c.imp, got, c.bad)
		}
	}
}

func parseFunc(t *testing.T, src string) *ast.FuncDecl {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\n"+src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f.Decls[0].(*ast.FuncDecl)
}

func TestComplexity(t *testing.T) {
	cases := map[string]int{
		"func f() {}": 1,
		"func f(a, b bool) { if a && b || a {} }":                                         4,
		"func f(x int) { switch x { case 1: case 2, 3: default: } }":                      3,
		"func f(c chan int) { select { case <-c: default: } }":                            2,
		"func f(xs []int) { for range xs {}; for {}; g := func() { if true {} }; _ = g }": 4,
	}
	for src, want := range cases {
		if got := complexity(parseFunc(t, src)); got != want {
			t.Errorf("complexity(%q) = %d, want %d", src, got, want)
		}
	}
}

// funcOfLines genera una función de exactamente n líneas (func … }).
func funcOfLines(name string, n int) string {
	return "func " + name + "() {\n" + strings.Repeat("\t_ = 0\n", n-2) + "}\n"
}

func TestLengthLimits(t *testing.T) {
	head := "package a\n\n"
	ok := head + funcOfLines("Ok", maxFuncLines)
	long := head + funcOfLines("Long", maxFuncLines+1)
	fill := func(n int) string { return head + strings.Repeat("// relleno\n", n-2) }
	root := writeModule(t, map[string]string{
		"a/ok.go":   ok,
		"a/long.go": long,
		"b/max.go":  fill(maxFileLines),
		"b/big.go":  fill(maxFileLines + 1),
	})
	r, _ := runJSON(t, root)
	want := map[string]int{"func-length a/long.go": 1, "file-length b/big.go": 1}
	if got := countByRuleFile(r.Violations); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, v := range r.Violations {
		if v.Value != v.Limit+1 {
			t.Errorf("valor %d, límite %d en %s", v.Value, v.Limit, v.location())
		}
	}
}

func TestAllowlist(t *testing.T) {
	allow := filepath.Join(t.TempDir(), "allow.txt")
	body := "# comentario\n\n" +
		"cmd-io cmd/copysse/ etapa 3 la mueve a app\n" +
		"complexity internal/metrics/*.go caso de prueba\n" +
		"file-length internal/nada.go entrada sin uso\n"
	if err := os.WriteFile(allow, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	r, _ := runJSON(t, "-allow", allow, fixture)
	if r.Allowed != 5 || r.Summary[ruleCmdIO] != 0 || r.Summary[ruleComplexity] != 0 {
		t.Errorf("allowlist no aplicada: allowed=%d resumen=%v", r.Allowed, r.Summary)
	}
	if len(r.UnusedAllow) != 1 || !strings.Contains(r.UnusedAllow[0], "internal/nada.go") {
		t.Errorf("sin uso: %v", r.UnusedAllow)
	}
}

func TestAllowlistInvalid(t *testing.T) {
	for _, line := range []string{"cmd-io sin-motivo", "inventada a.go motivo", "import [ motivo"} {
		if _, err := parseAllowLine(line, 1); err == nil {
			t.Errorf("parseAllowLine(%q) debía fallar", line)
		}
	}
}

func TestShippedAllowlistIsEmpty(t *testing.T) {
	entries, err := loadAllow("allow.txt", true)
	if err != nil || len(entries) != 0 {
		t.Fatalf("allow.txt debe empezar vacío: %v, %v", entries, err)
	}
}

func TestShapeHash(t *testing.T) {
	a := parseFunc(t, "func a(x int) int { y := x + 1; return y }")
	b := parseFunc(t, "func b(p int) int { q := p + 1; return q }")
	c := parseFunc(t, "func c(x int) int { y := x - 1; return y }")
	if shapeHash(a) != shapeHash(b) {
		t.Error("renombrar identificadores no debe cambiar el hash")
	}
	if shapeHash(a) == shapeHash(c) {
		t.Error("cambiar un operador debe cambiar el hash")
	}
}

func TestHumanOutput(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{fixture}, &out, &errOut); code != 0 {
		t.Fatalf("código %d: %s", code, errOut.String())
	}
	s := out.String()
	for _, want := range []string{"SEVERIDAD", "cmd/copysse/main.go:11", "13/12", "Resumen: 13 violaciones"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q en:\n%s", want, s)
		}
	}
	if strings.Index(s, "alta") > strings.Index(s, "media") {
		t.Error("las violaciones altas deben ir primero")
	}
}

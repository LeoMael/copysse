package main

import (
	"reflect"
	"testing"
)

func TestCaseClashes(t *testing.T) {
	cases := []struct {
		name  string
		paths []string
		want  []string // archivos con violación
	}{
		{"el choque original", []string{"s/HandoffForm.tsx", "s/handoffForm.ts", "s/useHandoffForm.ts"}, []string{"s/handoffForm.ts"}},
		{"misma ruta", []string{"a/README.md", "a/readme.md"}, []string{"a/readme.md"}},
		{"misma carpeta", []string{"a/Foo", "a/Foo/x.go", "a/foo", "a/foo/y.go"}, []string{"a/foo"}},
		{"pruebas", []string{"a/Foo.test.tsx", "a/foo.test.ts"}, []string{"a/foo.test.ts"}},
		{"index de una carpeta", []string{"a/Foo.tsx", "a/foo", "a/foo/index.ts"}, []string{"a/foo/index.ts"}},
		{"declaraciones", []string{"w/App.js", "w/app.d.ts"}, []string{"w/app.d.ts"}},
		{"mismas mayúsculas", []string{"w/App.js", "w/App.d.ts", "a/foo.ts", "a/foo/index.ts"}, nil},
		{"otra carpeta", []string{"a/Foo.tsx", "b/foo.ts"}, nil},
		{"sin import sin extensión", []string{"a/Foo.go", "a/foo.md", "a/foo.ts"}, nil},
	}
	for _, c := range cases {
		var got []string
		for _, v := range caseClashes(c.paths) {
			got = append(got, v.File)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// Mira también lo que no es Go y testdata, pero no lo que git no sigue.
func TestCaseClashInTree(t *testing.T) {
	root := writeModule(t, map[string]string{
		"a/a.go":                     "package a\n",
		"web/src/Form.tsx":           "",
		"web/src/form.ts":            "",
		"a/testdata/Case.ts":         "",
		"a/testdata/case.js":         "",
		"web/node_modules/x/Case.ts": "",
		"web/node_modules/x/case.js": "",
		"web/dist/Case.ts":           "",
		"web/dist/case.js":           "",
	})
	r, code := runJSON(t, "-strict", root)
	want := map[string]int{"case-clash web/src/form.ts": 1, "case-clash a/testdata/case.js": 1}
	if got := countByRuleFile(r.Violations); code != 1 || !reflect.DeepEqual(got, want) {
		t.Fatalf("código %d, got %v, want %v", code, got, want)
	}
	if v := r.Violations[0]; v.Severity != sevHigh {
		t.Fatalf("violación: %+v", v)
	}
}

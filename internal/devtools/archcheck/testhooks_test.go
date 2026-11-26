package main

import "testing"

// Un gancho …ForTests solo se usa en un _test.go: su declaración y los usos
// en pruebas no cuentan; cualquier otro uso es una violación alta.
func TestTestHooks(t *testing.T) {
	root := writeModule(t, map[string]string{
		"internal/secret/cost.go":      "package secret\n\nfunc CheapForTests() {}\n",
		"internal/secret/cost_test.go": "package secret\n\nfunc init() { CheapForTests() }\n",
		"internal/app/use.go":          "package app\n\nimport \"example.com/tmp/internal/secret\"\n\nfunc Init() { secret.CheapForTests() }\n",
		"internal/app/name.go":         "package app\n\nvar ForTests = 1\n",
	})
	r, code := runJSON(t, "-strict", root)
	got := countByRuleFile(r.Violations)
	if code != 1 || got["test-hook internal/app/use.go"] != 1 || len(r.Violations) != 1 {
		t.Fatalf("código %d, violaciones %v", code, got)
	}
	if v := r.Violations[0]; v.Severity != sevHigh || v.Line != 5 {
		t.Fatalf("violación: %+v", v)
	}
}

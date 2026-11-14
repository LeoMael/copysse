package main

import (
	"reflect"
	"testing"
)

// TestSkipsThirdPartyAndBuildDirs: el código Go que traen node_modules,
// vendor, dist o carpetas ocultas no es del módulo y no cuenta.
func TestSkipsThirdPartyAndBuildDirs(t *testing.T) {
	long := "package a\n\n" + funcOfLines("Long", maxFuncLines+1)
	root := writeModule(t, map[string]string{
		"a/long.go": long,
		"desktop/frontend/node_modules/flatted/golang/pkg/flatted/flatted.go": long,
		"vendor/x/long.go":           long,
		"desktop/frontend/dist/x.go": long,
		".cache/x/long.go":           long,
		"internal/node_modules/x.go": long,
	})
	r, _ := runJSON(t, root)
	want := map[string]int{"func-length a/long.go": 1}
	if got := countByRuleFile(r.Violations); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

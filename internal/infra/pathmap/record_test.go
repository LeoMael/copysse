package pathmap

import "testing"

func TestFilterRecords(t *testing.T) {
	bad := 0
	f := FilterRecords(func(rec map[string]any) bool {
		_, ok := rec["x"]
		delete(rec, "x")
		return ok
	}, func() { bad++ })
	for in, want := range map[string]string{`{"a": 1.50}`: `{"a": 1.50}`, `{"x":1,"a":10000000000000000000,"b":"<"}`: `{"a":10000000000000000000,"b":"<"}`,
		"": "", "  ": "  "} {
		if got := f([]byte(in)); got == nil || string(got) != want {
			t.Errorf("%q → %q", in, got)
		}
	}
	lines := []string{`{"a":`, `[1]`, `"t"`, `no es json`, `{}{}`, `{"a":1}x`}
	for _, l := range lines {
		if got := f([]byte(l)); got != nil {
			t.Errorf("%q → %q", l, got)
		}
	}
	if bad != len(lines) {
		t.Errorf("bad = %d", bad)
	}
}

func TestDeleteKeysAndWalk(t *testing.T) {
	v := map[string]any{"k": 1, "in": []any{map[string]any{"k": 2, "z": 3}}, "skip": map[string]any{"k": 4}}
	is := func(want string) func(string) bool { return func(k string) bool { return k == want } }
	if n := DeleteKeys(v, is("k"), is("skip")); n != 2 || v["skip"].(map[string]any)["k"] != 4 {
		t.Errorf("%d %v", n, v)
	}
	n := 0
	WalkObjects(v, func(o map[string]any) bool { n++; return true })
	if n != 3 {
		t.Errorf("%d objetos", n)
	}
	WalkObjects(v, func(map[string]any) bool { n = 0; return false })
	if n != 0 {
		t.Error("entró")
	}
}

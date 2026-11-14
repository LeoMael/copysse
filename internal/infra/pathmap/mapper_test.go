package pathmap

import "testing"

func TestNewSinglePair(t *testing.T) {
	tests := []struct {
		name     string
		src, dst string
		in, want string
		ok       bool
	}{
		{"unix a unix exacto", "/home/a/repo", "/srv/b", "/home/a/repo", "/srv/b", true},
		{"unix a unix sub", "/home/a/repo", "/srv/b", "/home/a/repo/src/x", "/srv/b/src/x", true},
		{"unix límite", "/a/b", "/x", "/a/bc", "", false},
		{"unix límite sub", "/a/b", "/x", "/a/bc/d", "", false},
		{"unix fuera", "/a/b", "/x", "/a", "", false},
		{"unix vacío", "/a/b", "/x", "", "", false},
		{"unix relativo", "/a/b", "/x", "a/b", "", false},
		{"unix separador final en raíces", "/a/b/", "/x/", "/a/b/c", "/x/c", true},
		{"unix separador final exacto", "/a/b/", "/x/", "/a/b", "/x", true},
		{"unix case-sensitive", "/a/b", "/x", "/A/b", "", false},
		{"unix barra invertida es carácter", "/a/b", `C:\x`, `/a/b/c\d`, `C:\x\c\d`, true},
		{"unix a windows", "/home/a/repo", `C:\Users\b\repo`, "/home/a/repo/src", `C:\Users\b\repo\src`, true},
		{"unix a windows exacto", "/home/a/repo", `C:\Users\b\repo`, "/home/a/repo", `C:\Users\b\repo`, true},
		{"unix a windows profundo", "/home/a/repo", `C:\Users\b\repo\`, "/home/a/repo/a/b/c.go", `C:\Users\b\repo\a\b\c.go`, true},
		{"windows a unix", `C:\Users\b\repo`, "/home/a/repo", `C:\Users\b\repo\src\x`, "/home/a/repo/src/x", true},
		{"windows a unix exacto", `C:\Users\b\repo`, "/home/a/repo", `C:\Users\b\repo`, "/home/a/repo", true},
		{"windows unidad minúscula", `C:\Users\b\repo`, "/r", `c:\Users\b\repo\src`, "/r/src", true},
		{"windows prefijo sin mayúsculas", `C:\Users\b\repo`, "/r", `C:\users\B\REPO\Src`, "/r/Src", true},
		{"windows barras mixtas", `C:\Users\b\repo`, "/r", `C:/Users/b/repo/src\y`, "/r/src/y", true},
		{"windows límite", `C:\a\b`, "/r", `C:\a\bc`, "", false},
		{"windows otra unidad", `C:\a`, "/r", `D:\a`, "", false},
		{"windows a windows", `C:\a`, `D:\b\`, `C:\a\x\y`, `D:\b\x\y`, true},
		{"raíz de unidad origen", `C:\`, "/mnt/c", `C:\Users`, "/mnt/c/Users", true},
		{"raíz de unidad destino exacto", "/mnt/c", `C:\`, "/mnt/c", `C:\`, true},
		{"raíz de unidad destino sub", "/mnt/c", `C:\`, "/mnt/c/x", `C:\x`, true},
		{"raíz unix origen", "/", "/r", "/x/y", "/r/x/y", true},
		{"raíz unix no casa windows", "/", "/r", `C:\x`, "", false},
		{"raíz unix destino exacto", "/r", "/", "/r", "/", true},
		{"raíz unix destino sub", "/r", "/", "/r/x", "/x", true},
		{"unix no casa windows", "/a", "/b", `C:\a`, "", false},
		{"UNC a unix", `\\srv\share\p`, "/p", `\\SRV\share\p\x`, "/p/x", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := New(Pair{tt.src, tt.dst})(tt.in)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("New(%q→%q)(%q) = (%q,%v), want (%q,%v)", tt.src, tt.dst, tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestNewFirstMatchWins(t *testing.T) {
	m := New(Pair{"/a/proj/sub", "/b/elsewhere"}, Pair{"/a/proj", "/b/proj"})
	cases := map[string]string{
		"/a/proj/sub":   "/b/elsewhere",
		"/a/proj/sub/x": "/b/elsewhere/x",
		"/a/proj/other": "/b/proj/other",
	}
	for in, want := range cases {
		if got, ok := m(in); !ok || got != want {
			t.Errorf("m(%q) = %q %v, want %q", in, got, ok, want)
		}
	}
	if _, ok := m("/z"); ok {
		t.Error("/z no debería casar")
	}
}

func TestNewEmptyPairs(t *testing.T) {
	if _, ok := New()("/a"); ok {
		t.Error("sin reglas no debería casar")
	}
	if _, ok := New(Pair{"", "/x"})("/a"); ok {
		t.Error("From vacío no debería casar")
	}
	if _, ok := New(Pair{"/a", ""})("/a"); ok {
		t.Error("To vacío no debería casar")
	}
}

func TestNewFileURI(t *testing.T) {
	cases := []struct {
		from, to, in, want string
		ok                 bool
	}{
		{"/a/proj", "/b/n", "file:///a/proj/sub", "file:///b/n/sub", true},
		{"/a/proj", `C:\w\p`, "file:///a/proj/sub", "file:///C:/w/p/sub", true},
		{`C:\w\p`, "/a/proj", "file:///C:/w/p/sub", "file:///a/proj/sub", true},
		{`C:\w\p`, "/a/proj", "file:///c:/W/P", "file:///a/proj", true},
		{"/mnt/c", `C:\`, "file:///mnt/c", "file:///C:/", true},
		{"/a/proj", "/b", "file:///a/projX", "", false},
		{"/a/proj", "/b", "file://", "", false},
		{"file:///a/proj", "file:///b", "/a/proj/x", "/b/x", true},
	}
	for _, c := range cases {
		got, ok := New(Pair{c.from, c.to})(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("New(%q→%q)(%q) = (%q,%v), want (%q,%v)", c.from, c.to, c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestEqualPath(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"/a/b", "/a/b", true},
		{"/a/b/", "/a/b", true},
		{"/a/B", "/a/b", false},
		{"/", "/", true},
		{"", "/", false},
		{"", "", true},
		{`C:\Users\X`, `c:/users/x/`, true},
		{`C:\Users\X`, `C:\Users\Y`, false},
		{`C:\`, `c:`, true},
		{`C:\a`, "/a", false},
	}
	for _, c := range cases {
		if got := EqualPath(c.a, c.b); got != c.want {
			t.Errorf("EqualPath(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

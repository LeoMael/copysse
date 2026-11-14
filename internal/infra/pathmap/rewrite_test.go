package pathmap

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

var topCwd = []KeyPath{{"cwd"}}

// codexPaths reproduce las rutas de clave de los rollouts de Codex.
var codexPaths = []KeyPath{
	{"payload", "cwd"},
	{"payload", "runtime_workspace_roots", "*"},
	{"payload", "sandbox_policy", "writable_roots", "*"},
	{"payload", "permission_profile", "file_system", "entries", "*", "path", "path"},
	{"payload", "item", "cwd"},
}

func mapTo(v string) Mapper { return func(string) (string, bool) { return v, true } }

func TestRewriteLineTopLevel(t *testing.T) {
	m := New(Pair{"/home/a/repo", "/srv/b/repo"})
	tests := []struct {
		name, in, want string
		changed        bool
		wantErr        bool
	}{
		{"clave primera", `{"cwd":"/home/a/repo","type":"user","x":1}`, `{"cwd":"/srv/b/repo","type":"user","x":1}`, true, false},
		{"clave en medio", `{"type":"user","cwd":"/home/a/repo/src","x":1}`, `{"type":"user","cwd":"/srv/b/repo/src","x":1}`, true, false},
		{"clave última", `{"type":"user","x":[1,2],"cwd":"/home/a/repo"}`, `{"type":"user","x":[1,2],"cwd":"/srv/b/repo"}`, true, false},
		{"espacios preservados", `{ "a" : 1 ,  "cwd"  :   "/home/a/repo"  , "b": {"c": "d"} }`, `{ "a" : 1 ,  "cwd"  :   "/srv/b/repo"  , "b": {"c": "d"} }`, true, false},
		{"anidado intacto", `{"message":{"cwd":"/home/a/repo","content":[{"cwd":"/home/a/repo"}]}}`, `{"message":{"cwd":"/home/a/repo","content":[{"cwd":"/home/a/repo"}]}}`, false, false},
		{"anidado intacto y raíz cambiada", `{"message":{"cwd":"/home/a/repo"},"cwd":"/home/a/repo"}`, `{"message":{"cwd":"/home/a/repo"},"cwd":"/srv/b/repo"}`, true, false},
		{"número", `{"cwd":42,"type":"x"}`, `{"cwd":42,"type":"x"}`, false, false},
		{"null", `{"cwd":null}`, `{"cwd":null}`, false, false},
		{"objeto", `{"cwd":{"cwd":"/home/a/repo"}}`, `{"cwd":{"cwd":"/home/a/repo"}}`, false, false},
		{"sin clave", `{"type":"summary","summary":"hola"}`, `{"type":"summary","summary":"hola"}`, false, false},
		{"fuera de la raíz", `{"cwd":"/home/a/other"}`, `{"cwd":"/home/a/other"}`, false, false},
		{"límite de componente", `{"cwd":"/home/a/repository"}`, `{"cwd":"/home/a/repository"}`, false, false},
		{"escapes preservados", `{"t":"comillas \" barra \\ e\u00e9 ñandú 日本 \/ \n <b>&","cwd":"/home/a/repo","u":"\ud83d\ude00 😀"}`,
			`{"t":"comillas \" barra \\ e\u00e9 ñandú 日本 \/ \n <b>&","cwd":"/srv/b/repo","u":"\ud83d\ude00 😀"}`, true, false},
		{"clave con escapes", `{"c\u0077d":"/home/a/repo"}`, `{"c\u0077d":"/srv/b/repo"}`, true, false},
		{"claves duplicadas", `{"cwd":"/home/a/repo","x":1,"cwd":"/home/a/repo/z"}`, `{"cwd":"/srv/b/repo","x":1,"cwd":"/srv/b/repo/z"}`, true, false},
		{"array en la raíz", `[{"cwd":"/home/a/repo"}]`, `[{"cwd":"/home/a/repo"}]`, false, false},
		{"string en la raíz", `"cwd"`, `"cwd"`, false, false},
		{"vacía", ``, ``, false, false},
		{"en blanco", "  \t ", "  \t ", false, false},
		{"inválido", `{"cwd":"/home/a/repo"`, `{"cwd":"/home/a/repo"`, false, true},
		{"basura tras el objeto", `{"cwd":"/home/a/repo"} x`, `{"cwd":"/home/a/repo"} x`, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, changed, err := RewriteLine([]byte(tt.in), topCwd, m)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if changed != tt.changed || string(out) != tt.want {
				t.Errorf("out = %s (%v), want %s (%v)", out, changed, tt.want, tt.changed)
			}
		})
	}
}

func TestRewriteLineEncodesSpecialChars(t *testing.T) {
	nv := `C:\Users\b "q" <x>&ñ`
	out, changed, err := RewriteLine([]byte(`{"a":"é","cwd":"x"}`), topCwd, mapTo(nv))
	if err != nil || !changed {
		t.Fatalf("err=%v changed=%v", err, changed)
	}
	if want := `{"a":"é","cwd":"C:\\Users\\b \"q\" <x>&ñ"}`; string(out) != want {
		t.Fatalf("out = %s, want %s", out, want)
	}
	var v map[string]string
	if err := json.Unmarshal(out, &v); err != nil || v["cwd"] != nv {
		t.Fatalf("decodificado %q, err %v", v["cwd"], err)
	}
}

func TestRewriteLineSameValueOrNilMapper(t *testing.T) {
	in := []byte(`{"cwd":"/x"}`)
	if out, changed, err := RewriteLine(in, topCwd, mapTo("/x")); err != nil || changed || !bytes.Equal(out, in) {
		t.Fatalf("mismo valor: out=%s changed=%v err=%v", out, changed, err)
	}
	if out, changed, err := RewriteLine(in, topCwd, nil); err != nil || changed || !bytes.Equal(out, in) {
		t.Fatalf("mapper nil: out=%s changed=%v err=%v", out, changed, err)
	}
	if out, changed, err := RewriteLine(in, nil, mapTo("/y")); err != nil || changed || !bytes.Equal(out, in) {
		t.Fatalf("sin rutas: out=%s changed=%v err=%v", out, changed, err)
	}
}

func TestRewriteLineNestedAndArrays(t *testing.T) {
	m := New(Pair{"/a/proj", "/b/nuevo"})
	in := `{"type":"turn_context", "payload":{"cwd":"/a/proj","x":"/a/proj","sandbox_policy":{"writable_roots":["/a/proj/sub","/a/projX","/tmp"]},` +
		`"permission_profile":{"file_system":{"entries":[{"path":{"path":"/a/proj"}},{"path":{"kind":"x"}},{"path":{"path":7}}]}}}}`
	want := `{"type":"turn_context", "payload":{"cwd":"/b/nuevo","x":"/a/proj","sandbox_policy":{"writable_roots":["/b/nuevo/sub","/a/projX","/tmp"]},` +
		`"permission_profile":{"file_system":{"entries":[{"path":{"path":"/b/nuevo"}},{"path":{"kind":"x"}},{"path":{"path":7}}]}}}}`
	out, changed, err := RewriteLine([]byte(in), codexPaths, m)
	if err != nil || !changed || string(out) != want {
		t.Fatalf("got %s (%v, %v)\nwant %s", out, changed, err, want)
	}
	// "*" solo vale en arrays: un objeto con la clave no se recorre.
	in = `{"payload":{"runtime_workspace_roots":{"a":"/a/proj"}}}`
	if out, changed, _ := RewriteLine([]byte(in), codexPaths, m); changed || string(out) != in {
		t.Errorf("objeto en lugar de array: %s", out)
	}
}

func TestRewriteLineFileURI(t *testing.T) {
	in := `{"type":"event_msg","payload":{"type":"item_completed","item":{"cwd":"file:///a/proj/sub","command":["ls","/a/proj"]}}}`
	out, changed, err := RewriteLine([]byte(in), codexPaths, New(Pair{"/a/proj", "/b/nuevo"}))
	if err != nil || !changed || !strings.Contains(string(out), `"cwd":"file:///b/nuevo/sub"`) || !strings.Contains(string(out), `["ls","/a/proj"]`) {
		t.Errorf("URI: %s %v", out, err)
	}
	out, _, _ = RewriteLine([]byte(in), codexPaths, New(Pair{"/a/proj", `C:\w\p`}))
	if !strings.Contains(string(out), `"cwd":"file:///C:/w/p/sub"`) {
		t.Errorf("URI a Windows: %s", out)
	}
}

func TestRewriteLineUnchangedCases(t *testing.T) {
	m := New(Pair{"/a/proj", "/b"})
	for _, l := range []string{`{"payload":{"cwd":"/otra"}}`, `[1,2]`, `"x"`, ``, `   `, `{"payload":null}`, `{"payload":[{"cwd":"/a/proj"}]}`} {
		if o, changed, err := RewriteLine([]byte(l), codexPaths, m); err != nil || changed || string(o) != l {
			t.Errorf("RewriteLine(%q) = %q %v %v", l, o, changed, err)
		}
	}
	if _, _, err := RewriteLine([]byte(`{"payload":`), codexPaths, m); err == nil {
		t.Error("JSON inválido debería dar error")
	}
}

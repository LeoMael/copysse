package extkit

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantErr error
		keys    []string
		body    string
	}{
		{"normal", "---\nname: x\ndescription: d\n---\ncuerpo\n", nil, []string{"name", "description"}, "cuerpo\n"},
		{"sin frontmatter", "# Título\ntexto\n", nil, nil, "# Título\ntexto\n"},
		{"vacío", "", nil, nil, ""},
		{"CRLF", "---\r\nname: x\r\n---\r\ncuerpo", nil, []string{"name"}, "cuerpo"},
		{"BOM", "\xef\xbb\xbf---\nname: x\n---\nb", nil, []string{"name"}, "b"},
		{"frontmatter vacío", "---\n---\ncuerpo", nil, nil, "cuerpo"},
		{"solo comentarios", "---\n# nada\n---\nb", nil, nil, "b"},
		{"cierre con puntos", "---\na: 1\n...\nb", ErrFrontmatterUnclosed, nil, ""},
		{"apertura con un espacio raro", "---\u00a0\na: 1\n---\nb", ErrFrontmatterInvalid, nil, ""},
		{"cuerpo con ---", "---\na: 1\n---\nx\n---\ny\n", nil, []string{"a"}, "x\n---\ny\n"},
		{"sin cerrar", "---\nname: x\ncuerpo", ErrFrontmatterUnclosed, nil, ""},
		{"solo apertura", "---\n", ErrFrontmatterUnclosed, nil, ""},
		{"apertura sin salto", "---", ErrFrontmatterUnclosed, nil, ""},
		{"YAML roto", "---\na: [1, 2\n---\nb", ErrFrontmatterInvalid, nil, ""},
		{"no es mapa", "---\n- a\n- b\n---\nb", ErrFrontmatterInvalid, nil, ""},
		{"escalar", "---\njusttext\n---\nb", ErrFrontmatterInvalid, nil, ""},
		{"no empieza en la línea 1", "\n---\na: 1\n---\nb", nil, nil, "\n---\na: 1\n---\nb"},
		{"enorme", "---\na: " + strings.Repeat("x", 70<<10) + "\n---\nb", ErrFrontmatterInvalid, nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fm, body, err := Parse([]byte(c.in))
			if c.wantErr != nil {
				if !errors.Is(err, c.wantErr) {
					t.Fatalf("err = %v, se esperaba %v", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got := strings.Join(fm.Keys(), ","); got != strings.Join(c.keys, ",") {
				t.Errorf("claves = %q, se esperaba %q", got, c.keys)
			}
			if string(body) != c.body {
				t.Errorf("cuerpo = %q, se esperaba %q", body, c.body)
			}
		})
	}
}

func TestFrontmatterAccessors(t *testing.T) {
	fm, _, err := Parse([]byte("---\nname: x\nallowed-tools:\n  - Read\n  - Bash\nn: 3\nflag: true\n---\n"))
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := fm.Get("name"); !ok || v != "x" {
		t.Errorf("Get(name) = %q, %v", v, ok)
	}
	if v, ok := fm.Get("n"); !ok || v != "3" {
		t.Errorf("Get(n) = %q, %v", v, ok)
	}
	if _, ok := fm.Get("allowed-tools"); ok {
		t.Error("Get de una lista debe dar ok=false")
	}
	if !fm.Has("allowed-tools") || fm.Has("nope") {
		t.Error("Has incorrecto")
	}
	m, err := fm.Map()
	if err != nil || len(m["allowed-tools"].([]any)) != 2 {
		t.Errorf("Map = %v, %v", m, err)
	}
	fm.Set("name", "y")
	fm.Set("extra", "z")
	fm.Delete("n")
	fm.Delete("no-existe")
	if got := strings.Join(fm.Keys(), ","); got != "name,allowed-tools,flag,extra" {
		t.Errorf("claves tras editar = %q", got)
	}
}

func TestRenderRoundTripKeepsUnknownKeys(t *testing.T) {
	in := "---\nname: x\n# comentario\ncustom-key:\n  nested: [1, 2]\nmodel: opus\n---\ncuerpo\n"
	fm, body, err := Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	fm.Set("name", "nuevo")
	out, err := Render(fm, body)
	if err != nil {
		t.Fatal(err)
	}
	fm2, body2, err := Parse(out)
	if err != nil {
		t.Fatalf("lo renderizado no se vuelve a leer: %v\n%s", err, out)
	}
	if got := strings.Join(fm2.Keys(), ","); got != "name,custom-key,model" {
		t.Errorf("claves = %q", got)
	}
	if v, _ := fm2.Get("name"); v != "nuevo" {
		t.Errorf("name = %q", v)
	}
	if string(body2) != "cuerpo\n" {
		t.Errorf("cuerpo = %q", body2)
	}
	if !strings.Contains(string(out), "# comentario") || !strings.Contains(string(out), "nested") {
		t.Errorf("se perdió contenido desconocido:\n%s", out)
	}
}

func TestRenderEmptyFrontmatter(t *testing.T) {
	out, err := Render(NewFrontmatter(), []byte("solo cuerpo"))
	if err != nil || string(out) != "solo cuerpo" {
		t.Errorf("Render vacío = %q, %v", out, err)
	}
	out, err = Render(nil, []byte("x"))
	if err != nil || string(out) != "x" {
		t.Errorf("Render(nil) = %q, %v", out, err)
	}
	fm := NewFrontmatter()
	fm.Set("description", "con: dos puntos")
	out, err = Render(fm, []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	fm2, _, err := Parse(out)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if v, _ := fm2.Get("description"); v != "con: dos puntos" {
		t.Errorf("description = %q\n%s", v, out)
	}
}

package extkit

import (
	"errors"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func TestRunsCode(t *testing.T) {
	cases := []struct {
		name  string
		files []domain.PayloadFile
		want  bool
	}{
		{"solo markdown", []domain.PayloadFile{pf("SKILL.md", "x", 0o644), pf("ref/a.md", "y", 0o644)}, false},
		{"carpeta scripts", []domain.PayloadFile{pf("scripts/leeme.txt", "x", 0o644)}, true},
		{"bit de ejecución", []domain.PayloadFile{pf("bin/tool", "x", 0o755)}, true},
		{"extensión de script", []domain.PayloadFile{pf("util/run.PY", "x", 0o644)}, true},
		{"scripts anidado no cuenta", []domain.PayloadFile{pf("docs/scripts/a.txt", "x", 0o644)}, false},
		{"sin archivos", nil, false},
	}
	for _, c := range cases {
		if got := RunsCode(c.files); got != c.want {
			t.Errorf("%s: RunsCode = %v, se espera %v", c.name, got, c.want)
		}
	}
}

func TestCleanTree(t *testing.T) {
	in := []domain.PayloadFile{pf("SKILL.md", "a", 0o600), pf("run.sh", "b", 0o700), pf(".DS_Store", "x", 0o644)}
	out, err := CleanTree(in)
	if err != nil || len(out) != 2 {
		t.Fatalf("CleanTree = %+v, %v", out, err)
	}
	if out[0].Mode != 0o644 || out[1].Mode != 0o755 {
		t.Errorf("modos = %o, %o", out[0].Mode, out[1].Mode)
	}
	out[0].Data[0] = 'Z'
	if string(in[0].Data) != "a" {
		t.Error("CleanTree no debe compartir bytes con la carga original")
	}
	for name, bad := range map[string][]domain.PayloadFile{
		"sale de la carpeta": {pf("../x", "a", 0o644)},
		"absoluta":           {pf("/etc/passwd", "a", 0o644)},
		"repetida":           {pf("A.md", "a", 0o644), pf("a.MD", "b", 0o644)},
		"archivo y carpeta":  {pf("a", "x", 0o644), pf("a/b", "y", 0o644)},
	} {
		if _, err := CleanTree(bad); !errors.Is(err, ErrInvalidName) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestFindersAndFilters(t *testing.T) {
	files := []domain.PayloadFile{pf("a", "1", 0o644), pf("b/c", "2", 0o644)}
	if FileIndex(files, "b/c") != 1 || FileIndex(files, "zz") != -1 {
		t.Error("FileIndex")
	}
	if f, ok := FindFile(files, "a"); !ok || string(f.Data) != "1" {
		t.Error("FindFile")
	}
	if _, ok := FindFile(files, "nada"); ok {
		t.Error("FindFile inexistente")
	}
	if !Wanted(nil, "x") || !Wanted([]string{"x", "y"}, "y") || Wanted([]string{"x"}, "y") {
		t.Error("Wanted")
	}
}

func TestDescriptionAndUnknownKeys(t *testing.T) {
	data := []byte("---\ndescription:  hace cosas \nmodel: x\nname: n\nzeta: 1\n---\ncuerpo\n")
	if d, err := Description(data); err != nil || d != "hace cosas" {
		t.Errorf("Description = %q, %v", d, err)
	}
	if d, err := Description([]byte("sin frontmatter\n")); err != nil || d != "" {
		t.Errorf("sin frontmatter = %q, %v", d, err)
	}
	if _, err := Description([]byte("---\nroto: [x\n---\n")); err == nil {
		t.Error("un frontmatter roto debe fallar")
	}
	fm, _, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	got := UnknownKeys(fm, map[string]bool{"name": true, "description": true})
	if strings.Join(got, ",") != "model,zeta" {
		t.Errorf("UnknownKeys = %v", got)
	}
}

package extkit

import (
	"slices"
	"strings"
	"testing"

	"copysse/internal/domain"
)

func file(p, data string) domain.PayloadFile {
	return domain.PayloadFile{Path: p, Mode: 0o644, Data: []byte(data)}
}

func TestCodeHints(t *testing.T) {
	for name, c := range map[string]struct {
		files []domain.PayloadFile
		want  []string
	}{
		"nada":           {[]domain.PayloadFile{file("SKILL.md", "---\nname: x\n---\nusa `ls` y ! nada")}, nil},
		"scripts":        {[]domain.PayloadFile{file("scripts/a", ""), file("b.PY", ""), file("hooks/c", ""), file("d.txt", "")}, []string{"script scripts/a", "script b.PY", "script hooks/c"}},
		"ejecutable":     {[]domain.PayloadFile{{Path: "bin", Mode: 0o755}}, []string{"script bin"}},
		"permisos":       {[]domain.PayloadFile{file("SKILL.md", "---\nallowed-tools:\n - Bash\n---\n")}, []string{"allowed-tools: [Bash]"}},
		"en línea":       {[]domain.PayloadFile{file("a.md", "x !`rm -rf /` y\n```!\nls\n```\n")}, []string{"orden rm -rf /", "orden un bloque de órdenes de a.md"}},
		"encabezado mal": {[]domain.PayloadFile{file("a.md", "---\nhooks: [\n---\n")}, []string{"a.md: encabezado que no se puede leer"}},
	} {
		if got := CodeHints(c.files); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, quiero %q", name, got, c.want)
		}
	}
	var many []domain.PayloadFile
	for range 20 {
		many = append(many, file("x.sh", ""))
	}
	if got := CodeHints(many); len(got) != maxCodeHints+1 || got[maxCodeHints] != "y 12 más" {
		t.Errorf("muchos: %q", got)
	}
	long := CodeHints([]domain.PayloadFile{file("a.md", "!`"+strings.Repeat("x", 500)+"`")})
	if len([]rune(long[0])) > maxHintedValue+10 {
		t.Errorf("largo: %d", len(long[0]))
	}
	if TreeSize([]domain.PayloadFile{file("a", "12"), file("b", "345")}) != 5 {
		t.Error("TreeSize")
	}
}

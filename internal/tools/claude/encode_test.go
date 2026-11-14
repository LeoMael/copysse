package claude

import (
	"strings"
	"testing"
)

func TestEncodeProjectDir(t *testing.T) {
	casos := []struct {
		in, want string
	}{
		// Casos con la forma de los reales de ~/.claude/projects.
		{"/home/u/Projects/CLAUDE_COPY", "-home-u-Projects-CLAUDE-COPY"},
		{"/home/u/TESIS/Borrador_de_tesis", "-home-u-TESIS-Borrador-de-tesis"},
		// "ñ" es una sola unidad UTF-16 (aunque ocupe 2 bytes en UTF-8).
		{"/home/año", "-home-a-o"},
		{"/tmp/café ñandú", "-tmp-caf---and-"},
		// Un emoji está fuera del plano básico: dos unidades UTF-16, "--".
		{"/x/😀y", "-x---y"},
		// Rutas de Windows.
		{`C:\Users\me\repo`, "C--Users-me-repo"},
		{"C:/Users/me/repo", "C--Users-me-repo"},
		{"", ""},
		{"abcXYZ019", "abcXYZ019"},
		{"a.b-c d", "a-b-c-d"},
	}
	for _, c := range casos {
		got, tooLong := encodeProjectDir(c.in)
		if got != c.want {
			t.Errorf("encodeProjectDir(%q) = %q, se esperaba %q", c.in, got, c.want)
		}
		if tooLong {
			t.Errorf("encodeProjectDir(%q): tooLong inesperado", c.in)
		}
	}
}
func TestEncodeProjectDirTooLong(t *testing.T) {
	p200 := "/" + strings.Repeat("a", 199)
	if got, tooLong := encodeProjectDir(p200); len(got) != 200 || tooLong {
		t.Errorf("200 caracteres: len=%d tooLong=%v, se esperaba 200 y false", len(got), tooLong)
	}
	p201 := "/" + strings.Repeat("a", 200)
	if got, tooLong := encodeProjectDir(p201); len(got) != 201 || !tooLong {
		t.Errorf("201 caracteres: len=%d tooLong=%v, se esperaba 201 y true", len(got), tooLong)
	}
	// El límite se cuenta en unidades UTF-16 del resultado: 100 emojis = 200.
	if got, tooLong := encodeProjectDir(strings.Repeat("😀", 100)); len(got) != 200 || tooLong {
		t.Errorf("100 emojis: len=%d tooLong=%v", len(got), tooLong)
	}
	if _, tooLong := encodeProjectDir(strings.Repeat("😀", 100) + "x"); !tooLong {
		t.Errorf("100 emojis + 1: se esperaba tooLong")
	}
}

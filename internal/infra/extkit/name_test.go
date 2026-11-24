package extkit

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestValidName(t *testing.T) {
	bad := map[string]string{
		"vacío":                "",
		"punto":                ".",
		"dos puntos":           "..",
		"barra":                "a/b",
		"contrabarra":          `a\b`,
		"traversal":            "../x",
		"control":              "a\x00b",
		"salto":                "a\nb",
		"tab":                  "a\tb",
		"bidi RLO":             "a\u202eb",
		"bidi isolate":         "a\u2066b",
		"ancho cero":           "a\u200bb",
		"BOM":                  "\ufeffa",
		"guion blando":         "a\u00adb",
		"separador línea":      "a\u2028b",
		"menor":                "a<b",
		"mayor":                "a>b",
		"espacio inicial":      " a",
		"espacio final":        "a ",
		"punto final":          "a.",
		"barra ancho completo": "a\uff0fb",
		"contrabarra ancha":    "a\uff3cb",
		"puntos de ancho":      "\uff0e\uff0e",
		"punto final ancho":    "a\uff0e",
		"synced":               "synced",
		"synced mayúsculas":    "SyNcEd",
		"synced fullwidth":     "ｓｙｎｃｅｄ",
		"anthropic-skills":     "anthropic-skills",
		"anthropic prefijo":    "Anthropic-Skills-extra",
		"CON":                  "CON",
		"nul minúscula":        "nul",
		"COM1":                 "COM1",
		"com1 con extensión":   "com1.txt",
		"LPT9":                 "lpt9",
		"COM superíndice":      "COM¹",
		"UTF-8 inválido":       "a\xffb",
		"demasiado largo":      strings.Repeat("a", 256),
	}
	for name, in := range bad {
		t.Run("malo/"+name, func(t *testing.T) {
			err := ValidName(in)
			if err == nil {
				t.Fatalf("ValidName(%q) = nil, se esperaba error", in)
			}
			if !errors.Is(err, ErrInvalidName) {
				t.Errorf("el error no envuelve ErrInvalidName: %v", err)
			}
		})
	}
	good := []string{"mi-skill", "skill_2", "Skill Con Espacios", "ñandú", "日本語", ".oculto",
		"com10", "com0", "console", "synced-no", "my-anthropic-skills", "a.b", strings.Repeat("a", 255)}
	for _, in := range good {
		if err := ValidName(in); err != nil {
			t.Errorf("ValidName(%q) = %v, se esperaba nil", in, err)
		}
	}
}

func TestValidPluginName(t *testing.T) {
	for in, ok := range map[string]bool{"plug": true, "a:b": false, "a@b": false, "../x": false} {
		if got := ValidPluginName(in) == nil; got != ok {
			t.Errorf("ValidPluginName(%q) válido = %v, se esperaba %v", in, got, ok)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	cases := map[string]string{"Hello": "hello", "ＡＢＣ": "abc", "ﬁle": "file", "e\u0301": "é", "ÑANDÚ": "ñandú"}
	for in, want := range cases {
		if got := NormalizeName(in); got != want {
			t.Errorf("NormalizeName(%q) = %q, se esperaba %q", in, got, want)
		}
	}
}

func TestValidRelPath(t *testing.T) {
	good := []string{"SKILL.md", "a/b/c.txt", "scripts/run.sh", "ñ/é.md"}
	bad := []string{"", "/abs", "../x", "a/../b", "a//b", "a/./b", "a/", `a\b`, "C:/x", "c:", "a/\x00", "./a", "a/\u202e"}
	for _, p := range good {
		if err := ValidRelPath(p); err != nil {
			t.Errorf("ValidRelPath(%q) = %v", p, err)
		}
	}
	for _, p := range bad {
		if err := ValidRelPath(p); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ValidRelPath(%q) = %v, se esperaba ErrInvalidName", p, err)
		}
	}
}

// Con las reglas de Windows (el equipo donde se instala lo es) se rechazan
// los nombres que abren flujos alternativos, los reservados y los que
// Windows recorta; en otros sistemas esos nombres siguen siendo válidos.
func TestWindowsStrictNamesAndPaths(t *testing.T) {
	badPaths := []string{"ab:stream", "scripts/run.sh:evil", "dir/NUL", "dir/aux.txt", "a./b", "a/b ", "x?y", "q\"r", "p|q", "a*b"}
	badNames := []string{"a:b", "a*b", "a?b", `a"b`, "a|b"}
	for _, p := range badPaths {
		if err := ValidRelPath(p); err != nil {
			t.Errorf("fuera de Windows %q debe valer: %v", p, err)
		}
	}
	windowsStrict = true
	t.Cleanup(func() { windowsStrict = runtime.GOOS == "windows" })
	for _, p := range badPaths {
		if err := ValidRelPath(p); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ValidRelPath(%q) en Windows = %v, se esperaba ErrInvalidName", p, err)
		}
	}
	for _, n := range badNames {
		if err := ValidName(n); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ValidName(%q) en Windows = %v, se esperaba ErrInvalidName", n, err)
		}
	}
	for _, ok := range []string{"SKILL.md", "scripts/run.sh", "ñ/é.md", "console/a.txt"} {
		if err := ValidRelPath(ok); err != nil {
			t.Errorf("ValidRelPath(%q) en Windows = %v", ok, err)
		}
	}
}

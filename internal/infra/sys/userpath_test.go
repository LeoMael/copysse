package sys

import (
	"strings"
	"testing"
)

// Reglas de Windows: sin distinguir mayúsculas ni la barra final, con las
// %VARIABLES% expandidas solo para comparar.
func TestPathListContainsWindows(t *testing.T) {
	expand := func(s string) string { return strings.ReplaceAll(s, "%USERPROFILE%", `C:\Users\José`) }
	list := `C:\Windows\system32;%USERPROFILE%\.local\bin\;;"C:\Program Files\x"`
	for dir, want := range map[string]bool{
		`C:\Users\José\.local\bin`:  true,
		`c:\users\josé\.LOCAL\BIN\`: true,
		`C:\Windows\System32`:       true,
		`C:\Program Files\x`:        true,
		`C:\Users\José\.local`:      false,
		``:                          false,
		`C:\Users\José\.local\bin2`: false,
	} {
		if got := pathListContains(list, dir, ";", true, expand); got != want {
			t.Errorf("contiene %q = %v", dir, got)
		}
	}
	if pathListContains(list, `C:\Users\José\.local\bin`, ";", true, nil) {
		t.Error("sin expandir no debería coincidir con la variable USERPROFILE")
	}
	if pathEntryKey(`C:\`, true) != `c:\` {
		t.Error("la raíz conserva su barra")
	}
}

// Añadir: al final, sin expandir ni reordenar lo que había, sin duplicar y
// sin dobles separadores.
func TestAppendPathEntry(t *testing.T) {
	dir := `C:\Users\a\.local\bin`
	for _, tc := range []struct{ old, want string }{
		{"", dir},
		{`%SystemRoot%\x`, `%SystemRoot%\x;` + dir},
		{`C:\a;`, `C:\a;` + dir},
		{`C:\a;C:\b `, `C:\a;C:\b;` + dir},
	} {
		got, changed := appendPathEntry(tc.old, dir, ";", true, nil)
		if !changed || got != tc.want {
			t.Errorf("append(%q) = %q %v", tc.old, got, changed)
		}
	}
	old := `%USERPROFILE%\.local\bin;C:\x`
	expand := func(s string) string { return strings.ReplaceAll(s, "%USERPROFILE%", `C:\Users\a`) }
	if got, changed := appendPathEntry(old, dir, ";", true, expand); changed || got != old {
		t.Errorf("ya estaba: %q %v", got, changed)
	}
}

func TestPathListContainsUnix(t *testing.T) {
	if !pathListContains("/usr/bin:/home/u/.local/bin/", "/home/u/.local/bin", ":", false, nil) {
		t.Error("barra final")
	}
	if pathListContains("/usr/bin:/home/u/.LOCAL/bin", "/home/u/.local/bin", ":", false, nil) {
		t.Error("Unix distingue mayúsculas")
	}
}

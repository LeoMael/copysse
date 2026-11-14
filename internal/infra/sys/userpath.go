package sys

import (
	"strings"
)

// Lógica pura del PATH del usuario (la comparten userpath_windows.go y
// userpath_other.go y se prueba en cualquier sistema).

// pathEntryKey normaliza una entrada del PATH para compararla: sin espacios
// ni comillas alrededor, sin separadores finales (salvo la raíz) y, si fold,
// en minúsculas (Windows no distingue mayúsculas).
func pathEntryKey(s string, fold bool) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"`)
	for len(s) > 1 && (strings.HasSuffix(s, `\`) || strings.HasSuffix(s, "/")) && !strings.HasSuffix(s, `:\`) {
		s = s[:len(s)-1]
	}
	if fold {
		s = strings.ToLower(s)
	}
	return s
}

// pathListContains dice si la lista (separada por sep) contiene dir. expand
// (opcional) expande cada entrada antes de comparar (p. ej. %USERPROFILE%);
// la lista no se modifica.
func pathListContains(list, dir string, sep string, fold bool, expand func(string) string) bool {
	want := pathEntryKey(dir, fold)
	if want == "" {
		return false
	}
	for _, e := range strings.Split(list, sep) {
		if strings.TrimSpace(e) == "" {
			continue
		}
		if pathEntryKey(e, fold) == want {
			return true
		}
		if expand != nil && pathEntryKey(expand(e), fold) == want {
			return true
		}
	}
	return false
}

// appendPathEntry añade dir al final de list (separada por sep) sin tocar
// el resto: no expande variables ni reordena. Devuelve list sin cambios y
// false si ya estaba.
func appendPathEntry(list, dir, sep string, fold bool, expand func(string) string) (string, bool) {
	if pathListContains(list, dir, sep, fold, expand) {
		return list, false
	}
	trimmed := strings.TrimRight(list, " ")
	switch {
	case strings.TrimSpace(trimmed) == "":
		return dir, true
	case strings.HasSuffix(trimmed, sep):
		return trimmed + dir, true
	}
	return trimmed + sep + dir, true
}

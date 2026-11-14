package text

import "strings"

// Sanitize reemplaza por '?' todo carácter que pueda alterar la terminal o
// engañar visualmente al usuario al imprimir cadenas no confiables (manifiestos
// de paquetes, títulos y prompts de sesiones, nombres de cuentas…):
//
//   - controles C0 (U+0000–U+001F), incluidos ESC, \r, \n y \t;
//   - DEL (U+007F) y controles C1 (U+0080–U+009F), p. ej. CSI de 8 bits;
//   - separadores de línea y de párrafo U+2028 y U+2029;
//   - overrides y embeddings bidireccionales U+202A–U+202E y aislamientos
//     U+2066–U+2069 (ataques tipo "Trojan Source").
//
// Los bytes UTF-8 inválidos se convierten en U+FFFD (comportamiento de
// strings.Map), que es inofensivo.
func Sanitize(s string) string {
	if s == "" {
		return s
	}
	return strings.Map(func(r rune) rune {
		if isUnsafeRune(r) {
			return '?'
		}
		return r
	}, s)
}

func isUnsafeRune(r rune) bool {
	switch {
	case r < 0x20, r == 0x7f, r >= 0x80 && r <= 0x9f:
		return true
	case r == 0x2028, r == 0x2029:
		return true
	case r >= 0x202a && r <= 0x202e:
		return true
	case r >= 0x2066 && r <= 0x2069:
		return true
	}
	return false
}

package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// EmailSource es de dónde sale el email de un AuthStatus.
type EmailSource string

// Orígenes del email de una cuenta.
const (
	EmailNone EmailSource = ""
	// EmailFromStatus: lo dio el estado de la sesión que usa la cuenta.
	EmailFromStatus EmailSource = "status"
	// EmailFromStored: la cuenta usa un token (que no dice el email) y lo dio
	// el inicio de sesión de la herramienta guardado en la misma carpeta.
	EmailFromStored EmailSource = "stored"
	// EmailFromRemembered: el estado no lo dio y es el último conocido
	// (registro de cuentas).
	EmailFromRemembered EmailSource = "remembered"
)

// MaxEmail es la longitud máxima de una dirección de correo (RFC 5321).
const MaxEmail = 254

// PlausibleEmail devuelve e sin espacios alrededor si parece una dirección
// (una @ que no está en un extremo, sin espacios ni caracteres de control o
// de formato, UTF-8 válido y no demasiado larga); si no, "".
func PlausibleEmail(e string) string {
	e = strings.TrimSpace(e)
	if e == "" || len(e) > MaxEmail || strings.Count(e, "@") != 1 || strings.HasPrefix(e, "@") ||
		strings.HasSuffix(e, "@") || !utf8.ValidString(e) || strings.ContainsFunc(e, badEmailRune) {
		return ""
	}
	return e
}

func badEmailRune(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
}

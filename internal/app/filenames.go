package app

import (
	"strings"
	"time"
	"unicode"

	"copysse/internal/domain"
)

// Nombres por defecto de los archivos que crea copysse. Dicen qué contienen
// (la CLI y la app de escritorio usan los mismos):
//
//	conversaciones-<proyecto>-<AAAAMMDD-HHMM>.copysse
//	cuenta-<herramienta>-<cuenta>-<AAAAMMDD-HHMM>.copysse-auth
//	extensiones-<herramienta>-<AAAAMMDD-HHMM>.copysse

// fileStamp es el formato de la fecha en los nombres de archivo.
const fileStamp = "20060102-1504"

// maxNameComponent limita cada parte variable del nombre (en caracteres).
const maxNameComponent = 40

// DefaultBundleName es conversaciones-<proyecto>-<fecha>.copysse, donde el
// proyecto es la última carpeta de cwd con un nombre seguro (la carpeta
// viene de la sesión y no es confiable).
func DefaultBundleName(cwd string, now time.Time) string {
	base := strings.TrimRight(cwd, `/\`)
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	return "conversaciones-" + SafeFileBase(base, "proyecto") + "-" + now.Format(fileStamp) + BundleExt
}

// DefaultExtBundleName es extensiones-<herramienta>-<fecha>.copysse, el
// nombre que usa Extensions.Export cuando no se indica la salida.
func DefaultExtBundleName(tool domain.ToolID, now time.Time) string {
	return "extensiones-" + SafeFileBase(string(tool), "herramienta") + "-" + now.Format(fileStamp) + BundleExt
}

// DefaultAuthFileName es cuenta-<herramienta>-<cuenta>-<fecha>.copysse-auth,
// el nombre que usa Export cuando no se indica la salida.
func DefaultAuthFileName(acc domain.Account, now time.Time) string {
	name := acc.Name
	if name == "" {
		name = domain.DefaultAccount
	}
	return "cuenta-" + SafeFileBase(string(acc.Tool), "herramienta") + "-" + SafeFileBase(name, domain.DefaultAccount) +
		"-" + now.Format(fileStamp) + AuthFileExt
}

// SafeFileBase deja letras, dígitos, '-', '_' y '.' (lo demás pasa a '_'),
// quita esos signos de los extremos (sin archivos ocultos ni nombres que
// parezcan opciones) y recorta a maxNameComponent caracteres; si no queda
// nada útil, devuelve fallback.
func SafeFileBase(s, fallback string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '_'
	}, s)
	if rs := []rune(s); len(rs) > maxNameComponent {
		s = string(rs[:maxNameComponent])
	}
	s = strings.Trim(s, "._-")
	if s == "" {
		return fallback
	}
	return s
}

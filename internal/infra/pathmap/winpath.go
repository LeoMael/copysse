package pathmap

import "strings"

// isWindows detecta rutas tipo "C:\...", "C:/...", "C:" a secas o UNC
// ("\\servidor\recurso").
func isWindows(p string) bool {
	return isDriveRoot(p) || isDrive(p) || strings.HasPrefix(p, `\\`)
}

// isDriveRoot detecta "C:\..." o "C:/...".
func isDriveRoot(p string) bool {
	return len(p) >= 3 && isLetter(p[0]) && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

// isDrive detecta "C:" a secas (raíz de unidad sin separador).
func isDrive(p string) bool {
	return len(p) == 2 && isLetter(p[0]) && p[1] == ':'
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// seps son los separadores válidos según el estilo.
func seps(win bool) string {
	if win {
		return `\/`
	}
	return "/"
}

func isSep(c byte, win bool) bool {
	return c == '/' || (win && c == '\\')
}

// toSlash cambia '\' por '/' (solo para comparar rutas Windows).
func toSlash(p string) string { return strings.ReplaceAll(p, `\`, "/") }

// EqualPath compara dos rutas ignorando separadores finales. Si alguna es de
// Windows, '\' y '/' son equivalentes y no se distinguen mayúsculas.
func EqualPath(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	win := isWindows(a) || isWindows(b)
	a, b = strings.TrimRight(a, seps(win)), strings.TrimRight(b, seps(win))
	if !win {
		return a == b
	}
	return strings.EqualFold(toSlash(a), toSlash(b))
}

const fileScheme = "file://"

// cutFileURI quita "file://" (y la '/' previa a una unidad: file:///C:/x).
func cutFileURI(s string) (string, bool) {
	rest, ok := strings.CutPrefix(s, fileScheme)
	if !ok {
		return s, false
	}
	if len(rest) >= 3 && rest[0] == '/' && isLetter(rest[1]) && rest[2] == ':' {
		rest = rest[1:]
	}
	return rest, true
}

// toFileURI es la inversa de cutFileURI (las rutas Windows van con '/').
func toFileURI(p string) string {
	if isDriveRoot(p) || isDrive(p) {
		return fileScheme + "/" + toSlash(p)
	}
	return fileScheme + p
}

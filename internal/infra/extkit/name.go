package extkit

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"copysse/internal/domain"
)

// ErrInvalidName es el error de un nombre o ruta de extensión no válidos.
var ErrInvalidName = errors.New("nombre no válido")

// windowsStrict aplica las reglas de nombres de Windows (':' de los flujos
// alternativos, caracteres reservados, punto o espacio al final, nombres de
// dispositivo en cualquier segmento): lo que se escribe se valida en el
// equipo donde se instala, que es donde importan. Es una variable para
// poder probarlo desde otro sistema.
var windowsStrict = runtime.GOOS == "windows"

// windowsBadChars no pueden estar en un nombre de archivo de Windows (':'
// además abre un flujo de datos alternativo: "a:b" escribe en "a").
const windowsBadChars = `:*?"|<>`

// maxNameBytes es el límite de un nombre de archivo en casi todos los
// sistemas de archivos.
const maxNameBytes = 255

// NormalizeName normaliza un nombre para compararlo (NFKC y minúsculas).
// Es la misma regla de domain.ExtKey.
func NormalizeName(name string) string { return domain.NormalizeExtName(name) }

// ValidName comprueba que name sirve como nombre de una extensión que vive
// en disco: un solo segmento de ruta, sin caracteres de control, de formato
// (bidi, ancho cero) ni <, >, sin espacios o puntos al borde, y que no es un
// nombre reservado ("synced", "anthropic-skills*") ni de dispositivo de
// Windows (CON, NUL, COM1…). Devuelve un error que envuelve ErrInvalidName.
func ValidName(name string) error {
	if name == "" {
		return nameErr(name, "está vacío")
	}
	if !utf8.ValidString(name) {
		return nameErr(name, "no es UTF-8 válido")
	}
	if len(name) > maxNameBytes {
		return nameErr(name, "es demasiado largo")
	}
	if name != strings.TrimSpace(name) || strings.HasSuffix(name, ".") {
		return nameErr(name, "empieza o termina con espacios o puntos")
	}
	if name == "." || name == ".." {
		return nameErr(name, "no puede ser . ni ..")
	}
	if r, bad := firstForbiddenRune(name); bad {
		return nameErr(name, fmt.Sprintf("tiene un carácter no permitido (U+%04X)", r))
	}
	if why := normalizedProblem(name); why != "" {
		return nameErr(name, why)
	}
	if windowsStrict && strings.ContainsAny(name, windowsBadChars) {
		return nameErr(name, "tiene un carácter que Windows no admite en nombres de archivo")
	}
	return checkReserved(name)
}

// normalizedProblem mira el nombre ya normalizado (NFKC, como lo usa
// ExtKey): una barra, una contrabarra o ".." escritos con caracteres de
// ancho completo ("a／b", "．．") se convertirían en separadores o en salir
// de la carpeta en cuanto algo use la forma normalizada como ruta.
func normalizedProblem(name string) string {
	n := NormalizeName(name)
	if n == name {
		return ""
	}
	if r, bad := firstForbiddenRune(n); bad {
		return fmt.Sprintf("al normalizarlo (Unicode NFKC) tiene un carácter no permitido (U+%04X)", r)
	}
	if n == "." || n == ".." || strings.HasSuffix(n, ".") {
		return "al normalizarlo (Unicode NFKC) queda como un nombre de ruta no válido"
	}
	return ""
}

// ValidPluginName es ValidName más la regla de los plugins: ':' y '@'
// separan el plugin del marketplace, así que no pueden estar en un nombre.
func ValidPluginName(name string) error {
	if err := ValidName(name); err != nil {
		return err
	}
	if strings.ContainsAny(name, ":@") {
		return nameErr(name, "no puede llevar ':' ni '@'")
	}
	return nil
}

// firstForbiddenRune busca separadores de ruta, '<', '>', caracteres de
// control y de formato (bidi, ancho cero, guion blando).
func firstForbiddenRune(name string) (rune, bool) {
	for _, r := range name {
		switch {
		case r == '/' || r == '\\' || r == '<' || r == '>':
			return r, true
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r):
			return r, true
		case unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r):
			return r, true
		case unicode.Is(unicode.Co, r) || unicode.Is(unicode.Cs, r):
			return r, true
		}
	}
	return 0, false
}

// checkReserved rechaza los nombres reservados, sea cual sea la
// capitalización o la forma Unicode.
func checkReserved(name string) error {
	n := NormalizeName(name)
	if n == "synced" || strings.HasPrefix(n, "anthropic-skills") {
		return nameErr(name, "es un nombre reservado")
	}
	if isWindowsDevice(n) {
		return nameErr(name, "es un nombre de dispositivo de Windows")
	}
	return nil
}

// isWindowsDevice indica si n (ya normalizado) es CON, PRN, AUX, NUL,
// COM1-9 o LPT1-9, con o sin extensión ("con.txt" también lo es).
func isWindowsDevice(n string) bool {
	base, _, _ := strings.Cut(n, ".")
	base = strings.TrimRight(base, " ")
	switch base {
	case "con", "prn", "aux", "nul", "conin$", "conout$":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}

// ValidRelPath comprueba que rel es una ruta relativa segura dentro de una
// extensión: con '/', sin segmentos vacíos, '.' ni '..', sin '\\', NUL ni
// caracteres de control, y sin ser absoluta (ni de unidad de Windows).
func ValidRelPath(rel string) error {
	if rel == "" {
		return pathErr(rel, "está vacía")
	}
	if strings.HasPrefix(rel, "/") || strings.ContainsAny(rel, "\\") {
		return pathErr(rel, "no es relativa o usa '\\'")
	}
	if len(rel) >= 2 && rel[1] == ':' {
		return pathErr(rel, "lleva una unidad de Windows")
	}
	for _, seg := range strings.Split(rel, "/") {
		if err := checkSegment(rel, seg); err != nil {
			return err
		}
	}
	return nil
}

// checkSegment valida un segmento de una ruta relativa.
func checkSegment(rel, seg string) error {
	if seg == "" || seg == "." || seg == ".." {
		return pathErr(rel, "sale de la carpeta o tiene segmentos vacíos")
	}
	if windowsStrict {
		if why := windowsSegmentProblem(seg); why != "" {
			return pathErr(rel, why)
		}
	}
	for _, r := range seg {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return pathErr(rel, "tiene caracteres de control")
		}
	}
	return nil
}

// windowsSegmentProblem dice por qué un segmento de ruta no sirve en Windows
// ("" si sirve).
func windowsSegmentProblem(seg string) string {
	switch {
	case strings.ContainsAny(seg, windowsBadChars):
		return "tiene un carácter que Windows no admite en nombres de archivo"
	case strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " "):
		return "tiene un segmento que acaba en punto o espacio (Windows lo recorta)"
	case isWindowsDevice(NormalizeName(seg)):
		return "tiene un segmento con nombre de dispositivo de Windows"
	}
	return ""
}

func nameErr(name, why string) error {
	return fmt.Errorf("%w: %q %s", ErrInvalidName, name, why)
}

func pathErr(rel, why string) error {
	return fmt.Errorf("%w: la ruta %q %s", ErrInvalidName, rel, why)
}

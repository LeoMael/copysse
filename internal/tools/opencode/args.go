package opencode

// Validación de argumentos y limpieza de la salida de opencode.

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode"

	"copysse/internal/infra/text"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)`)

// clackDecor son los adornos de la interfaz de opencode (│ ┌ └ ◇ ■ …).
const clackDecor = "│┌└◇■◆●○▲"

func trimDecor(ln string) string {
	return strings.TrimFunc(ln, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(clackDecor, r)
	})
}

// Clean quita secuencias ANSI y adornos de la interfaz de opencode, une las
// líneas no vacías con "; " y sanea el resultado para la terminal.
func Clean(s string) string {
	s = ansiRe.ReplaceAllString(s, "")
	var parts []string
	for _, ln := range strings.Split(s, "\n") {
		ln = trimDecor(ln)
		if ln == "" || ln == "Done" || ln == "Failed" {
			continue
		}
		parts = append(parts, ln)
	}
	return text.Sanitize(strings.Join(parts, "; "))
}

// clackFailed indica si la salida de un comando con interfaz (switch,
// logout) terminó en "Failed", por si opencode no lo refleja en el código de
// salida.
func clackFailed(out string) bool {
	lines := strings.Split(strings.TrimSpace(ansiRe.ReplaceAllString(out, "")), "\n")
	return trimDecor(lines[len(lines)-1]) == "Failed"
}

// checkArg rechaza argumentos posicionales que opencode podría tomar por una
// opción ("-x") o que tienen caracteres de control.
func checkArg(what, v string) error {
	if v == "" {
		return fmt.Errorf("%s vacío", what)
	}
	if strings.HasPrefix(v, "-") || text.Sanitize(v) != v {
		return fmt.Errorf("%s no válido: %q", what, text.Sanitize(v))
	}
	return nil
}

var sessionIDRe = regexp.MustCompile(`^ses_[A-Za-z0-9]+$`)

// ValidSessionID indica si id tiene la forma de un ID de sesión de opencode
// ("ses_" seguido de letras y números). Se exige antes de usarlo en argv o
// en una ruta.
func ValidSessionID(id string) bool { return sessionIDRe.MatchString(id) }

// checkFile exige que file sea un argumento válido y un archivo normal.
func checkFile(file string) error {
	if err := checkArg("archivo", file); err != nil {
		return err
	}
	fi, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("no puedo leer %s: %w", text.Sanitize(file), err)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("no es un archivo normal: %s", text.Sanitize(file))
	}
	return nil
}

// parseVersion toma la última palabra de `opencode --version` sin la "v".
func parseVersion(out string) string {
	f := strings.Fields(strings.TrimSpace(out))
	if len(f) == 0 {
		return ""
	}
	return text.Sanitize(strings.TrimPrefix(f[len(f)-1], "v"))
}

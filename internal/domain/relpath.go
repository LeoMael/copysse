package domain

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Rutas relativas que se escriben en otro sitio: en la carpeta de trabajo
// del servidor y, al volver, en el proyecto de aquí (docs/SERVIDOR.md §17).
// Un nombre que un sistema de archivos confunde con otro (Windows quita el
// punto o el espacio del final, abrevia en 8.3 y no distingue mayúsculas;
// macOS no cuenta algunos caracteres invisibles) acabaría escrito donde no
// toca: «.git./config» es .git/config en Windows, y «.env.», el .env.

// shortNameRe es un nombre corto 8.3 de Windows (PROGRA~1, GIT~1): puede
// ser el alias de otro archivo de la misma carpeta.
var shortNameRe = regexp.MustCompile(`^[^.~]{1,6}~[0-9]+(\.[^.~]{1,3})?$`)

// ReservedPathPart dice si un componente de una ruta no se puede escribir
// sin riesgo en algún sistema: vacío, «.» o «..»; .git o un nombre que
// algún sistema confunda con él; con punto o espacio al final; un nombre
// corto 8.3, o con los caracteres que macOS no tiene en cuenta. Es la lista
// única de nombres reservados (ValidRelPath y la vuelta git de gitsnap).
func ReservedPathPart(part string) bool {
	switch {
	case part == "", strings.HasSuffix(part, "."), strings.HasSuffix(part, " "):
		return true // también «.» y «..»
	case strings.IndexFunc(part, hfsIgnored) >= 0:
		return true
	}
	return strings.EqualFold(part, ".git") || shortNameRe.MatchString(part)
}

// hfsIgnored son los caracteres que HFS+ no cuenta en un nombre (git los
// trata igual: «.g\u200cit» es .git en macOS).
func hfsIgnored(r rune) bool {
	return r >= 0x200c && r <= 0x200f || r >= 0x202a && r <= 0x202e || r >= 0x206a && r <= 0x206f || r == 0xfeff
}

// ValidRelPath comprueba una ruta relativa con «/» que no sale de su raíz:
// sin «\», «:», NUL ni saltos de línea, y sin ningún componente reservado
// (ReservedPathPart: «..», .git y los nombres que Windows o macOS
// normalizan); no vacía, salvo con empty. Es la regla de todo lo que se
// escribe en la carpeta de trabajo y al volver.
func ValidRelPath(p string, empty bool) error {
	if p == "" && empty {
		return nil
	}
	bad := p == "" || strings.ContainsAny(p, "\\:\x00\r\n") || strings.HasPrefix(p, "/") || path.Clean(p) != p
	for _, part := range strings.Split(p, "/") {
		bad = bad || ReservedPathPart(part)
	}
	if bad {
		return fmt.Errorf("ruta no válida: %q", p)
	}
	return nil
}

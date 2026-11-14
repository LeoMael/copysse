package bundle

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// checkName valida una ruta interna del paquete. Además de impedir que salga
// de la carpeta de destino, exige que sea portable a Windows: sin ':' ni
// caracteres de control, sin nombres reservados (CON, NUL, COM1…) y sin
// componentes que terminen en '.' o ' ' (Windows los recorta en silencio).
func checkName(name string) error {
	if !localSlashPath(name) || hasControl(name) || !portableComponents(name) {
		return fmt.Errorf("ruta no válida en el paquete: %q", name)
	}
	return nil
}

// localSlashPath: relativa, limpia, con '/' y sin salir de la carpeta ni ':'.
func localSlashPath(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "/") ||
		strings.HasPrefix(name, "../") || strings.ContainsAny(name, "\\:") {
		return false
	}
	return path.Clean(name) == name && filepath.IsLocal(filepath.FromSlash(name))
}

// hasControl indica si name lleva caracteres de control.
func hasControl(name string) bool {
	return strings.ContainsFunc(name, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

// portableComponents: ningún componente termina en '.' o ' ' ni es un nombre
// reservado de Windows.
func portableComponents(name string) bool {
	for _, comp := range strings.Split(name, "/") {
		if strings.HasSuffix(comp, ".") || strings.HasSuffix(comp, " ") || isWindowsReserved(comp) {
			return false
		}
	}
	return true
}

// isWindowsReserved indica si un componente de ruta es un nombre de
// dispositivo reservado en Windows. Lo es aunque lleve extensión ("nul.txt")
// y sin distinguir mayúsculas.
func isWindowsReserved(comp string) bool {
	base, _, _ := strings.Cut(comp, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if rest, ok := strings.CutPrefix(base, "COM"); ok {
		return isPortDigit(rest)
	}
	if rest, ok := strings.CutPrefix(base, "LPT"); ok {
		return isPortDigit(rest)
	}
	return false
}

// isPortDigit: Windows reserva COM1-9 y LPT1-9 (también con ¹, ² y ³).
func isPortDigit(s string) bool {
	switch s {
	case "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³":
		return true
	}
	return false
}

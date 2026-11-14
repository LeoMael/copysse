package claude

import (
	"path/filepath"
	"strings"

	"copysse/internal/ids"
)

// isSessionID indica si s tiene forma de UUID de sesión (otros .jsonl se
// ignoran).
func isSessionID(s string) bool { return ids.ValidUUID(s) }

// maxProjectDirLen es el largo a partir del cual Claude Code trunca el
// nombre de la carpeta de proyecto y le añade un hash (documentado; el hash no).
const maxProjectDirLen = 200

// encodeProjectDir aplica la regla documentada de Claude Code: cada carácter
// que no sea [A-Za-z0-9] pasa a '-'. Cuenta en unidades UTF-16 (como
// JavaScript), así que un carácter fuera del plano básico produce "--".
// Devuelve también si el resultado supera maxProjectDirLen, caso en el que
// Claude Code usa un hash no documentado y el nombre no es fiable.
func encodeProjectDir(p string) (name string, tooLong bool) {
	var b strings.Builder
	for _, r := range p {
		switch {
		case r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r > 0xFFFF:
			b.WriteString("--")
		default:
			b.WriteByte('-')
		}
	}
	name = b.String()
	return name, len(name) > maxProjectDirLen
}

// projectsDir es <home>/projects.
func projectsDir(home string) string { return filepath.Join(home, "projects") }

// matchesProjectDir indica si dirName es la carpeta de proyecto que Claude
// Code usa para cwd: el nombre codificado o, si pasa de 200 caracteres, esos
// 200 primeros más "-" y un hash no documentado.
func matchesProjectDir(cwd, dirName string) bool {
	name, tooLong := encodeProjectDir(cwd)
	if !tooLong {
		return name == dirName
	}
	return strings.HasPrefix(dirName, truncatedPrefix(name))
}

// truncatedPrefix es el prefijo de la carpeta de un nombre codificado
// demasiado largo: los primeros 200 caracteres y un "-".
func truncatedPrefix(enc string) string {
	if len(enc) <= maxProjectDirLen {
		return enc
	}
	return enc[:maxProjectDirLen] + "-"
}

// short abrevia un ID de sesión para los mensajes.
func short(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

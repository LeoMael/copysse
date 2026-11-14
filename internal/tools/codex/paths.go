package codex

import (
	"strings"

	"copysse/internal/infra/sys"
)

// isAbsAny indica si p es absoluta en Unix o en Windows (venga de donde venga).
func isAbsAny(p string) bool {
	return strings.HasPrefix(p, "/") || sys.IsWindowsPath(p)
}

// hasPathPrefix indica si p es root o cuelga de él (con '/' o '\').
func hasPathPrefix(p, root string) bool {
	root = strings.TrimRight(root, `/\`)
	return p == root || strings.HasPrefix(p, root+"/") || strings.HasPrefix(p, root+`\`)
}

// toSep cambia los separadores al estilo de destino.
func toSep(p string, win bool) string {
	if win {
		return strings.ReplaceAll(p, "/", `\`)
	}
	return strings.ReplaceAll(p, `\`, "/")
}

// short es el prefijo de un ID para los mensajes.
func short(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

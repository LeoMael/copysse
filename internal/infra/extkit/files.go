package extkit

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"copysse/internal/domain"
)

// scriptExts son extensiones de archivos que se ejecutan.
var scriptExts = map[string]bool{
	".sh": true, ".bash": true, ".zsh": true, ".fish": true, ".py": true, ".js": true, ".mjs": true,
	".cjs": true, ".ts": true, ".rb": true, ".pl": true, ".ps1": true, ".bat": true, ".cmd": true,
}

// RunsCode indica si un árbol trae algo que se ejecuta: un archivo con bit de
// ejecución, algo dentro de scripts/ o un archivo de script (.sh, .py, .js…).
// Es el criterio común a todas las herramientas.
func RunsCode(files []domain.PayloadFile) bool {
	for _, f := range files {
		if f.Executable() || strings.HasPrefix(f.Path, "scripts/") || scriptExts[strings.ToLower(path.Ext(f.Path))] {
			return true
		}
	}
	return false
}

// FileIndex es la posición en la carga del archivo con esa ruta exacta, o -1.
func FileIndex(files []domain.PayloadFile, rel string) int {
	for i, f := range files {
		if f.Path == rel {
			return i
		}
	}
	return -1
}

// FindFile busca un archivo de la carga por su ruta exacta.
func FindFile(files []domain.PayloadFile, rel string) (domain.PayloadFile, bool) {
	if i := FileIndex(files, rel); i >= 0 {
		return files[i], true
	}
	return domain.PayloadFile{}, false
}

// UnknownKeys son las claves del frontmatter que no están en known,
// ordenadas: lo que una herramienta ignora de un archivo ajeno.
func UnknownKeys(fm *Frontmatter, known map[string]bool) []string {
	var out []string
	for _, k := range fm.Keys() {
		if !known[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// Wanted indica si v pasa el filtro want: una lista vacía acepta todo.
func Wanted[T comparable](want []T, v T) bool {
	if len(want) == 0 {
		return true
	}
	for _, w := range want {
		if w == v {
			return true
		}
	}
	return false
}

// Description devuelve la description (sin espacios sobrantes) del
// frontmatter de un Markdown: "" si no la hay. Falla si el frontmatter no es
// válido.
func Description(data []byte) (string, error) {
	fm, _, err := Parse(data)
	if err != nil {
		return "", err
	}
	d, _ := fm.Get("description")
	return strings.TrimSpace(d), nil
}

// CleanTree valida una carga que se va a escribir: rechaza (con ErrInvalidName)
// rutas peligrosas, repetidas (sin distinguir mayúsculas) y las que son a la
// vez archivo y carpeta; descarta los archivos efímeros. Devuelve copias con
// permisos normales (0644, o 0755 si eran ejecutables), sin compartir bytes
// con la carga original.
func CleanTree(files []domain.PayloadFile) ([]domain.PayloadFile, error) {
	out := make([]domain.PayloadFile, 0, len(files))
	seen := map[string]bool{}
	for _, f := range files {
		if err := ValidRelPath(f.Path); err != nil {
			return nil, err
		}
		if IsEphemeral(f.Path) {
			continue
		}
		k := NormalizeName(f.Path)
		if seen[k] {
			return nil, fmt.Errorf("%w: la ruta %q está repetida", ErrInvalidName, f.Path)
		}
		seen[k] = true
		mode := uint32(0o644)
		if f.Executable() {
			mode = 0o755
		}
		out = append(out, domain.PayloadFile{Path: f.Path, Mode: mode, Data: append([]byte{}, f.Data...)})
	}
	return out, checkNoFileIsDir(seen)
}

// checkNoFileIsDir falla si alguna ruta es a la vez archivo y carpeta de otra.
func checkNoFileIsDir(paths map[string]bool) error {
	for p := range paths {
		for dir := path.Dir(p); dir != "." && dir != "/"; dir = path.Dir(dir) {
			if paths[dir] {
				return fmt.Errorf("%w: %q es un archivo y también una carpeta", ErrInvalidName, dir)
			}
		}
	}
	return nil
}

package sys

import "path/filepath"

// RealPath convierte p en ruta absoluta y resuelve los enlaces simbólicos
// (las herramientas y git usan la ruta física: en macOS /tmp es
// /private/tmp). Si p no existe, resuelve el tramo más largo que sí existe y
// le añade el resto.
func RealPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rest := ""
	for cur := abs; ; {
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(r, rest), nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs, nil
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// IsWindowsPath indica si una ruta tiene forma de ruta de Windows (C:\...).
func IsWindowsPath(p string) bool {
	return len(p) >= 3 && p[1] == ':' && (p[2] == '\\' || p[2] == '/') &&
		(p[0] >= 'A' && p[0] <= 'Z' || p[0] >= 'a' && p[0] <= 'z')
}

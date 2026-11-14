package claude

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// pathRewrite es un reemplazo de ruta hecho en settings.json.
type pathRewrite struct {
	Old   string
	New   string
	Count int
}

// pathForm es una manera de escribir la carpeta de origen dentro de
// settings.json, con su equivalente para la de destino.
type pathForm struct{ src, dst string }

func jsonEsc(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	out := strings.TrimSpace(b.String())
	return out[1 : len(out)-1]
}

// forms devuelve cómo puede aparecer srcDir en el texto de settings.json:
// absoluta y, si está bajo home, también como ~/…, $HOME/… y ${HOME}/….
func forms(srcDir, dstDir, home string) []pathForm {
	srcDir, dstDir = filepath.Clean(srcDir), filepath.Clean(dstDir)
	fs := []pathForm{{jsonEsc(srcDir), jsonEsc(dstDir)}}
	if home == "" {
		return fs
	}
	home = filepath.Clean(home)
	rs, err1 := filepath.Rel(home, srcDir)
	rd, err2 := filepath.Rel(home, dstDir)
	if err1 != nil || err2 != nil || strings.HasPrefix(rs, "..") || strings.HasPrefix(rd, "..") || rs == "." || rd == "." {
		return fs
	}
	rs, rd = filepath.ToSlash(rs), filepath.ToSlash(rd)
	for _, pre := range []string{"~", "$HOME", "${HOME}"} {
		fs = append(fs, pathForm{jsonEsc(pre + "/" + rs), jsonEsc(pre + "/" + rd)})
	}
	return fs
}

// separators: "/" y la barra invertida escapada en JSON (rutas de Windows).
var separators = []string{"/", `\\`}

// rewriteSettings reemplaza, como texto (sin reformatear), las referencias a
// los elementos copiados (items: "hooks", "CLAUDE.md"…) dentro de srcDir por
// las mismas rutas dentro de dstDir. Solo cambia rutas que terminan en un
// límite (separador, comilla, espacio o fin), para no tocar ~/.claude-otra.
func rewriteSettings(data []byte, srcDir, dstDir, home string, items []string) ([]byte, []pathRewrite) {
	s := string(data)
	var rws []pathRewrite
	for _, f := range forms(srcDir, dstDir, home) {
		for _, it := range items {
			for _, sep := range separators {
				old, nw := f.src+sep+it, f.dst+sep+it
				var n int
				s, n = replaceBounded(s, old, nw)
				if n > 0 {
					rws = append(rws, pathRewrite{Old: old, New: nw, Count: n})
				}
			}
		}
	}
	return []byte(s), rws
}

// leftoverRefs cuenta las referencias que quedan a rutas dentro de srcDir.
func leftoverRefs(data []byte, srcDir, home string) []pathRewrite {
	s := string(data)
	var res []pathRewrite
	for _, f := range forms(srcDir, srcDir, home) {
		n := 0
		for _, sep := range separators {
			n += strings.Count(s, f.src+sep)
		}
		if n > 0 {
			res = append(res, pathRewrite{Old: f.src, Count: n})
		}
	}
	return res
}

func boundary(s string, i int) bool {
	if i >= len(s) {
		return true
	}
	switch s[i] {
	case '/', '\\', '"', '\'', ' ', '\t', '\n', ';', ')', '`':
		return true
	}
	return false
}

func replaceBounded(s, old, nw string) (string, int) {
	var b strings.Builder
	n := 0
	for {
		i := strings.Index(s, old)
		if i < 0 {
			b.WriteString(s)
			return b.String(), n
		}
		end := i + len(old)
		b.WriteString(s[:i])
		if boundary(s, end) {
			b.WriteString(nw)
			n++
		} else {
			b.WriteString(old)
		}
		s = s[end:]
	}
}

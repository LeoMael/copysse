package codex

import (
	"encoding/json"
	"regexp"
	"strings"

	"copysse/internal/domain"
)

// Los parches del agente (apply_patch) llegan como texto: la entrada de la
// herramienta o, dentro de otro programa o de un JSON, con los saltos de
// línea escapados. De los que tocan archivos de instrucciones o de memoria
// se tapa el contenido, no el nombre del archivo.

// patchEOL es un salto de línea, real o escapado (una vez o más).
const patchEOL = `(\r?\n|(?:\\+r)?\\+n)`

var (
	patchFile = regexp.MustCompile(`\*\*\* (?:Add|Update) File: ([^\n\r]*?)` + patchEOL +
		`(?:\*\*\* Move to: ([^\n\r]*?)` + patchEOL + `)?`)
	patchNext = regexp.MustCompile(`\*\*\* (?:(?:Add|Update|Delete) File: |End Patch)`)
)

// patches tapa los parches de la entrada de una herramienta.
func (s sharer) patches(obj map[string]any) bool {
	changed := false
	for _, k := range []string{"input", "arguments"} {
		v, ok := obj[k].(string)
		if !ok || !strings.Contains(v, "*** ") {
			continue
		}
		out, n := hidePatches(v)
		if n == 0 || s.Memory() {
			continue
		}
		if json.Valid([]byte(v)) && !json.Valid([]byte(out)) { // un parche sin final dentro de un JSON
			out = `{"input":"` + domain.ShareMarker + `"}`
		}
		obj[k], changed = out, true
	}
	return changed
}

// hidePatches tapa en v el contenido de los parches de archivos de
// instrucciones o de memoria, y dice cuántos.
func hidePatches(v string) (string, int) {
	var b strings.Builder
	n, last := 0, 0
	for _, m := range patchFile.FindAllStringSubmatchIndex(v, -1) {
		personal := personalPatch(v[m[2]:m[3]]) || m[6] >= 0 && personalPatch(v[m[6]:m[7]])
		if m[0] < last || !personal {
			continue
		}
		eol := v[m[4]:m[5]]
		end := m[1] + patchEnd(v[m[1]:], eol)
		hidden := "+" + domain.ShareMarker + eol
		if v[m[1]:end] == hidden {
			continue
		}
		b.WriteString(v[last:m[1]] + hidden)
		n, last = n+1, end
	}
	b.WriteString(v[last:])
	return b.String(), n
}

// personalPatch dice si la ruta de una cabecera es de instrucciones o de
// memoria. En la misma línea puede haber quedado citada otra cabecera.
func personalPatch(p string) bool {
	const head = " File: "
	if i := strings.LastIndex(p, head); i >= 0 {
		p = p[i+len(head):]
	}
	return domain.IsPersonalPath(strings.TrimSpace(p))
}

// patchEnd es dónde acaba el contenido con el que empieza v: en la siguiente
// cabecera o el final del parche, que van al principio de una línea (con el
// mismo salto, real o escapado, que la cabecera de v: eol); si no hay, al
// final.
func patchEnd(v, eol string) int {
	if i := strings.IndexByte(eol, 'r'); i >= 0 {
		eol = eol[i+1:]
	}
	eol = strings.TrimPrefix(eol, "\r")
	for _, loc := range patchNext.FindAllStringIndex(v, -1) {
		before, ok := strings.CutSuffix(v[:loc[0]], eol)
		if loc[0] == 0 || ok && (eol == "\n" || !strings.HasSuffix(before, `\`)) {
			return loc[0]
		}
	}
	return len(v)
}

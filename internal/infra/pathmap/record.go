package pathmap

import (
	"bytes"
	"encoding/json"
)

// Ayudas para los filtros que cambian registros JSONL enteros (p. ej. lo
// que sale hacia un grupo, app.ShareScrubber), no solo rutas de claves.

// FilterRecords es un filtro de líneas: decodifica cada una como objeto JSON
// (los números se conservan tal cual), llama a edit y, solo si edit dice que
// cambió algo, la vuelve a codificar sin escapar HTML. Una línea que no
// cambia, o en blanco, se devuelve igual, byte a byte. Una que no es un
// objeto JSON no se puede revisar: llama a bad y se quita (nil).
func FilterRecords(edit func(rec map[string]any) bool, bad func()) func(line []byte) []byte {
	return func(line []byte) []byte {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			return line
		}
		rec, ok := decodeRecord(trimmed)
		if !ok {
			bad()
			return nil
		}
		if !edit(rec) {
			return line
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rec); err != nil {
			bad()
			return nil
		}
		return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
	}
}

// decodeRecord lee un único objeto JSON.
func decodeRecord(line []byte) (map[string]any, bool) {
	if line[0] != '{' || !json.Valid(line) {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var rec map[string]any
	if err := dec.Decode(&rec); err != nil {
		return nil, false
	}
	return rec, true
}

// Blanks dice cómo tapa BlankStrings: con Marker, salvo los textos que Done
// (opcional) da por tapados y los valores de las claves que Keep (opcional)
// conserva.
type Blanks struct {
	Marker string
	Done   func(s string) bool
	Keep   func(key string) bool
}

func (b Blanks) done(s string) bool { return s == b.Marker || (b.Done != nil && b.Done(s)) }

func (b Blanks) keep(key string) bool { return b.Keep != nil && b.Keep(key) }

// BlankStrings tapa cada texto de v (mapas y listas, a cualquier
// profundidad). Los números, booleanos y null, y la forma de v, no cambian. Devuelve el
// valor nuevo y cuántos textos cambió.
func BlankStrings(v any, b Blanks) (any, int) {
	switch x := v.(type) {
	case string:
		if b.done(x) {
			return x, 0
		}
		return b.Marker, 1
	case map[string]any:
		n := 0
		for k, e := range x {
			if b.keep(k) {
				continue
			}
			var c int
			x[k], c = BlankStrings(e, b)
			n += c
		}
		return x, n
	case []any:
		n := 0
		for i, e := range x {
			var c int
			x[i], c = BlankStrings(e, b)
			n += c
		}
		return x, n
	}
	return v, 0
}

// DeleteKeys borra de v, a cualquier profundidad, las claves que drop elige,
// sin entrar en las de skip (opcional). Devuelve cuántas borró.
func DeleteKeys(v any, drop, skip func(key string) bool) int {
	n := 0
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			switch {
			case skip != nil && skip(k):
			case drop(k):
				delete(x, k)
				n++
			default:
				n += DeleteKeys(e, drop, skip)
			}
		}
	case []any:
		for _, e := range x {
			n += DeleteKeys(e, drop, skip)
		}
	}
	return n
}

// WalkObjects llama a f con cada objeto de v (mapas y listas, a cualquier
// profundidad), de fuera adentro. Si f devuelve false, no entra en él.
func WalkObjects(v any, f func(obj map[string]any) bool) {
	switch x := v.(type) {
	case map[string]any:
		if !f(x) {
			return
		}
		for _, e := range x {
			WalkObjects(e, f)
		}
	case []any:
		for _, e := range x {
			WalkObjects(e, f)
		}
	}
}

// MapStrings aplica f a cada texto de v (mapas y listas, a cualquier
// profundidad). f devuelve el texto nuevo y si cambió. Devuelve el valor
// nuevo y cuántos cambió.
func MapStrings(v any, f func(s string) (string, bool)) (any, int) {
	switch x := v.(type) {
	case string:
		if s, ok := f(x); ok {
			return s, 1
		}
		return x, 0
	case map[string]any:
		n := 0
		for k, e := range x {
			var c int
			x[k], c = MapStrings(e, f)
			n += c
		}
		return x, n
	case []any:
		n := 0
		for i, e := range x {
			var c int
			x[i], c = MapStrings(e, f)
			n += c
		}
		return x, n
	}
	return v, 0
}

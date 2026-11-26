package pathmap

import (
	"bytes"
	"encoding/json"
)

// Ayudas para los filtros que cambian registros JSONL enteros (p. ej. lo
// que sale hacia un grupo, app.ShareScrubber), no solo rutas de claves.

// EditRecord decodifica line como objeto JSON (los números se conservan tal
// cual), llama a edit y, solo si edit dice que cambió algo, lo vuelve a
// codificar en una línea sin escapar HTML. Una línea que no es un objeto
// JSON, o que no cambia, se devuelve igual, byte a byte.
func EditRecord(line []byte, edit func(rec map[string]any) bool) []byte {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return line
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var rec map[string]any
	if err := dec.Decode(&rec); err != nil || dec.More() {
		return line
	}
	if !edit(rec) {
		return line
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rec); err != nil {
		return line
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}

// BlankStrings cambia por marker cada texto de v (mapas y listas, a
// cualquier profundidad), salvo los valores de las claves que keep conserva.
// Los números, booleanos y null, y la forma de v, no cambian. Devuelve el
// valor nuevo y cuántos textos cambió.
func BlankStrings(v any, marker string, keep func(key string) bool) (any, int) {
	switch x := v.(type) {
	case string:
		if x == marker {
			return x, 0
		}
		return marker, 1
	case map[string]any:
		n := 0
		for k, e := range x {
			if keep != nil && keep(k) {
				continue
			}
			var c int
			x[k], c = BlankStrings(e, marker, keep)
			n += c
		}
		return x, n
	case []any:
		n := 0
		for i, e := range x {
			var c int
			x[i], c = BlankStrings(e, marker, keep)
			n += c
		}
		return x, n
	}
	return v, 0
}

// DeleteKeys borra de v, a cualquier profundidad, las claves de keys.
// Devuelve cuántas borró.
func DeleteKeys(v any, keys map[string]bool) int {
	n := 0
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if keys[k] {
				delete(x, k)
				n++
				continue
			}
			n += DeleteKeys(e, keys)
		}
	case []any:
		for _, e := range x {
			n += DeleteKeys(e, keys)
		}
	}
	return n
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

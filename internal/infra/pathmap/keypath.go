package pathmap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// KeyPath es una ruta de claves JSON desde la raíz de la línea. "*" en la
// posición de un array significa cada elemento. Ejemplos: {"cwd"},
// {"payload","cwd"}, {"payload","runtime_workspace_roots","*"}.
type KeyPath []string

// anyElem es el comodín de elemento de array.
const anyElem = "*"

// trie agrupa las rutas de claves para recorrer cada línea una sola vez.
type trie struct {
	kids map[string]*trie
	leaf bool
}

func buildTrie(paths []KeyPath) *trie {
	t := &trie{}
	for _, p := range paths {
		if len(p) == 0 {
			continue
		}
		cur := t
		for _, k := range p {
			if cur.kids == nil {
				cur.kids = map[string]*trie{}
			}
			next := cur.kids[k]
			if next == nil {
				next = &trie{}
				cur.kids[k] = next
			}
			cur = next
		}
		cur.leaf = true
	}
	return t
}

// span es un valor de texto localizado en la línea: [start,end) en bytes.
type span struct{ start, end int }

// collect localiza en raw (que empieza en la posición base de la línea) los
// valores de texto que corresponden a las hojas de t.
func collect(raw []byte, base int, t *trie, out *[]span) error {
	if t.leaf && isString(raw) {
		*out = append(*out, span{base, base + len(raw)})
	}
	if len(t.kids) == 0 || !isContainer(raw) {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	isArray := tok == json.Delim('[')
	for dec.More() {
		if err := collectChild(dec, raw, base, t, isArray, out); err != nil {
			return err
		}
	}
	return nil
}

// collectChild procesa el siguiente elemento (o par clave-valor) de dec.
func collectChild(dec *json.Decoder, raw []byte, base int, t *trie, isArray bool, out *[]span) error {
	child, err := nextChild(dec, t, isArray)
	if err != nil {
		return err
	}
	var v json.RawMessage
	if err := dec.Decode(&v); err != nil {
		return err
	}
	if child == nil {
		return nil
	}
	end := int(dec.InputOffset())
	start := end - len(v)
	if start < 0 || end > len(raw) || !bytes.Equal(raw[start:end], v) {
		return errors.New("no se pudo localizar el valor en la línea original")
	}
	return collect(v, base+start, child, out)
}

func isString(raw []byte) bool { return len(raw) > 0 && raw[0] == '"' }

func isContainer(raw []byte) bool { return len(raw) > 0 && (raw[0] == '{' || raw[0] == '[') }

// nextChild lee la clave siguiente (si es un objeto) y devuelve su subárbol.
func nextChild(dec *json.Decoder, t *trie, isArray bool) (*trie, error) {
	if isArray {
		return t.kids[anyElem], nil
	}
	kt, err := dec.Token()
	if err != nil {
		return nil, err
	}
	k, ok := kt.(string)
	if !ok {
		return nil, fmt.Errorf("clave inesperada: %v", kt)
	}
	return t.kids[k], nil
}

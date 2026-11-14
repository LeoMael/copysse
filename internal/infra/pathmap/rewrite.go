package pathmap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// RewriteLine traduce con m los valores de texto de line que están en paths
// y deja intacto todo lo demás, byte a byte (espacios, orden, escapes). Los
// valores que no son texto, o que m no traduce, no cuentan como cambio.
// Líneas en blanco y JSON válido que no es objeto: sin cambios y sin error.
// JSON inválido: línea intacta y error.
func RewriteLine(line []byte, paths []KeyPath, m Mapper) (out []byte, changed bool, err error) {
	return rewriteLine(line, buildTrie(paths), m)
}

// repl es un reemplazo: el tramo original, sus bytes nuevos y el valor.
type repl struct {
	span
	data   []byte
	newVal string
}

func rewriteLine(line []byte, t *trie, m Mapper) ([]byte, bool, error) {
	if len(bytes.TrimSpace(line)) == 0 {
		return line, false, nil
	}
	if !json.Valid(line) {
		return line, false, errors.New("JSON inválido")
	}
	if m == nil {
		return line, false, nil
	}
	spans, err := locate(line, t)
	if err != nil {
		return line, false, err
	}
	repls, err := plan(line, spans, m)
	if err != nil || len(repls) == 0 {
		return line, false, err
	}
	buf := splice(line, repls)
	if err := verify(buf, t, repls); err != nil {
		return line, false, err
	}
	return buf, true, nil
}

// locate devuelve los tramos de texto en paths, en orden.
func locate(line []byte, t *trie) ([]span, error) {
	trimmed := bytes.TrimLeft(line, " \t\r\n")
	off := len(line) - len(trimmed)
	var spans []span
	if err := collect(bytes.TrimRight(trimmed, " \t\r\n"), off, t, &spans); err != nil {
		return nil, err
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	return spans, nil
}

// plan decide qué tramos cambian y cómo se codifican.
func plan(line []byte, spans []span, m Mapper) ([]repl, error) {
	var repls []repl
	for _, sp := range spans {
		var old string
		if err := json.Unmarshal(line[sp.start:sp.end], &old); err != nil {
			return nil, fmt.Errorf("decodificando un valor: %w", err)
		}
		nv, ok := m(old)
		if !ok || nv == old {
			continue
		}
		enc, err := encodeString(nv)
		if err != nil {
			return nil, err
		}
		repls = append(repls, repl{sp, enc, nv})
	}
	return repls, nil
}

// splice copia line sustituyendo los tramos de repls.
func splice(line []byte, repls []repl) []byte {
	size := len(line)
	for _, r := range repls {
		size += len(r.data) - (r.end - r.start)
	}
	buf := make([]byte, 0, size)
	prev := 0
	for _, r := range repls {
		buf = append(buf, line[prev:r.start]...)
		buf = append(buf, r.data...)
		prev = r.end
	}
	return append(buf, line[prev:]...)
}

// verify comprueba que buf es JSON válido y tiene los valores nuevos donde
// tocan.
func verify(buf []byte, t *trie, repls []repl) error {
	if !json.Valid(buf) {
		return errors.New("la línea reescrita no es JSON válido")
	}
	after, err := locate(buf, t)
	if err != nil {
		return err
	}
	want := make(map[int]string, len(repls))
	shift := 0
	for _, r := range repls {
		want[r.start+shift] = r.newVal
		shift += len(r.data) - (r.end - r.start)
	}
	found := 0
	for _, sp := range after {
		w, ok := want[sp.start]
		if !ok {
			continue
		}
		var got string
		if err := json.Unmarshal(buf[sp.start:sp.end], &got); err != nil || got != w {
			return fmt.Errorf("verificación fallida en la posición %d", sp.start)
		}
		found++
	}
	if found != len(repls) {
		return errors.New("verificación fallida: no se encontraron los valores reescritos")
	}
	return nil
}

// encodeString codifica s como string JSON sin escapar HTML ni salto final.
func encodeString(s string) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, fmt.Errorf("codificando %q: %w", s, err)
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

package fsx

import (
	"bytes"
	"strings"
)

// appendMissingLines devuelve old seguido de las líneas de add que no estén
// ya en old ni repetidas en add (comparadas sin espacios a los lados; las
// vacías se ignoran) y cuántas añadió. old nunca se altera: si no termina en
// salto de línea se le añade uno. Si old usa "\r\n", las líneas nuevas
// también. No hay límite de longitud de línea.
func appendMissingLines(old, add []byte) ([]byte, int) {
	eol := "\n"
	if bytes.Contains(old, []byte("\r\n")) {
		eol = "\r\n"
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(old), "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var b bytes.Buffer
	b.Write(old)
	n := 0
	for _, l := range strings.Split(string(add), "\n") {
		l = strings.TrimRight(l, "\r")
		t := strings.TrimSpace(l)
		if t == "" || have[t] {
			continue
		}
		if n == 0 && len(old) > 0 && old[len(old)-1] != '\n' {
			b.WriteString(eol)
		}
		have[t] = true
		b.WriteString(l)
		b.WriteString(eol)
		n++
	}
	return b.Bytes(), n
}

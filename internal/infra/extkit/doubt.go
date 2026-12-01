package extkit

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// Un encabezado se lee aquí con yaml.v3, pero quien lo ejecuta es otro: Claude
// (Bun.YAML, con un cierre «---» en cualquier sitio y, si falla, otra lectura
// línea a línea), Codex (Rust, recorta los espacios de cada delimitador) o agy
// (Go). doubtOf marca lo que esos lectores pueden entender de otra manera.

// doubtOf dice por qué yamlPart (ya leído como root) es ambiguo ("" = no).
func doubtOf(yamlPart []byte, root *yaml.Node) string {
	switch {
	case oddRune(yamlPart):
		return "trae caracteres de control o saltos de línea raros"
	case hasMarkerLine(yamlPart):
		return "trae varios documentos o directivas YAML"
	case !sameUntilDashes(yamlPart):
		return "trae otro --- dentro"
	}
	return nodeDoubt(root, true)
}

// oddRune: controles, saltos que no son \n o \r (unos lectores de YAML cortan
// la línea en ellos y otros no), BOM en medio o bytes que no son UTF-8.
func oddRune(b []byte) bool {
	if !utf8.Valid(b) {
		return true
	}
	for _, r := range string(b) {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
		case unicode.IsControl(r), r == 0x2028, r == 0x2029, r == 0xFEFF:
			return true
		}
	}
	return bytes.Contains(bytes.ReplaceAll(b, []byte("\r\n"), nil), []byte("\r"))
}

// hasMarkerLine: una línea «...» o «%…», o un --- que no es el cierre.
func hasMarkerLine(b []byte) bool {
	for rest := b; len(rest) > 0; {
		line, next, _ := nextLine(rest)
		t := trimLine(line)
		if strings.HasPrefix(t, "...") || strings.HasPrefix(t, "%") || strings.HasPrefix(t, "---") {
			return true
		}
		rest = next
	}
	return false
}

// sameUntilDashes: si el YAML lleva «---» en medio de una línea, Claude lo
// corta ahí; lo de antes tiene que leerse igual de bien por sí solo.
func sameUntilDashes(b []byte) bool {
	i := bytes.Index(b, fmDelim)
	if i < 0 {
		return true
	}
	_, err := decodeRoot(b[:i])
	return err == nil
}

// nodeDoubt busca lo que cada lector de YAML resuelve a su manera: anclas y
// alias, claves fusionadas, etiquetas propias, claves que no son un texto y
// claves repetidas en el encabezado.
func nodeDoubt(n *yaml.Node, top bool) string {
	switch {
	case n.Anchor != "" || n.Kind == yaml.AliasNode:
		return "usa anclas o alias de YAML"
	case n.Style&yaml.TaggedStyle != 0:
		return "usa etiquetas de YAML"
	}
	if n.Kind == yaml.MappingNode {
		if why := keyDoubt(n, top); why != "" {
			return why
		}
	}
	for _, c := range n.Content {
		if why := nodeDoubt(c, false); why != "" {
			return why
		}
	}
	return ""
}

func keyDoubt(n *yaml.Node, top bool) string {
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i]
		switch {
		case k.Kind != yaml.ScalarNode:
			return "tiene claves que no son un texto"
		case k.Value == "<<":
			return "fusiona claves de YAML (<<)"
		case top && seen[k.Value]:
			return "repite claves"
		}
		seen[k.Value] = true
	}
	return ""
}

// looksDelim: la línea es --- para quien recorta cualquier espacio.
func looksDelim(line []byte) bool { return trimLine(line) == string(fmDelim) }

// startsLikeDelim: lo primero que no está en blanco es una línea ---.
func startsLikeDelim(b []byte) bool {
	for rest := b; len(rest) > 0; {
		line, next, _ := nextLine(rest)
		if t := trimLine(line); t != "" {
			return t == string(fmDelim)
		}
		rest = next
	}
	return false
}

// trimLine quita por los dos lados lo que alguna herramienta toma por espacio:
// los de Unicode y los de JavaScript (U+FEFF), y los de ancho cero.
func trimLine(line []byte) string {
	return strings.TrimFunc(string(line), func(r rune) bool {
		return unicode.IsSpace(r) || r == 0xFEFF || unicode.Is(unicode.Cf, r)
	})
}

package extkit

import (
	"bytes"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// heading es el encabezado de un Markdown tal como lo pueden leer las
// herramientas: línea a línea (Codex, agy, Parse) y como Claude Code, que lo
// cierra en el primer «---» que encuentra, esté donde esté.
type heading struct {
	readings []*Frontmatter
	text     []byte // todo lo que alguna toma por encabezado
	doubt    string // por qué no se sabe qué lee alguna ("" = se sabe)
}

// jsSpace es \s de JavaScript.
const jsSpace = `[\s\x0b\x{a0}\x{feff}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}]`

// claudeOpen es la apertura para Claude Code (2.1.333: /^---\s*\n/).
var claudeOpen = regexp.MustCompile(`^---` + jsSpace + `*\n`)

func readHeading(data []byte) heading {
	rest := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var h heading
	if fm, body, err := Parse(data); err == nil && fm.Doubt() == "" {
		return heading{readings: []*Frontmatter{fm}, text: data[:len(data)-len(body)]}
	}
	first, after, ok := nextLine(rest)
	switch {
	case !ok:
		return h
	case !looksDelim(first):
		if startsLikeDelim(rest) { // tras líneas en blanco: unas lo toman por encabezado y otras no
			return readHeading(trimBlankLines(rest))
		}
		return h
	case !isDelim(first):
		h.note("la primera línea es un --- con espacios que cada herramienta lee a su manera")
	}
	h.readBlocks(rest, after)
	switch {
	case len(h.readings) > 0: // quien no lo entiende no lee nada
	case len(h.text) > 0:
		h.note("no es YAML válido")
	default:
		h.text = after // sin cerrar: ninguna que se conozca lo lee
	}
	return h
}

// readBlocks lee los bloques que toma cada herramienta: hasta la línea de
// cierre, hasta una con espacios y hasta el primer «---» (Claude Code).
func (h *heading) readBlocks(rest, after []byte) {
	if block, _, err := splitAtClose(after); err == nil {
		h.read(block)
	}
	if block, ok := untilLooseClose(after); ok {
		h.read(block)
	}
	if open := claudeOpen.Find(rest); open != nil {
		if i := bytes.Index(rest[len(open):], fmDelim); i >= 0 {
			h.read(rest[len(open) : len(open)+i])
		}
	}
}

// untilLooseClose es el bloque para quien recorta cualquier espacio del cierre
// (Codex).
func untilLooseClose(after []byte) ([]byte, bool) {
	for rest := after; len(rest) > 0; {
		line, next, _ := nextLine(rest)
		if looksDelim(line) {
			return after[:len(after)-len(rest)], true
		}
		rest = next
	}
	return nil, false
}

// trimBlankLines quita las líneas en blanco del principio.
func trimBlankLines(b []byte) []byte {
	for len(b) > 0 {
		line, next, _ := nextLine(b)
		if trimLine(line) != "" {
			return b
		}
		b = next
	}
	return b
}

func (h *heading) note(why string) {
	if h.doubt == "" {
		h.doubt = why
	}
}

// read añade la lectura de un bloque.
func (h *heading) read(block []byte) {
	if len(block) > len(h.text) {
		h.text = block
	}
	if oddRune(block) {
		h.note("trae caracteres de control o saltos de línea raros")
	}
	fm, err := decodeRoot(block)
	if err != nil {
		fm, err = decodeRoot(quoteLikeClaude(block))
	}
	if err != nil {
		return
	}
	if why := nodeDoubt(fm.root, true); why != "" {
		h.note(why)
	}
	if hasDirective(block) {
		h.note("trae varios documentos o directivas YAML")
	}
	h.readings = append(h.readings, fm)
}

// hasDirective: una línea «...» o «%…», o un --- que empieza la línea (dos
// documentos).
func hasDirective(b []byte) bool {
	for rest := b; len(rest) > 0; {
		line, next, _ := nextLine(rest)
		if t := string(line); strings.HasPrefix(t, "...") || strings.HasPrefix(t, "%") || strings.HasPrefix(t, "---") {
			return true
		}
		rest = next
	}
	return false
}

var (
	plainLine = regexp.MustCompile(`^([a-zA-Z_-]+):[ \t]+(\S.*)$`)
	needQuote = regexp.MustCompile("[{}\\[\\]*&#!|>%@`]|: ")
	leadTabs  = regexp.MustCompile(`(?m)^\t+`)
)

// quoteLikeClaude es la segunda lectura de Claude Code (2.1.333) cuando el
// YAML no es válido: entrecomilla los valores de una línea con «: » u otros
// signos («description: Úsalo cuando: …») y cambia los tabuladores del
// principio por espacios. Codex y agy no leen un encabezado así.
func quoteLikeClaude(block []byte) []byte {
	lines := strings.Split(strings.ReplaceAll(string(block), "\r\n", "\n"), "\n")
	for i, l := range lines {
		m := plainLine.FindStringSubmatch(l)
		if m == nil || quoted(m[2]) || isList(m[2]) || !needQuote.MatchString(m[2]) {
			continue
		}
		lines[i] = m[1] + `: "` + strings.ReplaceAll(strings.ReplaceAll(m[2], `\`, `\\`), `"`, `\"`) + `"`
	}
	return leadTabs.ReplaceAllFunc([]byte(strings.Join(lines, "\n")), func(t []byte) []byte {
		return bytes.Repeat([]byte("  "), len(t))
	})
}

func quoted(v string) bool {
	return strings.HasPrefix(v, `"`) && strings.HasSuffix(v, `"`) || strings.HasPrefix(v, "'") && strings.HasSuffix(v, "'")
}

// isList: un valor [ ... ] que es una lista YAML.
func isList(v string) bool {
	var doc struct{ V []any }
	return strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") && yaml.Unmarshal([]byte("v: "+v), &doc) == nil
}

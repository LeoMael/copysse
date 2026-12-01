package extkit

import (
	"bytes"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Errores de Parse.
var (
	// ErrFrontmatterUnclosed: hay un '---' de apertura y ningún cierre.
	ErrFrontmatterUnclosed = errors.New("el frontmatter no se cierra con ---")
	// ErrFrontmatterInvalid: el YAML no es válido o no es un mapa.
	ErrFrontmatterInvalid = errors.New("el frontmatter no es YAML válido")
)

// maxFrontmatterBytes limita el YAML que se acepta leer.
const maxFrontmatterBytes = 64 << 10

var fmDelim = []byte("---")

// Frontmatter es el encabezado YAML de un archivo Markdown. Conserva el
// orden, los comentarios y las claves que no conoce, para reescribirlo sin
// perder nada.
type Frontmatter struct {
	root  *yaml.Node // siempre un mapa
	doubt string
}

// Doubt dice por qué el encabezado se puede leer de más de una forma ("" =
// solo de una): otra herramienta puede ver en él claves que aquí no salen.
func (f *Frontmatter) Doubt() string { return f.doubt }

// NewFrontmatter crea un encabezado vacío.
func NewFrontmatter() *Frontmatter {
	return &Frontmatter{root: &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}}
}

// Len es el número de claves.
func (f *Frontmatter) Len() int { return len(f.root.Content) / 2 }

// Keys devuelve las claves en el orden del archivo.
func (f *Frontmatter) Keys() []string {
	keys := make([]string, 0, f.Len())
	for i := 0; i < len(f.root.Content); i += 2 {
		keys = append(keys, f.root.Content[i].Value)
	}
	return keys
}

// Get devuelve el valor de una clave si es un texto, número o booleano
// escalar. Un valor compuesto (lista, mapa) cuenta como ausente: use Map.
func (f *Frontmatter) Get(key string) (string, bool) {
	if v := f.value(key); v != nil && v.Kind == yaml.ScalarNode {
		return v.Value, true
	}
	return "", false
}

// Has indica si la clave existe, sea cual sea su valor.
func (f *Frontmatter) Has(key string) bool { return f.value(key) != nil }

// Set pone un valor de texto, conservando la posición si la clave existía.
func (f *Frontmatter) Set(key, value string) {
	val := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
	if v := f.value(key); v != nil {
		*v = *val
		return
	}
	k := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	f.root.Content = append(f.root.Content, k, val)
}

// Delete quita una clave si existe.
func (f *Frontmatter) Delete(key string) {
	for i := 0; i < len(f.root.Content); i += 2 {
		if f.root.Content[i].Value == key {
			f.root.Content = append(f.root.Content[:i], f.root.Content[i+2:]...)
			return
		}
	}
}

// Map devuelve el encabezado como un mapa genérico.
func (f *Frontmatter) Map() (map[string]any, error) {
	out := map[string]any{}
	if err := f.root.Decode(&out); err != nil {
		return nil, fmt.Errorf("leer el frontmatter como mapa: %w", err)
	}
	return out, nil
}

func (f *Frontmatter) value(key string) *yaml.Node {
	for i := 0; i+1 < len(f.root.Content); i += 2 {
		if f.root.Content[i].Value == key {
			return f.root.Content[i+1]
		}
	}
	return nil
}

// Parse separa el frontmatter (YAML entre dos líneas '---' al principio) del
// cuerpo. Sin '---' inicial devuelve un encabezado vacío y todo el contenido
// como cuerpo. Acepta BOM y fines de línea CRLF. Lo que unas herramientas
// tomarían por delimitador y otras no («---» con espacios raros, «...») es
// ErrFrontmatterInvalid; lo demás que se puede leer de dos formas lo dice
// Doubt.
func Parse(data []byte) (*Frontmatter, []byte, error) {
	rest := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	first, after, ok := nextLine(rest)
	switch {
	case ok && isDelim(first):
	case ok && looksDelim(first):
		return nil, nil, fmt.Errorf("%w: la primera línea es un --- con espacios que cada herramienta lee a su manera", ErrFrontmatterInvalid)
	default:
		fm := NewFrontmatter()
		if startsLikeDelim(rest) {
			fm.doubt = "hay un --- después de líneas en blanco"
		}
		return fm, data, nil
	}
	yamlPart, body, err := splitAtClose(after)
	if err != nil {
		return nil, nil, err
	}
	fm, err := decodeRoot(yamlPart)
	if err != nil {
		return nil, nil, err
	}
	fm.doubt = doubtOf(yamlPart, fm.root)
	return fm, body, nil
}

// splitAtClose devuelve el YAML hasta la línea de cierre y lo que sigue.
func splitAtClose(after []byte) (yamlPart, body []byte, err error) {
	offset := 0
	for rest := after; len(rest) > 0; {
		line, next, _ := nextLine(rest)
		if isDelim(line) {
			return after[:offset], next, nil
		}
		offset += len(rest) - len(next)
		rest = next
	}
	return nil, nil, ErrFrontmatterUnclosed
}

func decodeRoot(yamlPart []byte) (*Frontmatter, error) {
	if len(yamlPart) > maxFrontmatterBytes {
		return nil, fmt.Errorf("%w: pasa de %d KiB", ErrFrontmatterInvalid, maxFrontmatterBytes>>10)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(yamlPart, &doc); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFrontmatterInvalid, err)
	}
	if doc.Kind == 0 || (len(doc.Content) == 1 && isNull(doc.Content[0])) {
		return NewFrontmatter(), nil
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: debe ser un mapa de claves", ErrFrontmatterInvalid)
	}
	return &Frontmatter{root: doc.Content[0]}, nil
}

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Tag == "!!null" }

// Render escribe el encabezado y el cuerpo. Sin claves no escribe encabezado.
func Render(fm *Frontmatter, body []byte) ([]byte, error) {
	if fm == nil || fm.Len() == 0 {
		return append([]byte(nil), body...), nil
	}
	var buf bytes.Buffer
	buf.WriteString("---\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(fm.root); err != nil {
		return nil, fmt.Errorf("escribir el frontmatter: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("escribir el frontmatter: %w", err)
	}
	buf.WriteString("---\n")
	buf.Write(body)
	return buf.Bytes(), nil
}

// nextLine devuelve la primera línea (sin su fin de línea) y el resto.
func nextLine(b []byte) (line, rest []byte, ok bool) {
	if len(b) == 0 {
		return nil, nil, false
	}
	i := bytes.IndexByte(b, '\n')
	if i < 0 {
		return b, nil, true
	}
	return b[:i], b[i+1:], true
}

func isDelim(line []byte) bool {
	return bytes.Equal(bytes.TrimRight(line, " \t\r"), fmDelim)
}

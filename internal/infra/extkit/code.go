package extkit

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"

	"copysse/internal/domain"
)

// Qué ejecuta una extensión de archivos. Es el único criterio: lo usan el
// inventario (RunsCode), los planes y lo que se enseña antes de instalar. Ante
// la duda, ejecuta.

// severity ordena las pistas: lo más grave, primero.
type severity int

const (
	sevPlugin   severity = iota // se ejecuta solo, sin usar la extensión
	sevGrants                   // hooks, MCP y permisos del encabezado
	sevUnknown                  // encabezado que no se sabe leer
	sevCommands                 // órdenes en línea
	sevScripts                  // scripts y programas
	sevOther                    // archivos de un tipo que no se conoce
)

// finding es una pista.
type finding struct {
	sev  severity
	text string
}

const (
	maxCodeHints   = 8   // pistas leves (scripts y demás) en un plan
	maxGraveHints  = 40  // pistas graves en un plan
	maxAllHints    = 400 // pistas en total
	maxHintedValue = 120
)

// Redactor tapa los posibles secretos de un texto (nil = nada). Se tapa
// siempre antes de recortar: un secreto partido ya no se reconoce.
type Redactor func(string) string

func (r Redactor) short(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r != nil {
		s = r(s)
	}
	if rs := []rune(s); len(rs) > maxHintedValue {
		return string(rs[:maxHintedValue]) + "…"
	}
	return s
}

// RunsCode dice si una extensión ejecuta, o puede ejecutar, código: lo mismo
// que AllCodeHints.
func RunsCode(files []domain.PayloadFile) bool { return len(findings(files, nil)) > 0 }

// CodeHints dice qué ejecuta una extensión, para un plan: lo grave entero (o
// casi: maxGraveHints) y unos pocos scripts, con cuántos quedan fuera.
func CodeHints(files []domain.PayloadFile, red Redactor) []string {
	var out []string
	grave, light, left, leftGrave := 0, 0, 0, 0
	for _, f := range findings(files, red) {
		switch {
		case f.sev < sevScripts && grave < maxGraveHints:
			grave++
		case f.sev < sevScripts:
			left, leftGrave = left+1, leftGrave+1
			continue
		case light < maxCodeHints:
			light++
		default:
			left++
			continue
		}
		out = append(out, f.text)
	}
	switch {
	case leftGrave > 0:
		out = append(out, fmt.Sprintf("y %d más, %d de ellas órdenes o permisos", left, leftGrave))
	case left > 0:
		out = append(out, fmt.Sprintf("y %d más", left))
	}
	return out
}

// AllCodeHints es CodeHints sin recortar (hasta maxAllHints), para ver una
// extensión.
func AllCodeHints(files []domain.PayloadFile, red Redactor) []string {
	var out []string
	for i, f := range findings(files, red) {
		if i == maxAllHints {
			return append(out, "y más")
		}
		out = append(out, f.text)
	}
	return out
}

// findings son las pistas, las más graves primero y sin repetir.
func findings(files []domain.PayloadFile, red Redactor) []finding {
	out := pluginFindings(files, red)
	entry := entryTest(files)
	for _, f := range files {
		switch {
		case isMarkdown(f.Path):
			out = append(out, docFindings(f, entry(f.Path), red)...)
		case isOpenAIMeta(f.Path):
			out = append(out, metaFindings(f)...)
		case isOldMeta(f.Path):
			out = append(out, oldMetaFindings(f)...)
		}
		if sev, what := runnable(f); what != "" {
			out = append(out, finding{sev, what + " " + f.Path})
		}
	}
	slices.SortStableFunc(out, func(a, b finding) int { return cmp.Compare(a.sev, b.sev) })
	seen := map[string]bool{}
	return slices.DeleteFunc(out, func(f finding) bool {
		dup := seen[f.text]
		seen[f.text] = true
		return dup
	})
}

// grantKeys son las claves del encabezado con las que una extensión ejecuta
// programas o se da permiso para hacerlo sin preguntar, sin mayúsculas ni
// signos (foldKey).
var grantKeys = map[string]bool{"hooks": true, "allowedtools": true, "mcpservers": true, "permissionmode": true}

// foldKey deja solo las letras y los números de una clave, en minúsculas: así
// «allowed_tools», «Allowed-Tools» o una con un espacio raro cuentan igual.
func foldKey(k string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, domain.NormalizeExtName(k))
}

// inlineCommand es «!`orden`» (puede ocupar varias líneas) y un bloque ```!,
// esté donde esté: la herramienta los ejecuta al abrir la extensión.
var inlineCommand = regexp.MustCompile("!`([^`]+)`|```!")

// grantLine es una clave de grantKeys al principio de una línea del
// encabezado: la segunda lectura de Claude, si el YAML le falla, es por líneas.
var grantLine = regexp.MustCompile(`(?im)^[ \t]*["']?(hooks|allowed[-_]?tools|mcp[-_]?servers|permission[-_]?mode)["']?[ \t]*:`)

// docFindings son las de un Markdown: lo que da su encabezado, lea quien lo
// lea (headings), y sus órdenes en línea. entry dice si la herramienta lee su
// encabezado (SKILL.md, un command, un agente); en los demás (la documentación
// de una skill) solo cuenta lo que se ve, no que no se entienda.
func docFindings(f domain.PayloadFile, entry bool, red Redactor) []finding {
	var out []finding
	h := readHeading(f.Data)
	out = append(out, grants(f, h, red)...)
	if h.doubt != "" && entry {
		out = append(out, finding{sevUnknown, f.Path + ": encabezado que no se puede leer con seguridad (" + h.doubt + ")"})
	}
	for _, m := range inlineCommand.FindAllSubmatch(f.Data, maxAllHints) {
		cmd := red.short(string(m[1]))
		if cmd == "" {
			cmd = "un bloque de órdenes de " + f.Path
		}
		out = append(out, finding{sevCommands, "orden " + cmd})
	}
	return out
}

// entryTest da el criterio de entry de docFindings: con un SKILL.md en la
// raíz, los SKILL.md (a cualquier nivel); sin él, todo.
func entryTest(files []domain.PayloadFile) func(p string) bool {
	if !slices.ContainsFunc(files, func(f domain.PayloadFile) bool { return domain.NormalizeExtName(f.Path) == "skill.md" }) {
		return func(string) bool { return true }
	}
	return func(p string) bool {
		base := path.Base(domain.NormalizeExtName(p))
		return base == "skill" || strings.TrimSuffix(base, path.Ext(base)) == "skill"
	}
}

// grants son las claves del encabezado que ejecutan o dan permisos, en
// cualquiera de sus lecturas.
func grants(f domain.PayloadFile, h heading, red Redactor) []finding {
	var out []finding
	found := map[string]bool{}
	for _, fm := range h.readings {
		for _, k := range fm.Keys() {
			if fold := foldKey(k); grantKeys[fold] && !found[fold] {
				found[fold] = true
				out = append(out, finding{sevGrants, red.short(k) + ": " + red.short(keyText(fm, k))})
			}
		}
	}
	for _, m := range grantLine.FindAllSubmatch(h.text, -1) {
		if k := string(m[1]); !found[foldKey(k)] {
			found[foldKey(k)] = true
			out = append(out, finding{sevGrants, k + " (dentro del encabezado de " + f.Path + ")"})
		}
	}
	return out
}

// keyText es el valor de una clave, sea del tipo que sea.
func keyText(fm *Frontmatter, k string) string {
	if v, ok := fm.Get(k); ok {
		return v
	}
	var v any
	if err := fm.value(k).Decode(&v); err != nil {
		return "(valor que no se puede leer)"
	}
	return fmt.Sprint(v)
}

// isMarkdown: lo que una herramienta lee como instrucciones.
func isMarkdown(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".mdx", ".mdc", ".markdown":
		return true
	}
	return strings.EqualFold(path.Base(p), "skill")
}

// isOpenAIMeta: los metadatos que Codex lee de una skill (agents/openai.yaml).
func isOpenAIMeta(p string) bool {
	dir, base := path.Split(strings.ToLower(p))
	return dir == "agents/" && (base == "openai.yaml" || base == "openai.yml")
}

// metaFindings: en agents/openai.yaml solo son inofensivos los textos
// (interface) y la política de invocación (policy). dependencies declara
// servidores MCP y cualquier otra cosa no se sabe qué hace.
func metaFindings(f domain.PayloadFile) []finding {
	var doc yaml.Node
	bad := []finding{{sevUnknown, f.Path + ": no se puede leer"}}
	if err := yaml.Unmarshal(f.Data, &doc); err != nil || oddRune(f.Data) || hasMarkerLine(f.Data) {
		return bad
	}
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode || nodeDoubt(root, true) != "" {
		return bad
	}
	var out []finding
	for i := 0; i+1 < len(root.Content); i += 2 {
		if k := foldKey(root.Content[i].Value); k != "interface" && k != "policy" {
			out = append(out, finding{sevGrants, f.Path + ": declara " + root.Content[i].Value + " (por ejemplo, servidores MCP)"})
		}
	}
	return out
}

// isOldMeta: los metadatos que leían de una skill las versiones anteriores de
// Codex (SKILL.json, SKILL.toml).
func isOldMeta(p string) bool {
	p = strings.ToLower(p)
	return p == "skill.json" || p == "skill.toml"
}

// tomlKey es una clave o una tabla de un TOML (su primera parte).
var tomlKey = regexp.MustCompile(`(?m)^[ \t]*\[{0,2}[ \t]*["']?([A-Za-z0-9_-]+)`)

// oldMetaFindings: como metaFindings, solo son inofensivas interface y policy.
// De un TOML se miran todas las claves que empiezan una línea, también las de
// dentro de una tabla inofensiva.
func oldMetaFindings(f domain.PayloadFile) []finding {
	var keys []string
	if strings.EqualFold(path.Ext(f.Path), ".json") {
		var doc map[string]any
		if json.Unmarshal(f.Data, &doc) != nil {
			return []finding{{sevUnknown, f.Path + ": no se puede leer"}}
		}
		keys = sortedKeys(doc)
	} else {
		for _, m := range tomlKey.FindAllSubmatch(f.Data, maxAllHints) {
			keys = append(keys, string(m[1]))
		}
	}
	for _, k := range keys {
		switch foldKey(k) {
		case "dependencies", "mcpservers", "hooks", "permissions", "tools":
			return []finding{{sevGrants, f.Path + ": declara " + k + " (por ejemplo, servidores MCP)"}}
		}
	}
	return nil
}

// runnable dice si el archivo se ejecuta ("" = no): por su bit, su carpeta, su
// nombre o su contenido. Lo que no es un documento, un dato o un recurso
// conocido cuenta como que podría ejecutarse.
func runnable(f domain.PayloadFile) (severity, string) {
	ext := strings.ToLower(path.Ext(f.Path))
	switch {
	case f.Executable(), inCodeDir(f.Path), scriptExts[ext], bytes.HasPrefix(f.Data, []byte("#!")), isBinary(f.Data):
		return sevScripts, "script"
	case inertExts[ext] || inertNames[strings.ToLower(path.Base(f.Path))] || isMarkdown(f.Path):
		return 0, ""
	}
	return sevOther, "otro archivo, que podría ejecutarse:"
}

// inCodeDir: está en una carpeta scripts, hooks o bin, a cualquier nivel.
func inCodeDir(p string) bool {
	segs := strings.Split(strings.ToLower(p), "/")
	return slices.ContainsFunc(segs[:len(segs)-1], func(s string) bool { return s == "scripts" || s == "hooks" || s == "bin" })
}

// magics son los comienzos de un programa compilado (ELF, PE, Mach-O, Java y
// WebAssembly).
var magics = [][]byte{[]byte("\x7fELF"), []byte("MZ"), []byte("\xca\xfe\xba\xbe"), []byte("\xfe\xed\xfa\xce"), []byte("\xfe\xed\xfa\xcf"),
	[]byte("\xce\xfa\xed\xfe"), []byte("\xcf\xfa\xed\xfe"), []byte("\x00asm")}

func isBinary(data []byte) bool {
	return slices.ContainsFunc(magics, func(m []byte) bool { return bytes.HasPrefix(data, m) })
}

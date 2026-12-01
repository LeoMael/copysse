package extkit

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"

	"copysse/internal/domain"
)

// TreeSize son los bytes del contenido de un árbol.
func TreeSize(files []domain.PayloadFile) int64 {
	var n int64
	for _, f := range files {
		n += int64(len(f.Data))
	}
	return n
}

// IsScript dice si un archivo de una extensión se ejecuta: tiene bit de
// ejecución, está en scripts/ o hooks/ o es un script por su nombre.
func IsScript(f domain.PayloadFile) bool {
	return f.Executable() || strings.HasPrefix(f.Path, "scripts/") || strings.HasPrefix(f.Path, "hooks/") ||
		scriptExts[strings.ToLower(path.Ext(f.Path))]
}

// codeKeys son las claves del encabezado con las que una extensión ejecuta
// programas o se da permiso para hacerlo sin preguntar.
var codeKeys = []string{"hooks", "allowed-tools", "mcpServers", "permissionMode"}

// inlineCommand es «!`orden`» (o un bloque ```!) en un Markdown: la herramienta
// la ejecuta al abrir la extensión.
var inlineCommand = regexp.MustCompile("!`([^`\n]+)`|(?m)^[ \t]*```!")

const (
	maxCodeHints   = 8
	maxHintedValue = 120
)

// CodeHints dice qué ejecuta una extensión de archivos, para enseñarlo antes
// de instalarla: sus scripts, las claves del encabezado que ejecutan o dan
// permisos (hooks, allowed-tools…) y las órdenes en línea. Vacío si no se ve
// nada que ejecute. Es más estricto que RunsCode: aquí cuentan también los
// permisos que se da a sí misma.
func CodeHints(files []domain.PayloadFile) []string {
	var out []string
	for _, f := range files {
		if IsScript(f) {
			out = append(out, "script "+f.Path)
		}
	}
	for _, f := range files {
		if strings.EqualFold(path.Ext(f.Path), ".md") {
			out = append(out, docHints(f)...)
		}
	}
	if n := len(out); n > maxCodeHints {
		out = append(out[:maxCodeHints], fmt.Sprintf("y %d más", n-maxCodeHints))
	}
	return out
}

// docHints son las de un Markdown. Un encabezado que no se puede leer cuenta:
// la herramienta podría leer en él lo que aquí no se ve.
func docHints(f domain.PayloadFile) []string {
	var out []string
	fm, _, err := Parse(f.Data)
	switch {
	case err != nil:
		out = append(out, f.Path+": encabezado que no se puede leer")
	default:
		for _, k := range codeKeys {
			if fm.Has(k) {
				out = append(out, hintKey(fm, k))
			}
		}
	}
	for _, m := range inlineCommand.FindAllSubmatch(f.Data, -1) {
		cmd := string(bytes.TrimSpace(m[1]))
		if cmd == "" {
			cmd = "un bloque de órdenes de " + f.Path
		}
		out = append(out, "orden "+cut(cmd))
	}
	return out
}

func hintKey(fm *Frontmatter, k string) string {
	if v, ok := fm.Get(k); ok {
		return k + ": " + cut(strings.Join(strings.Fields(v), " "))
	}
	all, err := fm.Map()
	if err != nil {
		return k
	}
	return k + ": " + cut(fmt.Sprint(all[k]))
}

func cut(s string) string {
	if r := []rune(s); len(r) > maxHintedValue {
		return string(r[:maxHintedValue]) + "…"
	}
	return s
}

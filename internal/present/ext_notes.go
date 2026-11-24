package present

import (
	"regexp"
	"strconv"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// extNote es un aviso de una o más extensiones que sale una sola vez, con su
// número.
type extNote struct {
	n     int
	w     domain.Warning // el de la primera extensión que lo tiene
	shape domain.Warning // el mismo sin el nombre de la extensión
	count int
}

// extNotes agrupa los avisos de un inventario: los que dicen lo mismo de
// extensiones distintas (solo cambia el nombre) son un único aviso.
type extNotes struct {
	list  []*extNote
	index map[string]*extNote
}

// extNoteName es lo que sustituye al nombre de la extensión en un aviso
// compartido.
const extNoteName = "«nombre»"

// newExtNotes numera los avisos de los grupos, en el orden en que salen.
// WarnShared no cuenta: la cabecera, la columna ALCANCE y ExtSharedNote ya
// dicen que algo es de todas las cuentas.
func newExtNotes(groups []extGroup) *extNotes {
	ns := &extNotes{index: map[string]*extNote{}}
	for _, g := range groups {
		for _, e := range g.items {
			for _, w := range e.Warnings {
				if w.Code != domain.WarnShared {
					ns.add(e, w)
				}
			}
		}
	}
	return ns
}

func (ns *extNotes) add(e domain.Extension, w domain.Warning) {
	shape := domain.Warning{Code: w.Code, Text: warnShape(w.Text, e.Name)}
	k := noteKey(shape)
	if n, ok := ns.index[k]; ok {
		n.count++
		return
	}
	n := &extNote{n: len(ns.list) + 1, w: w, shape: shape, count: 1}
	ns.list, ns.index[k] = append(ns.list, n), n
}

func noteKey(w domain.Warning) string { return w.Code + "\x00" + w.Text }

// marks son los números de los avisos de e (¹ ²…), sin repetir.
func (ns *extNotes) marks(e domain.Extension) string {
	var out []string
	seen := map[int]bool{}
	for _, w := range e.Warnings {
		if w.Code == domain.WarnShared {
			continue
		}
		n := ns.index[noteKey(domain.Warning{Code: w.Code, Text: warnShape(w.Text, e.Name)})]
		if n != nil && !seen[n.n] {
			seen[n.n] = true
			out = append(out, superscript(n.n))
		}
	}
	return strings.Join(out, " ")
}

// lines es la lista «Avisos»: cada aviso una vez, con su número y, si lo
// comparten varias extensiones, cuántas son.
func (ns *extNotes) lines() Lines {
	if len(ns.list) == 0 {
		return nil
	}
	out := info("", "Avisos")
	for _, n := range ns.list {
		w := n.w
		suffix := ""
		if n.count > 1 {
			w, suffix = n.shape, " ("+text.Pluralf(n.count, "%d extensión", "%d extensiones")+")"
		}
		for _, l := range ExtWarnings([]domain.Warning{w}) {
			l.Text = "  " + superscript(n.n) + " " + l.Text + suffix
			out = append(out, l)
		}
	}
	return out
}

// warnShape es el texto de un aviso sin el nombre de la extensión (entre
// comillas o suelto), para reconocer el mismo aviso en varias.
func warnShape(txt, name string) string {
	if name == "" {
		return txt
	}
	txt = strings.ReplaceAll(txt, strconv.Quote(name), extNoteName)
	re := regexp.MustCompile(`(^|[\s(])` + regexp.QuoteMeta(name) + `([\s:,.)]|$)`)
	return re.ReplaceAllString(txt, "${1}"+extNoteName+"${2}")
}

// superscript escribe n con cifras en alto: ¹, ², ¹⁰…
func superscript(n int) string {
	const digits = "⁰¹²³⁴⁵⁶⁷⁸⁹"
	var b strings.Builder
	for _, d := range strconv.Itoa(n) {
		b.WriteString(string([]rune(digits)[d-'0']))
	}
	return b.String()
}

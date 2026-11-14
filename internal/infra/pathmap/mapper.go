package pathmap

import "strings"

// Mapper traduce una ruta; ok=false si no cae en ninguna regla.
type Mapper func(string) (string, bool)

// Pair es una regla: From y todo lo que cuelga de él pasa a To.
type Pair struct{ From, To string }

// New devuelve un Mapper con las reglas en orden (gana la primera que casa).
// Cada regla:
//   - respeta los límites de componente (/a/b no casa con /a/bc);
//   - admite rutas Unix o Windows en cualquiera de los dos lados, y el resto
//     tras la raíz pasa al separador del destino;
//   - con origen Windows, '\' y '/' son equivalentes y el prefijo se compara
//     sin distinguir mayúsculas;
//   - ignora los separadores finales de From y To.
//
// Las URI file:// se traducen por su ruta y se devuelven como URI
// (file:///C:/x para Windows). Las reglas con From o To vacíos se ignoran.
func New(pairs ...Pair) Mapper {
	var rules []rule
	for _, p := range pairs {
		if r, ok := newRule(p); ok {
			rules = append(rules, r)
		}
	}
	return func(s string) (string, bool) {
		p, uri := cutFileURI(s)
		if p == "" {
			return "", false
		}
		for _, r := range rules {
			if v, ok := r.apply(p); ok {
				if uri {
					return toFileURI(v), true
				}
				return v, true
			}
		}
		return "", false
	}
}

type rule struct {
	src, dst       string
	srcWin, dstWin bool
}

func newRule(p Pair) (rule, bool) {
	from, _ := cutFileURI(p.From)
	to, _ := cutFileURI(p.To)
	if from == "" || to == "" {
		return rule{}, false
	}
	r := rule{srcWin: isWindows(from), dstWin: isWindows(to)}
	r.src = strings.TrimRight(from, seps(r.srcWin))
	r.dst = strings.TrimRight(to, seps(r.dstWin))
	return r, true
}

// apply traduce p si cuelga de la raíz de origen.
func (r rule) apply(p string) (string, bool) {
	if len(p) < len(r.src) {
		return "", false
	}
	head, rest := p[:len(r.src)], p[len(r.src):]
	if r.srcWin {
		if !strings.EqualFold(toSlash(head), toSlash(r.src)) {
			return "", false
		}
	} else if head != r.src {
		return "", false
	}
	if rest != "" && !isSep(rest[0], r.srcWin) {
		return "", false // no es límite de componente: /a/b frente a /a/bc
	}
	return r.join(rest), true
}

// join pega el resto a la raíz de destino con el separador de destino.
func (r rule) join(rest string) string {
	sep := byte('/')
	if r.dstWin {
		sep = '\\'
	}
	var b strings.Builder
	b.Grow(len(r.dst) + len(rest) + 1)
	b.WriteString(r.dst)
	for i := 0; i < len(rest); i++ {
		c := rest[i]
		if isSep(c, r.srcWin) {
			c = sep
		}
		b.WriteByte(c)
	}
	res := b.String()
	switch {
	case res == "":
		return "/" // raíz Unix recortada
	case isDrive(res):
		return res + `\` // raíz de unidad recortada
	}
	return res
}

package app

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// CopysseState es cómo está el copysse del servidor respecto al de aquí.
type CopysseState string

// Estados de CopysseState.
const (
	CopysseMissing  CopysseState = "missing"
	CopysseCurrent  CopysseState = "current"
	CopysseNewer    CopysseState = "newer"
	CopysseOutdated CopysseState = "outdated"
	CopysseUnknown  CopysseState = "unknown" // no se pueden comparar
)

// Clases de versión: exacta (v1.2.3), una compilación de después de ella
// (v1.2.3-4-gabcdef, v1.2.3-dirty) o una previa (v1.2.3-rc1) o de después de
// una previa (v1.2.3-rc1-4-gabcdef).
const (
	verPre = iota
	verExact
	verAfter
)

type copysseVer struct {
	base  [3]int
	kind  int
	raw   string
	after bool // una compilación de después de la etiqueta
	dirty bool
	n     int // los commits de después (git describe)
	pre   pre
}

// pre es la clase de una previa (en orden alfabético: alpha, beta, rc) y su
// número (0 sin él).
type pre struct {
	class string
	n     int
}

var (
	copysseVerRe = regexp.MustCompile(`^v?(\d{1,6})\.(\d{1,6})\.(\d{1,6})(?:-(.+))?$`)
	afterRe      = regexp.MustCompile(`^(?:(\d{1,6})-g[0-9a-f]{4,64}(-dirty)?|(dirty))$`)
	preRe        = regexp.MustCompile(`(?i)^(alpha|beta|rc)(?:[.-]?(\d{1,9}))?(?:-(\d{1,6}-g.*|dirty))?$`)
	// looseRe: la base de una versión con un sufijo que no se entiende.
	looseRe = regexp.MustCompile(`^v?(\d{1,6})\.(\d{1,6})\.(\d{1,6})(?:([-+]).*)?$`)
)

// cleanVersion quita «copysse » de lo que dice `copysse version`.
func cleanVersion(s string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "copysse "))
}

// parseCopysse lee una versión; false si no se puede comparar («0.1.0-dev»,
// un hash suelto, vacía…).
func parseCopysse(s string) (copysseVer, bool) {
	v := copysseVer{raw: cleanVersion(s), kind: verExact}
	m := copysseVerRe.FindStringSubmatch(v.raw)
	if m == nil {
		return v, false
	}
	for i := range v.base {
		v.base[i], _ = strconv.Atoi(m[i+1])
	}
	if m[4] == "" {
		return v, true
	}
	if p := preRe.FindStringSubmatch(m[4]); p != nil {
		v.kind, v.pre.class = verPre, strings.ToLower(p[1])
		v.pre.n, _ = strconv.Atoi(p[2])
		ok := p[3] == "" || v.setAfter(p[3])
		return v, ok
	}
	v.kind = verAfter
	ok := v.setAfter(m[4])
	return v, ok
}

// setAfter lee lo que git describe pone detrás de la etiqueta.
func (v *copysseVer) setAfter(tail string) bool {
	m := afterRe.FindStringSubmatch(tail)
	if m == nil {
		return false
	}
	v.after, v.dirty = true, m[2] != "" || m[3] != ""
	v.n, _ = strconv.Atoi(m[1]) // «dirty»: ninguno
	return true
}

func (v copysseVer) cmpBase(o copysseVer) int {
	for i := range v.base {
		if c := cmp.Compare(v.base[i], o.base[i]); c != 0 {
			return c
		}
	}
	return 0
}

// compareCopysse compara el copysse del servidor con el de aquí. Lo que no se
// puede ordenar (dos compilaciones de desarrollo de la misma versión, una
// previa con una de desarrollo, versiones que no se entienden) es
// CopysseUnknown: nunca «al día».
func compareCopysse(remote, local string) CopysseState {
	r, rok := parseCopysse(remote)
	l, lok := parseCopysse(local)
	if !rok || !lok {
		return CopysseUnknown
	}
	if c := r.cmpBase(l); c != 0 {
		return byBase(c, r, l)
	}
	return sameBase(r, l)
}

// byBase: las dos salen de versiones distintas. Una previa y una de después de
// otra versión no se sabe cuál lleva más.
func byBase(c int, r, l copysseVer) CopysseState {
	older, newer := r, l
	if c > 0 {
		older, newer = l, r
	}
	switch {
	case older.after && newer.kind == verPre:
		return CopysseUnknown
	case c < 0:
		return CopysseOutdated
	}
	return CopysseNewer
}

// sameBase: las dos salen de la misma versión.
func sameBase(r, l copysseVer) CopysseState {
	switch {
	case r.kind < l.kind:
		return CopysseOutdated
	case r.kind > l.kind:
		return CopysseNewer
	case r.kind == verExact || (r.raw == l.raw && !r.dirty):
		return CopysseCurrent
	case r.kind == verPre:
		return samePre(r, l)
	}
	return CopysseUnknown
}

// samePre: las dos son previas de la misma versión. Van por su clase (alpha,
// beta, rc) y su número, y una compilación de después de una previa, detrás de
// ella; dos que solo se escriben distinto (rc1 y rc.1) no se sabe.
func samePre(r, l copysseVer) CopysseState {
	c := cmp.Or(strings.Compare(r.pre.class, l.pre.class), cmp.Compare(r.pre.n, l.pre.n))
	switch {
	case c < 0, c == 0 && !r.after && l.after:
		return CopysseOutdated
	case c > 0, c == 0 && r.after && !l.after:
		return CopysseNewer
	}
	return CopysseUnknown
}

// looseCopysse lee la base de una versión que parseCopysse no entiende: con
// «+meta» vale como la exacta; con otro sufijo, como una previa.
func looseCopysse(s string) (copysseVer, bool) {
	if v, ok := parseCopysse(s); ok {
		return v, true
	}
	v := copysseVer{raw: cleanVersion(s), kind: verPre}
	m := looseRe.FindStringSubmatch(v.raw)
	if m == nil {
		return v, false
	}
	for i := range v.base {
		v.base[i], _ = strconv.Atoi(m[i+1])
	}
	if m[4] == "+" {
		v.kind = verExact
	}
	return v, true
}

// seemsNewer dice si remote puede ser más nueva que local aunque no se puedan
// comparar del todo: sale de una versión mayor o, de la misma, lleva más. Nunca
// se sube encima de una así.
func seemsNewer(remote, local string) bool {
	r, rok := looseCopysse(remote)
	l, lok := looseCopysse(local)
	if !rok || !lok || l.raw == devVersion {
		return false
	}
	if c := r.cmpBase(l); c != 0 {
		return c > 0
	}
	if r.after && l.after && r.kind == l.kind && r.pre == l.pre {
		return r.n > l.n
	}
	return r.kind > l.kind
}

// devVersion es la de una compilación sin etiqueta: no dice qué versión es.
const devVersion = "0.1.0-dev"

// CopysseThere es el copysse del servidor respecto al de aquí.
type CopysseThere struct {
	Path    string // "" = no está
	Version string // lo que dice allí ("" = no está o no lo dice)
	Here    string // la de aquí
	State   CopysseState
}

// copysseThere compara lo que vio la sonda con la versión here.
func copysseThere(f *ServerFacts, here string) CopysseThere {
	c := CopysseThere{Path: f.CopyssePath, Version: cleanVersion(f.Versions["copysse"]), Here: cleanVersion(here), State: CopysseMissing}
	if c.Path != "" {
		c.State = stateCopysse(c.Version, c.Here)
	}
	return c
}

// stateCopysse es compareCopysse, pero lo que parece más nuevo cuenta como tal.
func stateCopysse(remote, local string) CopysseState {
	st := compareCopysse(remote, local)
	if st == CopysseUnknown && seemsNewer(remote, local) {
		return CopysseNewer
	}
	return st
}

// UpdateWarning es lo que se dice si no consta que esté al día ("" si lo está,
// es más nuevo o no está).
func (c CopysseThere) UpdateWarning() string {
	there, here := cmp.Or(c.Version, "no dice su versión"), cmp.Or(c.Here, "sin versión")
	switch c.State {
	case CopysseOutdated:
		return fmt.Sprintf("el copysse del servidor es más antiguo que el de aquí (allí %s; aquí %s)", there, here)
	case CopysseUnknown:
		return fmt.Sprintf("no se sabe si el copysse del servidor está al día (allí %s; aquí %s)", there, here)
	}
	return ""
}

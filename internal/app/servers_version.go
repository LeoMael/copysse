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
// (v1.2.3-4-gabcdef, v1.2.3-dirty) o una previa (v1.2.3-rc1).
const (
	verPre = iota
	verExact
	verAfter
)

type copysseVer struct {
	base  [3]int
	kind  int
	raw   string
	dirty bool
}

var (
	copysseVerRe = regexp.MustCompile(`^v?(\d{1,6})\.(\d{1,6})\.(\d{1,6})(?:-(.+))?$`)
	afterRe      = regexp.MustCompile(`^(\d{1,6}-g[0-9a-f]{4,64}(-dirty)?|dirty)$`)
	preRe        = regexp.MustCompile(`^(alpha|beta|rc)[.-]?\d{0,4}$`)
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
	switch {
	case m[4] == "":
	case afterRe.MatchString(m[4]):
		v.kind, v.dirty = verAfter, strings.HasSuffix(m[4], "dirty")
	case preRe.MatchString(m[4]):
		v.kind = verPre
	default:
		return v, false
	}
	return v, true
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
		return byBase(c, r.kind, l.kind)
	}
	return sameBase(r, l)
}

// byBase: las dos salen de versiones distintas. Una previa y una de después de
// otra versión no se sabe cuál lleva más.
func byBase(c, r, l int) CopysseState {
	older, newer := r, l
	if c > 0 {
		older, newer = l, r
	}
	switch {
	case older == verAfter && newer == verPre:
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
	}
	return CopysseUnknown
}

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
		c.State = compareCopysse(c.Version, c.Here)
	}
	return c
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

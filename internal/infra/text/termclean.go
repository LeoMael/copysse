package text

import (
	"strings"
	"unicode/utf8"
)

// maxOSC limita lo que se guarda de una secuencia OSC (un hipervínculo).
const maxOSC = 8 << 10

type termState uint8

const (
	stNormal   termState = iota
	stEsc                // tras ESC
	stEscInter           // ESC ( y parecidas: falta un byte
	stCSI                // ESC [ … final
	stOSC                // ESC ] … BEL | ESC \
	stOSCEsc             // ESC dentro de una OSC
	stStr                // DCS, SOS, PM, APC: hasta ST
	stStrEsc             // ESC dentro de una de ellas
)

// TermCleaner convierte en texto plano la salida de un programa que escribe
// en una terminal: quita las secuencias de escape (CSI, OSC, DCS…), cambia
// \r\n y \r por \n, el avance del cursor (CSI n C) por un espacio y el
// tabulador por un espacio, convierte los hipervínculos OSC 8 en su URL
// rodeada de espacios y descarta los demás controles y los caracteres que
// Sanitize considera peligrosos (salvo \n).
//
// Guarda el estado entre llamadas, así que una secuencia o un carácter UTF-8
// partidos entre dos trozos se tratan bien. El valor cero sirve.
type TermCleaner struct {
	st    termState
	osc   []byte // OSC en curso (como mucho maxOSC bytes)
	carry []byte // UTF-8 incompleto al final del trozo anterior
	cr    bool   // el último byte normal fue \r
}

// Clean limpia el siguiente trozo de salida.
func (c *TermCleaner) Clean(p []byte) string {
	out := append([]byte{}, c.carry...)
	c.carry = nil
	for _, b := range p {
		out = c.step(b, out)
	}
	if c.st == stNormal {
		out, c.carry = splitIncomplete(out)
	}
	return strings.Map(keepRune, string(out))
}

func (c *TermCleaner) step(b byte, out []byte) []byte {
	switch c.st {
	case stNormal:
		return c.normal(b, out)
	case stEsc:
		c.esc(b)
	case stEscInter:
		c.st = stNormal
	case stCSI:
		return c.csi(b, out)
	case stOSC, stOSCEsc:
		return c.oscByte(b, out)
	case stStr, stStrEsc:
		c.str(b)
	}
	return out
}

func (c *TermCleaner) normal(b byte, out []byte) []byte {
	wasCR := c.cr
	c.cr = false
	switch {
	case b == 0x1b:
		c.st = stEsc
	case b == '\r':
		c.cr = true
		return append(out, '\n')
	case b == '\n':
		if wasCR {
			return out
		}
		return append(out, '\n')
	case b == '\t':
		return append(out, ' ')
	case b < 0x20 || b == 0x7f:
	default:
		return append(out, b)
	}
	return out
}

func (c *TermCleaner) esc(b byte) {
	switch b {
	case '[':
		c.st = stCSI
	case ']':
		c.st, c.osc = stOSC, c.osc[:0]
	case 'P', 'X', '^', '_':
		c.st = stStr
	case '(', ')', '*', '+', '#', '%':
		c.st = stEscInter
	default:
		c.st = stNormal
	}
}

func (c *TermCleaner) csi(b byte, out []byte) []byte {
	switch {
	case b == 0x1b:
		c.st = stEsc
	case b >= 0x40 && b <= 0x7e:
		c.st = stNormal
		if b == 'C' {
			return append(out, ' ')
		}
	}
	return out
}

func (c *TermCleaner) oscByte(b byte, out []byte) []byte {
	if c.st == stOSCEsc {
		out = c.endOSC(out)
		if b != '\\' {
			c.esc(b)
		}
		return out
	}
	switch b {
	case 0x07:
		return c.endOSC(out)
	case 0x1b:
		c.st = stOSCEsc
	default:
		if len(c.osc) < maxOSC {
			c.osc = append(c.osc, b)
		}
	}
	return out
}

// endOSC termina la OSC: un hipervínculo (8;parámetros;URI) deja su URI.
func (c *TermCleaner) endOSC(out []byte) []byte {
	c.st = stNormal
	parts := strings.SplitN(string(c.osc), ";", 3)
	c.osc = c.osc[:0]
	if len(parts) == 3 && parts[0] == "8" && parts[2] != "" {
		out = append(out, ' ')
		out = append(out, parts[2]...)
		out = append(out, ' ')
	}
	return out
}

func (c *TermCleaner) str(b byte) {
	switch {
	case c.st == stStrEsc:
		c.st = stNormal
	case b == 0x1b:
		c.st = stStrEsc
	case b == 0x07:
		c.st = stNormal
	}
}

// splitIncomplete separa del final de b un carácter UTF-8 a medias.
func splitIncomplete(b []byte) (whole, rest []byte) {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if !utf8.RuneStart(b[i]) {
			continue
		}
		if utf8.FullRune(b[i:]) {
			return b, nil
		}
		return b[:i], append([]byte{}, b[i:]...)
	}
	return b, nil
}

func keepRune(r rune) rune {
	if r == '\n' {
		return r
	}
	if r == utf8.RuneError || isUnsafeRune(r) {
		return -1
	}
	return r
}

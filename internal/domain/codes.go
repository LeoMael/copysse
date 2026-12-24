package domain

import (
	"strings"
	"time"
)

// Códigos generados que hacen de frase de un workspace. Van en base32 de
// Crockford: sin I, L, O ni U, que se confunden al copiarlos a mano.
const (
	CodeAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	// PairCodeLen son 60 bits: el código de emparejar un equipo, de un solo
	// uso, que se escribe XXXX-XXXX-XXXX.
	PairCodeLen = 12
	// RecoveryCodeLen son 130 bits: el código que envuelve la llave de un
	// workspace en lugar de una frase escrita.
	RecoveryCodeLen = 26
	// PairTTL es lo que dura un código de emparejar.
	PairTTL = 10 * time.Minute
)

// ParsePairCode deja un código de emparejar escrito a mano como se generó
// (XXXX-XXXX-XXXX): da igual mayúsculas, guiones y espacios, y O, I y L valen
// como 0 y 1.
func ParsePairCode(s string) (string, bool) {
	c, ok := parseCode(s, PairCodeLen)
	if !ok {
		return "", false
	}
	return c[:4] + "-" + c[4:8] + "-" + c[8:], true
}

// ParseRecoveryCode es ParsePairCode con uno de recuperación.
func ParseRecoveryCode(s string) (string, bool) { return parseCode(s, RecoveryCodeLen) }

func parseCode(s string, n int) (string, bool) {
	if len(s) > 4*n {
		return "", false
	}
	c := strings.NewReplacer("-", "", " ", "", "O", "0", "I", "1", "L", "1").Replace(strings.ToUpper(strings.TrimSpace(s)))
	if len(c) != n || strings.Trim(c, CodeAlphabet) != "" {
		return "", false
	}
	return c, true
}

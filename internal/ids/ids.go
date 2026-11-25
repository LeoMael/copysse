// Package ids valida identificadores que los adaptadores usan como nombre de
// archivo o argumento (UUID de sesión de Claude, Codex y agy) y crea UUID v4
// nuevos. Solo biblioteca estándar y sin E/S de archivos.
package ids

import (
	"crypto/rand"
	"encoding/hex"
)

// uuidLen es la longitud de un UUID canónico (8-4-4-4-12).
const uuidLen = 36

// ValidUUID indica si s es un UUID canónico (8-4-4-4-12 dígitos
// hexadecimales, en mayúsculas o minúsculas). Equivale a
// ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$.
func ValidUUID(s string) bool { return validUUID(s, false) }

// ValidLowerUUID es ValidUUID exigiendo minúsculas (la forma de los IDs de
// conversación de agy).
func ValidLowerUUID(s string) bool { return validUUID(s, true) }

func validUUID(s string, lower bool) bool {
	if len(s) != uuidLen {
		return false
	}
	for i := 0; i < uuidLen; i++ {
		c := s[i]
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !isHex(c, lower) {
			return false
		}
	}
	return true
}

func isHex(c byte, lower bool) bool {
	switch {
	case '0' <= c && c <= '9', 'a' <= c && c <= 'f':
		return true
	case 'A' <= c && c <= 'F':
		return !lower
	}
	return false
}

// NewUUID devuelve un UUID v4 nuevo en minúsculas (crypto/rand).
func NewUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("ids: crypto/rand no da bytes: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

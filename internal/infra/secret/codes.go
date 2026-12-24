package secret

import (
	"crypto/rand"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Codes genera los códigos que hacen de frase de un workspace (app.CodeMaker).
type Codes struct{}

var _ app.CodeMaker = Codes{}

// PairCode son 60 bits: XXXX-XXXX-XXXX.
func (Codes) PairCode() (string, error) {
	return newCode(domain.PairCodeLen, domain.ParsePairCode)
}

// RecoveryCode son 130 bits en 26 caracteres seguidos.
func (Codes) RecoveryCode() (string, error) {
	return newCode(domain.RecoveryCodeLen, domain.ParseRecoveryCode)
}

// newCode saca uno al azar. Alguno (muy pocos) no pasa la regla de las frases,
// que se aplica siempre al envolver una llave: se saca otro.
func newCode(n int, format func(string) (string, bool)) (string, error) {
	for {
		raw := make([]byte, n)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		for i, b := range raw {
			raw[i] = domain.CodeAlphabet[b&31] // 32 letras: sin sesgo
		}
		if code, ok := format(string(raw)); ok && CheckNewPassphrase(code) == nil {
			return code, nil
		}
	}
}

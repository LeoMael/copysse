package secret

import (
	"errors"
	"fmt"
	"unicode"
	"unicode/utf8"
)

// MinDistinct es cuántos caracteres distintos (sin contar mayúsculas)
// necesita una frase de paso nueva del servidor.
const MinDistinct = 8

// CheckNewPassphrase es la regla de las frases nuevas del servidor (la del
// espacio y la de entrega), simple y explicable en una línea: al menos
// MinPassphrase caracteres, MinDistinct de ellos distintos, y letras
// mezcladas con números, símbolos o espacios. Rechaza «aaaaaaaaaaaa»,
// «123456789012» o «contraseñass»; no pretende medir la entropía.
func CheckNewPassphrase(pass string) error {
	if utf8.RuneCountInString(pass) < MinPassphrase {
		return fmt.Errorf("la frase de paso debe tener al menos %d caracteres", MinPassphrase)
	}
	seen := map[rune]bool{}
	letters, others := false, false
	for _, r := range pass {
		seen[unicode.ToLower(r)] = true
		if unicode.IsLetter(r) {
			letters = true
		} else {
			others = true
		}
	}
	if len(seen) < MinDistinct {
		return fmt.Errorf("la frase de paso repite demasiado: necesita al menos %d caracteres distintos", MinDistinct)
	}
	if !letters || !others {
		return errors.New("la frase de paso debe mezclar letras con números, símbolos o espacios (p. ej. tres palabras separadas por espacios)")
	}
	return nil
}

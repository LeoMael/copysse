package secret

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// MinDistinct es cuántos caracteres distintos (sin contar mayúsculas)
// necesita una frase de paso nueva del servidor.
const MinDistinct = 8

// commonRoots son raíces de frases demasiado comunes. Lista corta a
// propósito (no es un diccionario): las de siempre, en inglés y en español,
// y el nombre de copysse.
var commonRoots = []string{"password", "contraseña", "contrasena", "qwerty", "azerty", "asdfgh", "123456", "654321",
	"abc123", "111111", "000000", "iloveyou", "letmein", "welcome", "admin", "secreto", "copysse"}

// leet son las letras que se suelen escribir con números o símbolos
// («p4ssw0rd»): cuentan igual.
var leet = map[rune]string{'a': "a4@", 'e': "e3", 'i': "i1!", 'o': "o0", 's': "s5$", 't': "t7", 'l': "l1", 'ñ': "ñn"}

// minPersonal: un nombre de usuario más corto no se busca dentro de la frase.
const minPersonal = 3

var commonRe = regexp.MustCompile(wordsPattern(commonRoots))

// personalWords son los nombres del usuario de este equipo (se leen una vez).
var personalWords = sync.OnceValue(func() []string {
	names := []string{os.Getenv("USER"), os.Getenv("USERNAME"), os.Getenv("LOGNAME")}
	if u, err := user.Current(); err == nil {
		names = append(names, filepath.Base(strings.ReplaceAll(u.Username, `\`, "/")))
	}
	return names
})

// CheckNewPassphrase es la regla de las frases nuevas del servidor (la del
// espacio y la de entrega), simple y explicable en una línea: al menos
// MinPassphrase caracteres, MinDistinct de ellos distintos, y letras
// mezcladas con números, símbolos o espacios, también sin contar las
// palabras demasiado comunes (commonRoots y el nombre del usuario). Rechaza
// «aaaaaaaaaaaa», «123456789012», «contraseñass» o «password1234»; no
// pretende medir la entropía.
func CheckNewPassphrase(pass string) error { return checkPassphrase(pass, personalWords()) }

func checkPassphrase(pass string, personal []string) error {
	if err := checkShape(pass); err != nil {
		return err
	}
	rest := commonRe.ReplaceAllString(strings.ToLower(pass), "")
	if p := personalPattern(personal); p != nil {
		rest = p.ReplaceAllString(rest, "")
	}
	if checkShape(rest) != nil {
		return errors.New("la frase de paso se apoya en palabras demasiado comunes (password, qwerty, 123456, copysse, " +
			"tu usuario…): sin ellas no cumple la regla; añade palabras tuyas")
	}
	return nil
}

// checkShape: longitud, caracteres distintos y mezcla.
func checkShape(pass string) error {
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

// personalPattern busca los nombres del usuario (nil si no hay ninguno largo).
func personalPattern(names []string) *regexp.Regexp {
	var words []string
	for _, n := range names {
		if n = strings.ToLower(strings.TrimSpace(n)); utf8.RuneCountInString(n) >= minPersonal {
			words = append(words, n)
		}
	}
	if len(words) == 0 {
		return nil
	}
	return regexp.MustCompile(wordsPattern(words))
}

// wordsPattern es una expresión que encuentra cualquiera de las palabras
// (en minúsculas), también con las letras escritas como en leet.
func wordsPattern(words []string) string {
	alts := make([]string, 0, len(words))
	for _, w := range words {
		var b strings.Builder
		for _, r := range w {
			if alt, ok := leet[r]; ok {
				b.WriteString("[" + regexp.QuoteMeta(alt) + "]")
			} else {
				b.WriteString(regexp.QuoteMeta(string(r)))
			}
		}
		alts = append(alts, b.String())
	}
	return strings.Join(alts, "|")
}

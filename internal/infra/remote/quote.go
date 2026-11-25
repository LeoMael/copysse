package remote

import (
	"regexp"
	"strings"
)

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// Quote cita un argumento para el shell remoto. Lo que solo tiene
// caracteres seguros va sin comillas (así también funciona si el otro lado es
// cmd.exe); un "~/" inicial se deja fuera de las comillas para que se expanda.
// Es el único sitio que cita argumentos para ssh.
func Quote(s string) string {
	if safeArg.MatchString(s) {
		return s
	}
	if rest, ok := strings.CutPrefix(s, "~/"); ok {
		return "~/" + Quote(rest)
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// QuoteAll cita cada argumento con Quote.
func QuoteAll(argv []string) []string {
	out := make([]string, len(argv))
	for i, a := range argv {
		out[i] = Quote(a)
	}
	return out
}

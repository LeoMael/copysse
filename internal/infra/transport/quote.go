package transport

import (
	"regexp"
	"strings"

	"copysse/internal/app"
)

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// remoteQuote cita un argumento para el shell remoto. Lo que solo tiene
// caracteres seguros va sin comillas (así también funciona si el otro lado es
// cmd.exe); un "~/" inicial se deja fuera de las comillas para que se expanda.
func remoteQuote(s string) string {
	if safeArg.MatchString(s) {
		return s
	}
	if rest, ok := strings.CutPrefix(s, "~/"); ok {
		return "~/" + remoteQuote(rest)
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// remoteArgs es la orden que se ejecuta en el otro equipo, ya citada.
func remoteArgs(r app.Remote) []string {
	argv := []string{r.Bin, "auth", "receive", "--account", r.Account}
	for i, s := range argv {
		argv[i] = remoteQuote(s)
	}
	return argv
}

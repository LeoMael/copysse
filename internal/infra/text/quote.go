package text

import "strings"

// shSafe son los caracteres que sh nunca interpreta dentro de una palabra.
const shSafe = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./:@%+,="

// QuoteSh devuelve s listo para pegar como un solo argumento de sh, bash o
// zsh: sin comillas si solo lleva caracteres seguros, y si no entre comillas
// simples (cada comilla simple se cierra, se escapa y se reabre). La cadena
// vacía da dos comillas simples.
func QuoteSh(s string) string {
	if s != "" && !strings.ContainsFunc(s, func(r rune) bool { return !strings.ContainsRune(shSafe, r) }) {
		return s
	}
	return QuoteShAlways(s)
}

// QuoteShAlways es como QuoteSh pero siempre pone las comillas simples (útil
// en archivos generados, donde se prefiere un formato uniforme).
func QuoteShAlways(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// QuotePS devuelve s entre comillas simples de PowerShell (sin expansión).
// PowerShell trata también ‘ ’ ‚ ‛ (U+2018–U+201B) como comilla simple, así
// que todas se duplican igual que '.
func QuotePS(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('\'')
	for _, r := range s {
		if isPSSingleQuote(r) {
			b.WriteRune(r)
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}

func isPSSingleQuote(r rune) bool {
	return r == '\'' || r >= '\u2018' && r <= '\u201B'
}

// QuoteArgvSh es argv como una línea de sh, cada argumento con QuoteSh.
func QuoteArgvSh(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		out[i] = QuoteSh(a)
	}
	return strings.Join(out, " ")
}

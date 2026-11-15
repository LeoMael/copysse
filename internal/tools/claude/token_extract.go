package claude

import (
	"regexp"
	"strings"
)

// Sacar la llave de un texto pegado (app.TokenValidator.ExtractToken).
//
// La terminal parte las líneas largas al copiarlas: la llave puede llegar en
// varios trozos separados por saltos de línea (CRLF incluido), con espacios
// de relleno al final de una línea o sangría al principio de la siguiente
// (o, si un campo de una sola línea cambió los saltos por espacios, separada
// por espacios). Antes de buscar se quitan los caracteres invisibles
// (U+200B–U+200D, U+FEFF) y el espacio duro pasa a espacio normal. Desde
// cada "sk-ant-oatNN-" se juntan los caracteres de llave saltando el blanco
// que haya entre dos trozos, y se acepta lo unido solo si tiene la forma
// estricta (tokenExactRe). Para no pegar texto que no es de la llave, un
// trozo de continuación solo se une si:
//   - el blanco de antes no tiene más de un salto de línea (una línea en
//     blanco separa párrafos);
//   - no empieza otra llave ("sk-ant-");
//   - tras él, hasta el final de su línea, no hay más letras ni números
//     (un trozo de llave ocupa su línea; "Store this token…" o
//     "usuario@equipo:~$" no).

// tokenPrefixRe es el principio de una llave.
var tokenPrefixRe = regexp.MustCompile(`sk-ant-oat\d{2}-`)

// pasteCleaner quita lo invisible y cambia el espacio duro por espacio.
var pasteCleaner = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200d", "", "\ufeff", "", "\u00a0", " ")

// ExtractToken saca la llave de un texto pegado (app.TokenValidator): si
// hay exactamente una (repetida cuenta como una), la devuelve; si no hay
// ninguna o hay varias distintas, falla con un mensaje sin la llave.
func (t *Tool) ExtractToken(text string) (string, error) {
	text = pasteCleaner.Replace(text)
	var found []string
	for i := 0; i < len(text); {
		loc := tokenPrefixRe.FindStringIndex(text[i:])
		if loc == nil {
			break
		}
		start := i + loc[0]
		tok, end := joinToken(text, start)
		i = end
		if tokenExactRe.MatchString(tok) && !containsStr(found, tok) {
			found = append(found, tok)
		}
	}
	switch len(found) {
	case 0:
		if tokenRe.MatchString(strings.Join(strings.Fields(text), "")) {
			return "", errSplitToken
		}
		return "", errNoToken
	case 1:
		return found[0], nil
	}
	return "", errManyTokens
}

// joinToken junta la llave que empieza en text[start:] (trozos separados
// por blanco, ver arriba) y devuelve lo unido y dónde termina.
func joinToken(text string, start int) (string, int) {
	var b strings.Builder
	i := start + tokenRun(text[start:])
	b.WriteString(text[start:i])
	for {
		ws := blankRun(text[i:])
		next := i + ws
		if ws == 0 || next >= len(text) || !isTokenByte(text[next]) {
			return b.String(), i
		}
		run := tokenRun(text[next:])
		if !continues(text[i:next], text[next:], run) {
			return b.String(), i
		}
		b.WriteString(text[next : next+run])
		i = next + run
	}
}

// continues dice si el trozo seg[:run], tras el blanco ws, sigue la llave.
func continues(ws, seg string, run int) bool {
	if strings.Count(ws, "\n")+strings.Count(strings.ReplaceAll(ws, "\r\n", ""), "\r") > 1 {
		return false
	}
	if strings.HasPrefix(seg, "sk-ant-") {
		return false
	}
	rest, _, _ := strings.Cut(seg[run:], "\n")
	return !strings.ContainsFunc(rest, func(r rune) bool { return r < 0x80 && isTokenByte(byte(r)) })
}

// tokenRun es cuántos caracteres de llave hay al principio de s.
func tokenRun(s string) int {
	n := 0
	for n < len(s) && isTokenByte(s[n]) {
		n++
	}
	return n
}

// blankRun es cuánto blanco (espacio, tabulador, salto de línea) hay al
// principio de s.
func blankRun(s string) int {
	n := 0
	for n < len(s) && strings.IndexByte(" \t\r\n", s[n]) >= 0 {
		n++
	}
	return n
}

func isTokenByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

func containsStr(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

package claude

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"copysse/internal/app"
)

// Forma de las llaves de larga duración de Claude (`claude setup-token`):
// "sk-ant-oat" + dos dígitos + "-" + al menos tokenMinBody caracteres de
// base64url. El formato no está documentado: las reales tienen unos 95
// caracteres tras el prefijo; el mínimo de 80 deja margen y descarta trozos
// cortados (antes, la lectura de setup-token aceptaba 20, lo que dejaba
// pasar una llave a medias). Es la misma forma para leer la salida de
// setup-token (findToken), para extraer la llave de un texto pegado y para
// validar la guardada (ARQUITECTURA.md §6.8).
const tokenMinBody = 80

var (
	// tokenRe encuentra una llave dentro de un texto.
	tokenRe = regexp.MustCompile(`sk-ant-oat\d{2}-[A-Za-z0-9_-]{80,}`)
	// tokenExactRe es la llave sola.
	tokenExactRe = regexp.MustCompile(`^sk-ant-oat\d{2}-[A-Za-z0-9_-]{80,}$`)
	// tokenTailRe es una línea que solo tiene caracteres de llave (el resto
	// de una llave partida en dos líneas).
	tokenTailRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

var _ app.TokenValidator = (*Tool)(nil)

// Errores de forma de la llave (en castellano llano: los ve el usuario).
var (
	errNoToken = errors.New("no encontré ninguna llave de Claude en lo que pegaste. La llave empieza por " +
		"sk-ant-oat01- y es muy larga (unos 100 caracteres, sin espacios). Vuelve a copiar solo la llave " +
		"que muestra `claude setup-token`")
	errManyTokens = errors.New("lo que pegaste tiene varias llaves distintas: pega solo una")
	errSplitToken = errors.New("la llave parece partida en dos líneas (la terminal la cortó al copiarla): " +
		"pégala entera en una sola línea")
)

// ValidToken comprueba que tok tenga exactamente la forma de una llave
// (app.TokenValidator). El error no repite la llave.
func (t *Tool) ValidToken(tok string) error {
	if tokenExactRe.MatchString(strings.TrimSpace(tok)) {
		return nil
	}
	return fmt.Errorf("no es una llave de Claude válida (debe empezar por sk-ant-oat01- y tener más de %d "+
		"letras y números, sin espacios)", tokenMinBody)
}

// ExtractToken saca la llave de un texto pegado (app.TokenValidator): si
// hay exactamente una (repetida cuenta como una), la devuelve; si no hay
// ninguna, hay varias distintas o está partida en dos líneas, falla con un
// mensaje sin la llave.
func (t *Tool) ExtractToken(text string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var found []string
	for _, m := range tokenRe.FindAllStringIndex(text, -1) {
		tok := text[m[0]:m[1]]
		if splitAfter(text[m[1]:]) {
			return "", errSplitToken
		}
		if len(found) == 0 || found[0] != tok {
			found = append(found, tok)
		}
	}
	switch len(found) {
	case 0:
		if tokenRe.MatchString(strings.ReplaceAll(text, "\n", "")) {
			return "", errSplitToken
		}
		return "", errNoToken
	case 1:
		return found[0], nil
	}
	return "", errManyTokens
}

// splitAfter: justo después de la llave hay un salto de línea y una línea
// que solo tiene caracteres de llave (la terminal la partió al copiarla).
func splitAfter(rest string) bool {
	if !strings.HasPrefix(rest, "\n") {
		return false
	}
	next, _, _ := strings.Cut(rest[1:], "\n")
	next = strings.TrimSpace(next)
	return next != "" && !strings.HasPrefix(next, "sk-ant-") && tokenTailRe.MatchString(next)
}

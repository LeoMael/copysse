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
)

var _ app.TokenValidator = (*Tool)(nil)

// noTokenBase es errNoToken sin la pista.
const noTokenBase = "no encontré ninguna llave de Claude en lo que pegaste. La llave empieza por " +
	"sk-ant-oat01- y es muy larga (unos 100 caracteres, sin espacios)"

// Errores de forma de la llave (en castellano llano: los ve el usuario).
var (
	errNoToken = app.WithSteps(errors.New(noTokenBase+". Vuelve a copiar solo la llave que muestra "+
		"`claude setup-token`"), noTokenBase, app.StepRecopyToken, app.StepAutoToken)
	errManyTokens = errors.New("lo que pegaste tiene varias llaves distintas: pega solo una")
	errSplitToken = errors.New("la llave parece partida en trozos que no se pueden unir con seguridad: " +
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

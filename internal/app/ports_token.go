package app

import (
	"context"
	"errors"

	"copysse/internal/domain"
)

// ErrFallback marca los fallos de la generación automática de un token
// tras los que conviene pasar al método manual (ejecutar el generador en
// una terminal y pegar el token): no se detectó el token a tiempo, no se
// pudo abrir la pseudoterminal, la salida no se entendió… Se comprueba con
// errors.Is; la app de escritorio lo traduce a `fallback: true`.
var ErrFallback = errors.New("prueba el método manual")

// TokenFlowUI es lo que la generación automática de un token necesita de
// quien la muestra (la CLI o la app de escritorio). Nunca recibe el token:
// los textos que llegan aquí ya vienen sin nada con forma de token.
type TokenFlowUI interface {
	// OpenURL muestra una URL https ya validada que la herramienta pide
	// abrir. No abre el navegador: la herramienta lo abre por su cuenta y
	// abrirlo también desde copysse daría dos pestañas.
	OpenURL(ctx context.Context, url string) error
	// Input pide un dato (p. ej. el código que muestra el navegador). Con
	// secret, sin eco y sin guardarlo. Si se cancela ctx (la herramienta ya
	// no lo necesita), devuelve el error de ctx.
	Input(ctx context.Context, prompt string, secret bool) (string, error)
	// Progress informa de en qué paso va (texto en español, sin secretos).
	Progress(ctx context.Context, text string)
}

// TokenAutoGenerator es opcional en el Tool (EXPERIMENTAL): genera un token
// de larga duración sin la terminal del usuario (p. ej. `claude
// setup-token` en una pseudoterminal) y lo devuelve a la app, que lo
// instala sin mostrarlo. Los fallos tras los que conviene el método manual
// envuelven ErrFallback.
type TokenAutoGenerator interface {
	GenerateTokenAuto(ctx context.Context, acc domain.Account, ui TokenFlowUI) (string, error)
}

// TokenValidator es opcional en el Tool: conoce la forma de su llave de
// larga duración. ExtractToken saca exactamente una llave de un texto
// pegado (ninguna o varias distintas = error en castellano llano, sin la
// llave); ValidToken comprueba una llave sola. Con él, la app nunca
// instala, exporta ni envía una llave con forma no válida, y Doctor la
// señala (token.shape).
type TokenValidator interface {
	ExtractToken(text string) (string, error)
	ValidToken(token string) error
}

// AccountLoginer es opcional en el Tool: inicia la sesión normal de la
// herramienta en la cuenta (p. ej. `claude auth login` en una
// pseudoterminal con la carpeta de la cuenta), mostrando la URL y pidiendo
// el código con ui como TokenAutoGenerator. Solo termina bien si después la
// herramienta dice que hay sesión de su servicio en esa carpeta; devuelve
// el email de esa sesión ("" si no lo dice). Los fallos tras los que
// conviene iniciar sesión a mano envuelven ErrFallback.
type AccountLoginer interface {
	LoginAuto(ctx context.Context, acc domain.Account, ui TokenFlowUI) (email string, err error)
}

// LiveOutcome es el resultado de una comprobación real contra el servidor.
type LiveOutcome int

// Resultados de LiveProber.
const (
	LiveUnknown  LiveOutcome = iota // respondió con un error que no es de inicio de sesión
	LiveOK                          // el servidor aceptó la sesión
	LiveRejected                    // el servidor rechazó la sesión (hay que iniciarla de nuevo)
)

// LiveProbe es lo que dio la comprobación real. Nunca lleva la respuesta de
// la herramienta (se descarta): solo el resultado y, si falló, el código de
// salida.
type LiveProbe struct {
	Outcome  LiveOutcome
	ExitCode int
}

// LiveProber es opcional en el Tool: comprueba de verdad, contra el
// servidor, que la sesión de la cuenta funciona (p. ej. `claude -p` con un
// mensaje mínimo y el mismo entorno que su comando). Gasta un poco de la
// cuota de la cuenta: solo se ejecuta si el usuario lo pide. El error es
// no haber podido ejecutarla (herramienta ausente, tiempo agotado).
type LiveProber interface {
	ProbeLive(ctx context.Context, acc domain.Account) (LiveProbe, error)
}

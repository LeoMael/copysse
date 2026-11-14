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

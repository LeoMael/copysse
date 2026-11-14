// Package present dibuja planes, resultados, avisos y tablas para la CLI y
// la TUI. Devuelve líneas tipadas (Lines: texto sin color y su Kind) y nunca
// escribe en la terminal: quien llama decide dónde van y cómo se ven.
//
// Todo dato no confiable (de paquetes, sesiones, cuentas, mensajes de error)
// pasa por text.Sanitize antes de entrar en una línea.
package present

import (
	"strings"

	"copysse/internal/infra/text"
)

// san sanea un texto no confiable.
func san(s string) string { return text.Sanitize(s) }

// Join une las líneas con saltos de línea finales, listo para imprimir.
func Join(lines Lines) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines.Strings(), "\n") + "\n"
}

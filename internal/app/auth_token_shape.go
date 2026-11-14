package app

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// Forma de la llave (ARQUITECTURA.md §6.8): si la herramienta la conoce
// (TokenValidator), una llave con forma no válida no se instala, no se
// exporta y no se envía, y de un texto pegado se saca la llave.

// extractToken saca la llave del texto pegado (sin TokenValidator, el texto
// sin espacios alrededor).
func extractToken(t Tool, text string) (string, error) {
	v, ok := As[TokenValidator](t)
	if !ok {
		return strings.TrimSpace(text), nil
	}
	return v.ExtractToken(text)
}

// checkPayloadToken rechaza una carga de llave con forma no válida.
func checkPayloadToken(t Tool, p domain.SecretPayload) error {
	if p.Mode != domain.AuthToken {
		return nil
	}
	v, ok := As[TokenValidator](t)
	if !ok {
		return nil
	}
	if err := v.ValidToken(p.Data); err != nil {
		return fmt.Errorf("la llave de la cuenta %s %w", p.Account, err)
	}
	return nil
}

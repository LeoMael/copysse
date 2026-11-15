package present

import (
	"copysse/internal/domain"
)

// Warnings dibuja los avisos ("Aviso: …"), saneados. Compartir la sesión
// (WarnCredsShared) es un aviso más, no un peligro: es el método
// recomendado y su texto ya dice qué pasa y cómo arreglarlo.
func Warnings(ws []domain.Warning) Lines {
	out := make(Lines, 0, len(ws))
	for _, w := range ws {
		out = append(out, Line{Kind: KindWarn, Text: "Aviso: " + san(w.Text)})
	}
	return out
}

// Confirmation es el texto de una pregunta, saneado. Las peligrosas llevan
// un prefijo visible para que no se acepten por inercia.
func Confirmation(c domain.Confirmation) string {
	if c.Danger {
		return ">>> " + san(c.Text)
	}
	return san(c.Text)
}

// Confirmations dibuja la lista de preguntas que se harán.
func Confirmations(cs []domain.Confirmation) Lines {
	out := make(Lines, 0, len(cs))
	for _, c := range cs {
		k := KindInfo
		if c.Danger {
			k = KindDanger
		}
		out = append(out, Line{Kind: k, Text: "  ? " + Confirmation(c)})
	}
	return out
}

// Error es el mensaje de un error, saneado (puede traer rutas o nombres del paquete).
func Error(err error) string {
	if err == nil {
		return ""
	}
	return "Error: " + san(err.Error())
}

// ErrorLine es Error como línea tipada.
func ErrorLine(err error) Line { return Line{Kind: KindError, Text: Error(err)} }

// RegistryWarnings dibuja los avisos de la carga del registro de cuentas
// (app.RegistryWarner), saneados.
func RegistryWarnings(ws []string) Lines {
	out := make(Lines, 0, len(ws))
	for _, w := range ws {
		out = append(out, Line{Kind: KindWarn, Text: "Aviso: " + san(w)})
	}
	return out
}

package present

import (
	"fmt"

	"copysse/internal/domain"
)

// SanitizeChoice devuelve la elección con todos sus textos saneados (pueden
// traer un email u otros datos no confiables), para la app de escritorio.
func SanitizeChoice(c domain.Choice) domain.Choice {
	out := domain.Choice{ID: c.ID, Text: san(c.Text), Options: make([]domain.ChoiceOption, len(c.Options))}
	for i, o := range c.Options {
		out.Options[i] = domain.ChoiceOption{ID: o.ID, Label: san(o.Label), Detail: san(o.Detail), Recommended: o.Recommended}
	}
	return out
}

// ChoiceMenu dibuja la elección como un menú numerado (1, 2…) para la
// terminal: la pregunta, cada opción con su explicación y la recomendada
// marcada.
func ChoiceMenu(c domain.Choice) Lines {
	out := info("", san(c.Text))
	for i, o := range c.Options {
		label := fmt.Sprintf("  %d) %s", i+1, san(o.Label))
		if o.Recommended {
			label += " (recomendada)"
		}
		out = out.add(KindInfo, label)
		if o.Detail != "" {
			out = out.add(KindInfo, "     "+san(o.Detail))
		}
	}
	return out
}

// ChoicePrompt es la línea que pide el número (Intro = la recomendada).
func ChoicePrompt(c domain.Choice) string {
	def := 1
	for i, o := range c.Options {
		if o.Recommended {
			def = i + 1
		}
	}
	return fmt.Sprintf("Elige una opción [1-%d] (Intro = %d):", len(c.Options), def)
}

// ChoiceLabel es el texto de una opción, saneado.
func ChoiceLabel(o domain.ChoiceOption) string { return san(o.Label) }

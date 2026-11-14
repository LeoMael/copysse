package domain

// Choice es una pregunta con varias opciones, para cuando un sí/no no basta
// (p. ej. reemplazar una cuenta o agregar otra). Text y los textos de las
// opciones pueden traer datos no confiables (un email): se sanean al mostrarlos.
type Choice struct {
	ID      string
	Text    string
	Options []ChoiceOption
}

// ChoiceOption es una de las opciones de una Choice. A lo sumo una es la
// recomendada (la que elige -y).
type ChoiceOption struct {
	ID          string
	Label       string
	Detail      string
	Recommended bool
}

// Recommended devuelve la opción recomendada (o la primera, si ninguna lo es).
func (c Choice) Recommended() (ChoiceOption, bool) {
	for _, o := range c.Options {
		if o.Recommended {
			return o, true
		}
	}
	if len(c.Options) > 0 {
		return c.Options[0], true
	}
	return ChoiceOption{}, false
}

// Option busca una opción por su ID.
func (c Choice) Option(id string) (ChoiceOption, bool) {
	for _, o := range c.Options {
		if o.ID == id {
			return o, true
		}
	}
	return ChoiceOption{}, false
}

// Identificadores de elecciones y de sus opciones comunes.
const (
	// ChoiceAuthTarget: la cuenta de destino ya tiene un inicio de sesión.
	ChoiceAuthTarget = "auth_target"

	OptionNew     = "new"     // agregar como cuenta nueva
	OptionReplace = "replace" // reemplazar la existente (con respaldo)
	OptionCancel  = "cancel"  // no hacer nada
)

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

	OptionNew = "new" // agregar como cuenta nueva
	// OptionReplace es el prefijo de las opciones "reemplazar la cuenta X"
	// (con respaldo): su ID es ReplaceOption(X), "replace:X".
	OptionReplace = "replace"
	OptionCancel  = "cancel" // no hacer nada

	// ChoiceStoredToken: se importan credenciales en una cuenta que además
	// tiene una llave (token) guardada, que tendría prioridad sobre ellas.
	ChoiceStoredToken = "stored_token"
	OptionForget      = "forget" // olvidar la llave (con respaldo)
	OptionKeep        = "keep"   // mantenerla
)

// ReplaceOption es el ID de la opción "reemplazar el inicio de sesión de la
// cuenta account".
func ReplaceOption(account string) string { return OptionReplace + ":" + account }

// ReplacedAccount devuelve la cuenta de una opción ReplaceOption.
func ReplacedAccount(optionID string) (string, bool) {
	prefix := OptionReplace + ":"
	if len(optionID) <= len(prefix) || optionID[:len(prefix)] != prefix {
		return "", false
	}
	return optionID[len(prefix):], true
}

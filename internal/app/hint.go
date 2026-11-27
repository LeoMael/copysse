package app

// Siguientes pasos como datos (ARQUITECTURA.md §6.9). Un error que propone
// qué hacer después lleva, además del texto para la terminal (con sus
// comandos), lo que pasó sin la pista (Base) y los pasos (Steps). present
// los escribe según dónde se muestren (present.HintStyle): la CLI dice
// Error() tal cual y la app de escritorio cambia la pista por las acciones
// de la ventana. Nadie adivina quién llama: lo elige quien muestra el error.

// NextStep es un siguiente paso que propone un error.
type NextStep string

// Siguientes pasos conocidos.
const (
	// StepForgetBadToken: olvidar la llave guardada, que no es válida
	// (arreglo de Doctor FixForgetToken). Va antes que los demás.
	StepForgetBadToken NextStep = "forget-bad-token"
	// StepLogin: iniciar sesión en la cuenta (AccountLoginer).
	StepLogin NextStep = "login"
	// StepNewToken: crear una llave de acceso para la cuenta.
	StepNewToken NextStep = "new-token"
	// StepAutoToken: que copysse cree la llave sin terminal (TokenAutoGenerator).
	StepAutoToken NextStep = "auto-token"
	// StepRecopyToken: volver a copiar la llave, entera y sola.
	StepRecopyToken NextStep = "recopy-token"
	// StepHandoffs: mirar los traspasos de este equipo (handoff status).
	StepHandoffs NextStep = "handoffs"
	// StepHandoffLogin: no llevar la llave e iniciar sesión en el servidor
	// (handoff --auth none).
	StepHandoffLogin NextStep = "handoff-login"
)

// HintError es un error con siguientes pasos. Error() es el texto para la
// terminal (el de Err); Base es lo mismo sin la pista, sin punto final.
type HintError struct {
	Err   error
	Base  string
	Steps []NextStep
}

func (e *HintError) Error() string { return e.Err.Error() }
func (e *HintError) Unwrap() error { return e.Err }

// WithSteps envuelve err (el texto completo para la terminal) con lo que
// pasó sin la pista (base) y los siguientes pasos.
func WithSteps(err error, base string, steps ...NextStep) error {
	return &HintError{Err: err, Base: base, Steps: steps}
}

// usageHint es un error de uso (ErrUsage) cuya pista nombra la CLI: la
// terminal dice base y, a continuación, cli (con su separador); la app de
// escritorio, solo base y los pasos, si los hay.
func usageHint(base, cli string, steps ...NextStep) error {
	return WithSteps(usageError("%s%s", base, cli), base, steps...)
}

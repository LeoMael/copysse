package app

import "errors"

// Errores comunes de los casos de uso. Se envuelven con contexto; compáralos
// con errors.Is.
var (
	ErrCanceled    = errors.New("cancelado")
	ErrUnsupported = errors.New("no soportado por esta herramienta")
	ErrUnknownTool = errors.New("herramienta no registrada")
	ErrNoSessions  = errors.New("no hay sesiones")
	ErrMisconfig   = errors.New("caso de uso mal construido")
	// ErrUnknownAccount: el nombre de cuenta es válido pero no está
	// registrado en este equipo (AccountLookup.Resolve).
	ErrUnknownAccount = errors.New("cuenta no registrada")
)

// unknownAccountError conserva el texto para el usuario y es ErrUnknownAccount.
type unknownAccountError struct{ msg string }

func (e *unknownAccountError) Error() string { return e.msg }

func (e *unknownAccountError) Is(target error) bool { return target == ErrUnknownAccount }

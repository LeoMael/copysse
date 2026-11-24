package app

import (
	"errors"
	"fmt"
)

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
	// ErrExtNotFound: la extensión pedida (por nombre) no está en la cuenta
	// ni en el paquete.
	ErrExtNotFound = errors.New("extensión no encontrada")
)

// extNotFoundError conserva el texto para el usuario y es ErrExtNotFound.
type extNotFoundError struct{ msg string }

func (e *extNotFoundError) Error() string { return e.msg }

func (e *extNotFoundError) Is(target error) bool { return target == ErrExtNotFound }

// extNotFound es el error de una extensión pedida que no existe.
func extNotFound(format string, args ...any) error {
	return &extNotFoundError{msg: fmt.Sprintf(format, args...)}
}

// unknownAccountError conserva el texto para el usuario y es ErrUnknownAccount.
type unknownAccountError struct{ msg string }

func (e *unknownAccountError) Error() string { return e.msg }

func (e *unknownAccountError) Is(target error) bool { return target == ErrUnknownAccount }

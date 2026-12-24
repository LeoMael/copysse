package app

import (
	"errors"
	"fmt"
)

// Errores al conectar por ssh. Ninguno es ErrConnect: dicen qué falta.
var (
	// ErrNeedsPassword: el servidor pide contraseña y no se dio.
	ErrNeedsPassword = errors.New("el servidor pide la contraseña")
	// ErrNeedsKeyPassphrase: la llave ssh tiene una frase y no se dio (es
	// también ErrNeedsPassword).
	ErrNeedsKeyPassphrase = fmt.Errorf("la llave ssh tiene una frase de paso: %w", ErrNeedsPassword)
	// ErrWrongPassword: se dio una contraseña y ssh no entró.
	ErrWrongPassword = errors.New("la contraseña no es correcta")
	// ErrAskpassUnsupported: el ssh de este equipo es demasiado antiguo.
	ErrAskpassUnsupported = errors.New("el ssh de este equipo no permite dar la contraseña (hace falta OpenSSH 8.4 o " +
		"posterior): actualízalo o entra con una llave")
	// ErrHostKeyUnknown: es la primera vez que se ve ese servidor y nadie
	// aceptó su huella.
	ErrHostKeyUnknown = errors.New("la huella del servidor es nueva y nadie la ha aceptado")
)

// HostKeyUnknown es ErrHostKeyUnknown con la huella, para enseñarla.
type HostKeyUnknown struct {
	Host        string // como lo nombra ssh
	KeyType     string // ED25519…
	Fingerprint string // SHA256:…
}

func (e *HostKeyUnknown) Error() string {
	return fmt.Sprintf("%v: %s, %s %s. Compárala con la que te dé quien administra el servidor", ErrHostKeyUnknown, e.Host, e.KeyType,
		e.Fingerprint)
}

// Is hace que errors.Is(err, ErrHostKeyUnknown) funcione.
func (e *HostKeyUnknown) Is(target error) bool { return target == ErrHostKeyUnknown }

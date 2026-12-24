package app

import (
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// Errores del servidor (docs/SERVIDOR.md §7). Cada uno tiene su código de
// salida en present/jsonv1; se comparan con errors.Is.
var (
	// ErrConnect: ssh no pudo conectar (255, huella o autenticación).
	ErrConnect = errors.New("no se pudo conectar con el servidor")
	// ErrEnvIncomplete: al servidor le falta algo imprescindible.
	ErrEnvIncomplete = errors.New("el entorno del servidor está incompleto")
	// ErrHubLocked: otro equipo tiene el candado del espacio.
	ErrHubLocked = errors.New("el servidor está ocupado con otra subida; inténtalo en un momento")
	// ErrHubStale: HEAD cambió entre leer y confirmar (se reintenta).
	ErrHubStale = errors.New("el índice del servidor cambió mientras se subía")
	// ErrIntegrity: sha256, descifrado o un índice más antiguo que el visto.
	ErrIntegrity = errors.New("fallo de integridad")
	// ErrHubMissing: el almacén o el espacio no existen en el servidor.
	ErrHubMissing = errors.New("no existe en el servidor")
	// ErrHubExists: el espacio ya existe (al crearlo).
	ErrHubExists = errors.New("ya existe en el servidor")
	// ErrNotConnected: este equipo no tiene la llave del espacio.
	ErrNotConnected = errors.New("este equipo no está conectado a ese espacio")
	// ErrUsage: combinación de opciones no válida (código 2).
	ErrUsage = errors.New("uso incorrecto")
	// ErrPairGone: no hay ninguna llave esperando a otro equipo.
	ErrPairGone = errors.New("no hay ningún código pendiente en el servidor")
	// ErrWrongPassphrase: la frase de paso no abre la llave o la entrega.
	ErrWrongPassphrase = errors.New("frase de paso incorrecta")
	// ErrNeedsConfirmation: falta aceptar algo (código 3, con la vista previa).
	ErrNeedsConfirmation = errors.New("falta confirmación")
	// ErrDeliveryGone: la entrega de cuenta ya se usó, caducó o no existe.
	ErrDeliveryGone = errors.New("la entrega ya no está disponible")
)

// usageError es un error de uso con su texto.
func usageError(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrUsage, fmt.Sprintf(format, a...))
}

// hubUnsupportedError: la herramienta no puede usar el servidor. Es
// ErrUnsupported y, para la CLI, ErrUsage (código 2), con el texto para el
// usuario.
type hubUnsupportedError struct{ msg string }

func (e *hubUnsupportedError) Error() string { return e.msg }

func (e *hubUnsupportedError) Is(target error) bool {
	return target == ErrUnsupported || target == ErrUsage
}

// integrityError es un fallo de integridad con su contexto.
func integrityError(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrIntegrity, fmt.Sprintf(format, a...))
}

// NeedsConfirmation es el error de una operación que se detuvo antes de
// hacer nada porque faltan confirmaciones: lleva la vista previa y lo que
// falta aceptar (con --accept las de peligro y con -y las normales).
type NeedsConfirmation struct {
	Preview Preview
	Missing []domain.Confirmation
}

func (e *NeedsConfirmation) Error() string {
	ids := ""
	for i, c := range e.Missing {
		if i > 0 {
			ids += ","
		}
		ids += c.ID
	}
	return fmt.Sprintf("%s: %s", ErrNeedsConfirmation, ids)
}

// Is hace que errors.Is(err, ErrNeedsConfirmation) funcione.
func (e *NeedsConfirmation) Is(target error) bool { return target == ErrNeedsConfirmation }

// CheckFailed es el error de una comprobación del servidor con fallos:
// lleva las comprobaciones para mostrarlas (código 6).
type CheckFailed struct {
	Checks []DoctorCheck
	First  string // el primer fallo
	// Busy: entre los fallos está que ya hay un traspaso de ese proyecto en
	// el servidor (CheckBusy). Si es el único, es el código 7; con otros,
	// el 6 (primero hay que arreglar el servidor).
	Busy bool
	// Ignored (handoff) es lo que no viajaría (HandoffPreview.Ignored).
	Ignored []string
	// Status (server check) es lo mismo que Checks, como datos; nil si no se
	// miró todo.
	Status *ServerStatus
}

func (e *CheckFailed) Error() string {
	if !e.incomplete() {
		return e.First
	}
	return fmt.Sprintf("%s: %s", ErrEnvIncomplete, e.First)
}

// Is hace que errors.Is(err, ErrEnvIncomplete) (si falla algo más que
// Busy) y errors.Is(err, ErrHubLocked) (con Busy) funcionen.
func (e *CheckFailed) Is(target error) bool {
	switch target {
	case ErrHubLocked:
		return e.Busy
	case ErrEnvIncomplete:
		return e.incomplete()
	}
	return false
}

// incomplete: falla algo más que Busy.
func (e *CheckFailed) incomplete() bool {
	if !e.Busy {
		return true
	}
	for _, c := range e.Checks {
		if c.Level == CheckFail && c.Kind != CheckBusy {
			return true
		}
	}
	return false
}

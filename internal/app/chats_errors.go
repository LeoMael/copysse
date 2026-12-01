package app

import "errors"

// Errores de la gestión de conversaciones de este equipo.
var (
	// ErrTrashConflict: al restaurar ya hay algo en el destino.
	ErrTrashConflict = errors.New("ya existe en este equipo")
	// ErrTrashMissing: no está en la papelera.
	ErrTrashMissing = errors.New("no está en la papelera")
	// ErrTrashBusy: otra orden de copysse está usando la papelera.
	ErrTrashBusy = errors.New("otra orden de copysse está usando la papelera ahora: espera a que termine y vuelve a intentarlo")
	// ErrChatTouched: la conversación cambió en este equipo desde que se miró.
	ErrChatTouched = errors.New("la conversación cambió mientras tanto")
	// ErrTrashLeft: al deshacer, algo no pudo volver a su sitio y sigue en la
	// papelera.
	ErrTrashLeft = errors.New("no se pudo devolver todo a su sitio")
	// ErrChatUnsupported: la herramienta no sabe hacer lo que se pide con sus
	// conversaciones (es también ErrUnsupported).
	ErrChatUnsupported = errors.New("no disponible para esta herramienta")
)

// chatUnsupportedError conserva el texto para el usuario y es
// ErrUnsupported y ErrChatUnsupported.
type chatUnsupportedError struct{ msg string }

func (e *chatUnsupportedError) Error() string { return e.msg }

func (e *chatUnsupportedError) Is(target error) bool {
	return target == ErrUnsupported || target == ErrChatUnsupported
}

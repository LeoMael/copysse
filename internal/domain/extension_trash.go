package domain

import "time"

// ExtTrashTTL es cuánto se guarda una extensión en la papelera.
const ExtTrashTTL = 30 * 24 * time.Hour

// Confirmaciones de borrar extensiones de este equipo.
const (
	// ConfirmExtRm: mover extensiones a la papelera.
	ConfirmExtRm = "ext_rm"
	// ConfirmExtTrashEmpty: borrar para siempre lo de la papelera (peligro).
	ConfirmExtTrashEmpty = "trash_empty"
)

// ExtTrashed es una extensión en la papelera de este equipo.
type ExtTrashed struct {
	ID          string
	Tool        ToolID
	Account     string // "" si era de alcance machine
	Kind        ExtKind
	Name        string
	Scope       ExtScope
	Description string
	Hash        string
	Size        int64
	// Path es de dónde salió y a dónde vuelve.
	Path string
	// Link: era un enlace simbólico; se guarda el enlace, no lo que señala.
	Link      bool
	DeletedAt time.Time
}

// Key es la identidad normalizada de la extensión.
func (t ExtTrashed) Key() string { return ExtKey(t.Kind, t.Name) }

// Expires es cuándo deja de guardarse.
func (t ExtTrashed) Expires() time.Time { return t.DeletedAt.Add(ExtTrashTTL) }

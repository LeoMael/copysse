package domain

import "time"

// DeliverySeal va dentro de la capa interna de una entrega de cuenta (la de
// la frase de entrega), junto a la carga: el id de la entrega y su
// caducidad. Así el cifrado de una entrega no vale como otra entrega ni con
// otra caducidad.
type DeliverySeal struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Seal es el sello de d.
func (d *HubDelivery) Seal() DeliverySeal {
	return DeliverySeal{ID: d.ID, ExpiresAt: d.ExpiresAt}
}

// Sealed dice si la carga p y su sello s son los de d: mismo id, misma
// caducidad, misma herramienta y mismo modo que el registro del índice
// (el modo decide qué confirmaciones de peligro se piden).
func (d *HubDelivery) Sealed(p SecretPayload, s DeliverySeal) bool {
	return s.ID == d.ID && s.ExpiresAt.Equal(d.ExpiresAt) && p.Tool == d.Tool && p.Mode == d.Mode
}

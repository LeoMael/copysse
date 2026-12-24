package domain

import (
	"strings"
	"time"
)

// DeliverySeal va dentro de la capa interna de una entrega de cuenta, junto a
// la carga: el id de la entrega y su caducidad. Así el cifrado de una entrega
// no vale como otra entrega ni con otra caducidad.
type DeliverySeal struct {
	ID        string    `json:"id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Prefijos del id de una entrega: con frase de entrega y sin ella.
const (
	deliveryPrefix       = "d-"
	deliveryNoPassPrefix = "dn-"
	// Solo con frase: donde no hay llave de espacio (un workspace sin cifrar y
	// lo suelto), la de entrega es la única capa.
	deliveryPassOnlyPrefix = "dp-"
)

// NewDeliveryID es el id de una entrega. Que no lleve frase va en el propio id
// y no en un campo del registro, porque un copysse anterior que escriba el
// índice quitaría un campo que no conoce; el id, en cambio, lo conserva, y va
// también en el sello.
func NewDeliveryID(rnd string, noPass bool) string {
	if noPass {
		return deliveryNoPassPrefix + rnd
	}
	return deliveryPrefix + rnd
}

// NewPassOnlyDeliveryID es el id de una entrega cifrada solo con su frase.
func NewPassOnlyDeliveryID(rnd string) string { return deliveryPassOnlyPrefix + rnd }

// PassOnly: la entrega va cifrada solo con su frase, sin llave de espacio.
func (d *HubDelivery) PassOnly() bool { return strings.HasPrefix(d.ID, deliveryPassOnlyPrefix) }

// NoPassphrase: según el registro, la entrega se subió sin frase de entrega.
func (d *HubDelivery) NoPassphrase() bool { return strings.HasPrefix(d.ID, deliveryNoPassPrefix) }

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

// Confirmaciones de las entregas (además de account_share y keep_delivery).
const (
	// ConfirmNoDeliveryPass: la entrega va sin frase (peligro).
	ConfirmNoDeliveryPass = "no_delivery_passphrase"
	// ConfirmUnverifiedDelivery: al traer una entrega sin frase, nada prueba
	// quién la dejó ni de qué cuenta es (peligro).
	ConfirmUnverifiedDelivery = "unverified_delivery"
	// ConfirmKeepNoPass: sin frase y, además, para varios equipos (peligro).
	ConfirmKeepNoPass = "keep_no_passphrase"
	// ConfirmServerAccountRm: borrar una entrega del servidor (normal).
	ConfirmServerAccountRm = "server_account_rm"
)

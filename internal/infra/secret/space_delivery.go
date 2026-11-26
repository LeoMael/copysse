package secret

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// deliveryFormat es la versión de la capa interna de una entrega.
const deliveryFormat = 1

// deliveryInner es lo que cifra la frase de entrega: la carga y el sello de
// la entrega (id y caducidad), para que no valga como otra entrega.
type deliveryInner struct {
	Format  int                 `json:"format"`
	Seal    domain.DeliverySeal `json:"delivery"`
	Payload json.RawMessage     `json:"payload"`
}

// LockDelivery cifra una carga secreta y su sello con la frase de entrega.
// Los JSON en claro se ponen a cero al terminar.
func (Space) LockDelivery(p domain.SecretPayload, seal domain.DeliverySeal, pass string) ([]byte, error) {
	if err := checkNewPass(pass); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if seal.ID == "" || seal.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("%w: entrega sin id o sin caducidad", app.ErrMisconfig)
	}
	payload, err := MarshalPayload(p)
	if err != nil {
		return nil, err
	}
	defer clear(payload)
	plain, err := json.Marshal(deliveryInner{Format: deliveryFormat, Seal: seal, Payload: payload})
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	return Encrypt(plain, pass)
}

// UnlockDelivery abre lo que hizo LockDelivery y valida la carga. Con una
// frase incorrecta solo devuelve app.ErrWrongPassphrase: ningún dato.
func (Space) UnlockDelivery(data []byte, pass string) (domain.SecretPayload, domain.DeliverySeal, error) {
	plain, err := Decrypt(data, pass)
	if errors.Is(err, ErrWrongPassphrase) {
		return domain.SecretPayload{}, domain.DeliverySeal{}, app.ErrWrongPassphrase
	}
	if err != nil {
		return domain.SecretPayload{}, domain.DeliverySeal{}, err
	}
	defer clear(plain)
	var in deliveryInner
	dec := json.NewDecoder(bytes.NewReader(plain))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || in.Format != deliveryFormat || in.Seal.ID == "" {
		return domain.SecretPayload{}, domain.DeliverySeal{}, fmt.Errorf("%w: la entrega no es de copysse", app.ErrIntegrity)
	}
	defer clear(in.Payload)
	p, err := ParsePayload(in.Payload)
	if err != nil {
		return domain.SecretPayload{}, domain.DeliverySeal{}, err
	}
	return p, in.Seal, nil
}

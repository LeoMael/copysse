package secret

import (
	"bytes"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// openHeader es la primera línea de la capa interna de una entrega sin frase.
// Un copysse que no las conoce (hasta la v0.3.1) la intenta abrir con una
// frase y enseña esta línea en su error (age copia los primeros 22 bytes, lo
// que mide su propia cabecera: ni uno más); después devuelve la entrega a su
// sitio, sin consumirla.
const openHeader = "usa copysse >= v0.4.0\n"

// openMACPrefix separa el MAC de una entrega del del índice, que siempre
// empieza por «{».
const openMACPrefix = "copysse-delivery-no-passphrase-1\n"

// openInner es lo que autentica WrapDelivery. Kind va dentro: lo autenticado
// dice por sí solo que no lleva frase.
type openInner struct {
	Kind    string              `json:"kind"`
	Seal    domain.DeliverySeal `json:"delivery"`
	Payload json.RawMessage     `json:"payload"`
}

const openKind = "no-passphrase"

type openEnvelope struct {
	MAC   string          `json:"mac"`
	Inner json.RawMessage `json:"inner"`
}

// WrapDelivery es la capa interna de una entrega sin frase. No va cifrada: la
// cifra entera la capa de fuera, con el destinatario del espacio, que no
// autentica a quien cifra; por eso lleva un MAC con la llave del espacio.
func (s Space) WrapDelivery(identity string, p domain.SecretPayload, seal domain.DeliverySeal) ([]byte, error) {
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
	inner, err := json.Marshal(openInner{Kind: openKind, Seal: seal, Payload: payload})
	if err != nil {
		return nil, err
	}
	defer clear(inner)
	mac, err := s.openMAC(identity, inner)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(openEnvelope{MAC: hex.EncodeToString(mac), Inner: inner})
	if err != nil {
		return nil, err
	}
	defer clear(out)
	return append([]byte(openHeader), out...), nil
}

func (s Space) openMAC(identity string, inner []byte) ([]byte, error) {
	msg := append([]byte(openMACPrefix), inner...)
	defer clear(msg)
	return s.IndexMAC(identity, msg)
}

// UnwrapDelivery abre lo que hizo WrapDelivery. Lo demás (una entrega con
// frase, algo que no hizo quien tiene la llave) es app.ErrIntegrity.
func (s Space) UnwrapDelivery(identity string, data []byte) (domain.SecretPayload, domain.DeliverySeal, error) {
	fail := func() (domain.SecretPayload, domain.DeliverySeal, error) {
		return domain.SecretPayload{}, domain.DeliverySeal{}, fmt.Errorf("%w: el registro dice que la entrega no lleva frase, pero "+
			"su contenido no lo dice: no la abro", app.ErrIntegrity)
	}
	body, ok := bytes.CutPrefix(data, []byte(openHeader))
	var env openEnvelope
	if !ok || strictJSON(body, &env) != nil {
		return fail()
	}
	defer clear(env.Inner)
	want, err := s.openMAC(identity, env.Inner)
	if err != nil {
		return domain.SecretPayload{}, domain.DeliverySeal{}, err
	}
	got, err := hex.DecodeString(env.MAC)
	if err != nil || !hmac.Equal(got, want) {
		return fail()
	}
	var in openInner
	if strictJSON(env.Inner, &in) != nil || in.Kind != openKind || in.Seal.ID == "" {
		return fail()
	}
	defer clear(in.Payload)
	p, err := ParsePayload(in.Payload)
	if err != nil {
		return domain.SecretPayload{}, domain.DeliverySeal{}, err
	}
	return p, in.Seal, nil
}

// strictJSON decodifica un JSON sin campos desconocidos ni nada detrás.
func strictJSON(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return fmt.Errorf("sobran datos")
	}
	return nil
}

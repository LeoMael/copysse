package secret

import (
	"bytes"
	"encoding/json"
	"errors"

	"copysse/internal/domain"
)

// MaxPayload limita el tamaño de una carga leída de un archivo o de stdin.
const MaxPayload = 1 << 20

// MarshalPayload serializa la carga (formato 1, el mismo JSON que escribían
// las versiones anteriores de copysse).
func MarshalPayload(p domain.SecretPayload) ([]byte, error) {
	return json.Marshal(p)
}

// ParsePayload interpreta y valida una carga JSON: rechaza campos
// desconocidos y cargas de más de MaxPayload bytes. El error nunca muestra
// el contenido.
func ParsePayload(b []byte) (domain.SecretPayload, error) {
	if len(b) > MaxPayload {
		return domain.SecretPayload{}, errors.New("la carga es demasiado grande")
	}
	var p domain.SecretPayload
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return domain.SecretPayload{}, errors.New("la carga no es un JSON de copysse válido")
	}
	if err := p.Validate(); err != nil {
		return domain.SecretPayload{}, err
	}
	return p, nil
}

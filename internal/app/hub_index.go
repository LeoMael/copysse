package app

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/ids"
)

// macLabel separa la llave del MAC de cualquier otro uso de la identidad.
const macLabel = "copysse-hub-index-mac-1\x00"

// sealedIndex es lo que va dentro de index/<rev>.age: el índice y un
// HMAC-SHA256 con una llave que sale de la identidad del espacio. age con
// destinatario X25519 no autentica a quien cifra, y el destinatario es
// público (space.json): sin el MAC, el propio servidor podría fabricar un
// índice y objetos que se descifrarían bien. Con él, solo quien tiene la
// identidad puede escribir un índice válido, y el índice fija el sha256 de
// cada objeto.
type sealedIndex struct {
	MAC   string          `json:"mac"`
	Index json.RawMessage `json:"index"`
}

func newIndex(space string) *domain.HubIndex {
	return &domain.HubIndex{Format: domain.HubIndexFormat, Space: space, Chats: map[string]*domain.HubChat{}}
}

func indexMAC(identity string, body []byte) []byte {
	k := sha256.Sum256([]byte(macLabel + identity))
	m := hmac.New(sha256.New, k[:])
	m.Write(body)
	return m.Sum(nil)
}

// encodeIndex serializa, autentica y cifra el índice.
func encodeIndex(c SpaceCipher, identity, recipient string, idx *domain.HubIndex) ([]byte, error) {
	body, err := json.Marshal(idx)
	if err != nil {
		return nil, err
	}
	plain, err := json.Marshal(sealedIndex{MAC: hex.EncodeToString(indexMAC(identity, body)), Index: body})
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := c.Seal(recipient, bytes.NewReader(plain), &out); err != nil {
		return nil, fmt.Errorf("cifrar el índice: %w", err)
	}
	return out.Bytes(), nil
}

// decodeIndex descifra, comprueba el MAC y valida el índice.
func decodeIndex(c SpaceCipher, identity string, enc []byte) (*domain.HubIndex, error) {
	var plain bytes.Buffer
	if err := c.Open(identity, bytes.NewReader(enc), &plain); err != nil {
		return nil, err
	}
	var s sealedIndex
	if err := json.Unmarshal(plain.Bytes(), &s); err != nil {
		return nil, integrityError("el índice del servidor no es válido")
	}
	got, err := hex.DecodeString(s.MAC)
	if err != nil || !hmac.Equal(got, indexMAC(identity, s.Index)) {
		return nil, integrityError("el índice del servidor no lo escribió nadie con la llave del espacio")
	}
	idx := &domain.HubIndex{}
	if err := json.Unmarshal(s.Index, idx); err != nil {
		return nil, integrityError("el índice del servidor no es válido")
	}
	if err := checkIndex(idx); err != nil {
		return nil, err
	}
	return idx, nil
}

// checkIndex valida la forma del índice (aunque esté autenticado: nada del
// servidor se usa como ruta ni como orden sin validar).
func checkIndex(idx *domain.HubIndex) error {
	if idx.Format != domain.HubIndexFormat {
		return integrityError("formato de índice %d no soportado", idx.Format)
	}
	if idx.Chats == nil {
		idx.Chats = map[string]*domain.HubChat{}
	}
	for key, ch := range idx.Chats {
		if err := checkChat(key, ch); err != nil {
			return err
		}
	}
	for _, d := range idx.Accounts {
		if d == nil || !domain.ValidCredObject(d.Object) || !d.Tool.Valid() {
			return integrityError("el índice tiene una entrega no válida")
		}
	}
	return nil
}

func checkChat(key string, ch *domain.HubChat) error {
	if ch == nil || !ch.Tool.Valid() || !ids.ValidUUID(ch.ID) || key != domain.ChatKey(ch.Tool, ch.ID) {
		return integrityError("el índice tiene un chat no válido")
	}
	for _, r := range ch.Revs {
		if !domain.ValidObject(r.Object) {
			return integrityError("el índice nombra un objeto no válido")
		}
	}
	return nil
}

// cloneIndex copia el índice para preparar la revisión siguiente.
func cloneIndex(idx *domain.HubIndex) (*domain.HubIndex, error) {
	b, err := json.Marshal(idx)
	if err != nil {
		return nil, err
	}
	out := &domain.HubIndex{}
	if err := json.Unmarshal(b, out); err != nil {
		return nil, err
	}
	if out.Chats == nil {
		out.Chats = map[string]*domain.HubChat{}
	}
	return out, nil
}

// unreferenced son los objetos de before que after ya no nombra.
func unreferenced(before, after *domain.HubIndex) []string {
	keep := after.Objects()
	var out []string
	for o := range before.Objects() {
		if !keep[o] {
			out = append(out, "objects/"+o+".age")
		}
	}
	return out
}

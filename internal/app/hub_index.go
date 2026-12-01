package app

import (
	"bytes"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/ids"
)

// sealedIndex es lo que va dentro de index/<rev>.age: el índice y un
// HMAC-SHA256 con una llave que sale de la identidad del espacio
// (SpaceCipher.IndexMAC: HKDF sobre sus bytes). age con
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

// encodeIndex serializa, autentica y cifra el índice.
func encodeIndex(c SpaceCipher, identity, recipient string, idx *domain.HubIndex) ([]byte, error) {
	body, err := json.Marshal(idx)
	if err != nil {
		return nil, err
	}
	mac, err := c.IndexMAC(identity, body)
	if err != nil {
		return nil, err
	}
	plain, err := json.Marshal(sealedIndex{MAC: hex.EncodeToString(mac), Index: body})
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
	want, err := c.IndexMAC(identity, s.Index)
	if err != nil {
		return nil, err
	}
	got, err := hex.DecodeString(s.MAC)
	if err != nil || !hmac.Equal(got, want) {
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
		if err := checkChat(key, ch, idx.Rev); err != nil {
			return err
		}
		if ch.Born < 0 || ch.Born > idx.Rev {
			// Ningún chat entra después del índice que lo trae: sin hacerle
			// caso, o este equipo perdería su base en cada lectura.
			ch.Born = 0
		}
	}
	for _, d := range idx.Accounts {
		if d == nil || !domain.ValidCredObject(d.Object) || !d.Tool.Valid() {
			return integrityError("el índice tiene una entrega no válida")
		}
	}
	return checkExts(idx)
}

func checkChat(key string, ch *domain.HubChat, indexRev int) error {
	if ch == nil || !ch.Tool.Valid() || !ids.ValidUUID(ch.ID) || key != domain.ChatKey(ch.Tool, ch.ID) {
		return integrityError("el índice tiene un chat no válido")
	}
	prev := 0
	for _, r := range ch.Revs {
		if !domain.ValidObject(r.Object) {
			return integrityError("el índice nombra un objeto no válido")
		}
		if r.N <= prev || r.N > indexRev+domain.MaxRevAhead || r.Size < 0 || r.LogSize < 0 {
			return integrityError("el índice tiene una versión no válida")
		}
		prev = r.N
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

// objectOf es el objeto de un «objects/<sha>.age».
func objectOf(name string) string {
	return strings.TrimSuffix(strings.TrimPrefix(name, "objects/"), ".age")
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

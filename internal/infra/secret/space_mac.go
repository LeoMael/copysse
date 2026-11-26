package secret

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"strings"

	"filippo.io/age"
)

// indexMACInfo separa la llave del MAC del índice de cualquier otro uso de
// la identidad del espacio (HKDF, RFC 5869).
const indexMACInfo = "copysse-hub-index-mac-1"

// IndexMAC es el HMAC-SHA256 de body con una llave que sale, por HKDF-SHA256,
// de los 32 bytes de la identidad del espacio (no de su texto bech32): solo
// quien tiene la identidad puede escribir un índice válido.
func (Space) IndexMAC(identity string, body []byte) ([]byte, error) {
	scalar, err := identityBytes(identity)
	if err != nil {
		return nil, err
	}
	defer clear(scalar)
	key, err := hkdf.Key(sha256.New, scalar, nil, indexMACInfo, sha256.Size)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	m := hmac.New(sha256.New, key)
	m.Write(body)
	return m.Sum(nil), nil
}

// errBadIdentity: la identidad guardada no es una identidad X25519 de age.
var errBadIdentity = errors.New("la llave del espacio guardada en este equipo no es válida")

// identityBytes son los 32 bytes de una identidad X25519 de age (age ya
// comprobó su suma de control bech32 en ParseX25519Identity).
func identityBytes(identity string) ([]byte, error) {
	if _, err := age.ParseX25519Identity(identity); err != nil {
		return nil, errBadIdentity
	}
	out, ok := bech32Data(identity)
	if !ok || len(out) != 32 {
		clear(out)
		return nil, errBadIdentity
	}
	return out, nil
}

// bech32Data pasa a bytes los grupos de 5 bits de los datos de un texto
// bech32 ya validado (tras el último "1" y sin los 6 de la suma de control).
func bech32Data(s string) ([]byte, bool) {
	s = strings.ToLower(s)
	sep := strings.LastIndexByte(s, '1')
	if sep < 0 || len(s)-sep-1 < 6 {
		return nil, false
	}
	var out []byte
	var acc, bits uint
	for _, c := range s[sep+1 : len(s)-6] {
		v := strings.IndexRune(bech32Charset, c)
		if v < 0 {
			return nil, false
		}
		acc, bits = acc<<5|uint(v), bits+5
		if bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>bits))
			acc &= 1<<bits - 1
		}
	}
	return out, true
}

// bech32Charset es el alfabeto de bech32 (BIP 173).
const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

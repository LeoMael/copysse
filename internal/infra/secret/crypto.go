package secret

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
	"filippo.io/age/armor"
)

// ErrWrongPassphrase indica que la frase de paso no descifra el archivo.
var ErrWrongPassphrase = errors.New("frase de paso incorrecta o archivo dañado")

// MaxWorkFactor es el factor de trabajo de scrypt más alto que se acepta al
// descifrar (2^20, unos 1 GiB de memoria: el de key.age). Sin este límite un
// archivo hostil podría pedir 2^22 (unos 4 GiB).
const MaxWorkFactor = KeyWorkFactor

// binaryAgeHeader es el principio de un archivo de age sin armadura.
const binaryAgeHeader = "age-encryption.org/"

// LooksSealed dice si head (el principio de un archivo) es un archivo
// cifrado con age: con armadura ASCII (como los .copysse-auth) o binario.
// No descifra nada.
func LooksSealed(head []byte) bool {
	t := bytes.TrimLeft(head, " \t\r\n")
	return bytes.HasPrefix(t, []byte(armor.Header)) || bytes.HasPrefix(t, []byte(binaryAgeHeader))
}

// Encrypt cifra payload con age usando una frase de paso (scrypt con
// PayloadWorkFactor) y devuelve el resultado en formato ASCII armado.
func Encrypt(payload []byte, passphrase string) ([]byte, error) {
	return encrypt(payload, passphrase, cost.payload)
}

// encrypt es Encrypt con el factor de trabajo logN.
func encrypt(payload []byte, passphrase string, logN int) ([]byte, error) {
	if passphrase == "" {
		return nil, errors.New("falta la frase de paso")
	}
	r, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return nil, err
	}
	r.SetWorkFactor(logN)
	var buf bytes.Buffer
	aw := armor.NewWriter(&buf)
	w, err := age.Encrypt(aw, r)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(payload); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	if err := aw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decrypt descifra lo producido por Encrypt (acepta también age binario).
func Decrypt(data []byte, passphrase string) ([]byte, error) {
	id, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, err
	}
	id.SetMaxWorkFactor(MaxWorkFactor)
	var src io.Reader = bytes.NewReader(data)
	if trimmed := bytes.TrimLeft(data, " \t\r\n"); bytes.HasPrefix(trimmed, []byte(armor.Header)) {
		src = armor.NewReader(bytes.NewReader(trimmed))
	}
	r, err := age.Decrypt(src, id)
	if err != nil {
		return nil, decryptError(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		return nil, ErrWrongPassphrase
	}
	return out, nil
}

func decryptError(err error) error {
	var nm *age.NoIdentityMatchError
	if errors.As(err, &nm) {
		return ErrWrongPassphrase
	}
	if strings.Contains(err.Error(), "work factor too large") {
		return fmt.Errorf("el archivo pide un factor de trabajo de scrypt mayor que 2^%d: no lo creó copysse; no lo abro", MaxWorkFactor)
	}
	return fmt.Errorf("no se pudo descifrar: %w", err)
}

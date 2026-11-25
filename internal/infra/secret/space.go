package secret

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"filippo.io/age"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Space cifra con la identidad age X25519 de un espacio del servidor
// (app.SpaceCipher) y envuelve identidades y entregas con frase de paso por
// la misma ruta scrypt que Vault (app.PassCipher).
type Space struct{}

var (
	_ app.SpaceCipher = Space{}
	_ app.PassCipher  = Space{}
)

// NewSpaceKey crea una identidad X25519 nueva y su destinatario público.
func (Space) NewSpaceKey() (identity, recipient string, err error) {
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return "", "", fmt.Errorf("crear la llave del espacio: %w", err)
	}
	return id.String(), id.Recipient().String(), nil
}

// Recipient es el destinatario público de identity.
func (Space) Recipient(identity string) (string, error) {
	id, err := age.ParseX25519Identity(identity)
	if err != nil {
		return "", errors.New("la llave del espacio guardada en este equipo no es válida")
	}
	return id.Recipient().String(), nil
}

// Seal cifra src para recipient (un solo destinatario) en dst.
func (Space) Seal(recipient string, src io.Reader, dst io.Writer) error {
	r, err := age.ParseX25519Recipient(recipient)
	if err != nil {
		return errors.New("el destinatario del espacio no es válido")
	}
	w, err := age.Encrypt(dst, r)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		return err
	}
	return w.Close()
}

// Open descifra src con identity en dst. Un fallo es app.ErrIntegrity:
// age autentica el contenido, así que nada a medias es válido.
func (Space) Open(identity string, src io.Reader, dst io.Writer) error {
	id, err := age.ParseX25519Identity(identity)
	if err != nil {
		return errors.New("la llave del espacio guardada en este equipo no es válida")
	}
	r, err := age.Decrypt(src, id)
	if err != nil {
		return fmt.Errorf("%w: no se pudo descifrar con la llave del espacio", app.ErrIntegrity)
	}
	if _, err := io.Copy(dst, r); err != nil {
		return fmt.Errorf("%w: el contenido cifrado está dañado", app.ErrIntegrity)
	}
	return nil
}

// LockKey envuelve la identidad del espacio con la frase de paso.
func (Space) LockKey(identity, pass string) ([]byte, error) {
	if err := checkNewPass(pass); err != nil {
		return nil, err
	}
	return Encrypt([]byte(identity), pass)
}

// UnlockKey abre lo que hizo LockKey y comprueba que es una identidad.
func (Space) UnlockKey(data []byte, pass string) (string, error) {
	plain, err := Decrypt(data, pass)
	if errors.Is(err, ErrWrongPassphrase) {
		return "", app.ErrWrongPassphrase
	}
	if err != nil {
		return "", err
	}
	defer clear(plain)
	id := strings.TrimSpace(string(plain))
	if _, err := age.ParseX25519Identity(id); err != nil {
		return "", fmt.Errorf("%w: la llave del espacio no es una identidad age", app.ErrIntegrity)
	}
	return id, nil
}

// LockPayload cifra una carga secreta con la frase de entrega. El JSON en
// claro se pone a cero al terminar.
func (Space) LockPayload(p domain.SecretPayload, pass string) ([]byte, error) {
	if err := checkNewPass(pass); err != nil {
		return nil, err
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	plain, err := MarshalPayload(p)
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	return Encrypt(plain, pass)
}

// UnlockPayload abre lo que hizo LockPayload y valida la carga. Con una
// frase incorrecta solo devuelve app.ErrWrongPassphrase: ningún dato.
func (Space) UnlockPayload(data []byte, pass string) (domain.SecretPayload, error) {
	plain, err := Decrypt(data, pass)
	if errors.Is(err, ErrWrongPassphrase) {
		return domain.SecretPayload{}, app.ErrWrongPassphrase
	}
	if err != nil {
		return domain.SecretPayload{}, err
	}
	defer clear(plain)
	return ParsePayload(plain)
}

func checkNewPass(pass string) error {
	if utf8.RuneCountInString(pass) < MinPassphrase {
		return fmt.Errorf("la frase de paso debe tener al menos %d caracteres", MinPassphrase)
	}
	return nil
}

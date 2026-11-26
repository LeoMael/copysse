package secret

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"

	"copysse/internal/app"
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

// LockKey envuelve la identidad del espacio con la frase de paso (scrypt
// con KeyWorkFactor: protege todo el espacio y se abre una vez por equipo).
func (Space) LockKey(identity, pass string) ([]byte, error) {
	if err := checkNewPass(pass); err != nil {
		return nil, err
	}
	return encrypt([]byte(identity), pass, cost.key)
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

// checkNewPass vuelve a aplicar la regla al cifrar: ninguna ruta (CLI, app
// de escritorio) puede envolver con una frase débil.
func checkNewPass(pass string) error { return CheckNewPassphrase(pass) }

package secret

import (
	"errors"
	"fmt"
	"io"

	"filippo.io/age"

	"copysse/internal/app"
)

// PassFiles cifra un archivo entero solo con una frase (app.PassFiles): lo
// suelto del servidor. Es age con scrypt, sin armadura y sin cargarlo en
// memoria.
type PassFiles struct{}

var _ app.PassFiles = PassFiles{}

// SealWithPass cifra src en dst. La frase tiene que cumplir CheckNewPassphrase.
func (PassFiles) SealWithPass(src io.Reader, dst io.Writer, pass string) error {
	if err := checkNewPass(pass); err != nil {
		return err
	}
	r, err := age.NewScryptRecipient(pass)
	if err != nil {
		return err
	}
	r.SetWorkFactor(cost.payload)
	w, err := age.Encrypt(dst, r)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		return err
	}
	return w.Close()
}

// OpenWithPass descifra src en dst. Con otra frase es app.ErrWrongPassphrase y
// no escribe nada; con el contenido cambiado, app.ErrIntegrity.
func (PassFiles) OpenWithPass(src io.Reader, dst io.Writer, pass string) error {
	id, err := age.NewScryptIdentity(pass)
	if err != nil {
		return app.ErrWrongPassphrase // una frase vacía
	}
	id.SetMaxWorkFactor(MaxWorkFactor)
	r, err := age.Decrypt(src, id)
	if err != nil {
		if err = decryptError(err); errors.Is(err, ErrWrongPassphrase) {
			return app.ErrWrongPassphrase
		}
		return fmt.Errorf("%w: %v", app.ErrIntegrity, err)
	}
	if _, err := io.Copy(dst, r); err != nil {
		return fmt.Errorf("%w: el contenido cifrado está dañado", app.ErrIntegrity)
	}
	return nil
}

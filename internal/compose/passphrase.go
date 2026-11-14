package compose

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// PassphraseVault es un app.SecretVault de una sola operación con la frase
// de paso ya conocida (la app de escritorio la recibe del campo de
// contraseña). Reutiliza secret.Vault entero: la frase de paso le llega como
// si se escribiera por una tubería, así que la validación (MinPassphrase) y
// el cifrado son los mismos que en la terminal. No guarda la frase: cada
// Seal o Unseal abre su propia tubería y la cierra al terminar.
type PassphraseVault struct {
	pass string
}

var _ app.SecretVault = (*PassphraseVault)(nil)

// NewPassphraseVault valida que la frase de paso quepa en una línea.
func NewPassphraseVault(pass string) (*PassphraseVault, error) {
	if strings.ContainsAny(pass, "\r\n") {
		return nil, errors.New("la frase de paso no puede tener saltos de línea")
	}
	return &PassphraseVault{pass: pass}, nil
}

// Seal cifra p en dst; la frase se "escribe" dos veces (nueva y repetida).
func (v *PassphraseVault) Seal(ctx context.Context, dst string, p domain.SecretPayload) error {
	return v.with(2, func(sv *secret.Vault) error { return sv.Seal(ctx, dst, p) })
}

// Unseal descifra src. src no puede ser "-": aquí no hay entrada estándar.
func (v *PassphraseVault) Unseal(ctx context.Context, src string) (domain.SecretPayload, error) {
	if src == "-" {
		return domain.SecretPayload{}, errors.New("indica un archivo .copysse-auth")
	}
	var out domain.SecretPayload
	err := v.with(1, func(sv *secret.Vault) (err error) {
		out, err = sv.Unseal(ctx, src)
		return err
	})
	return out, err
}

// with ejecuta fn con un secret.Vault cuya entrada es una tubería que trae la
// frase de paso times veces. La tubería se cierra siempre al volver.
func (v *PassphraseVault) with(times int, fn func(*secret.Vault) error) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	_, werr := w.WriteString(strings.Repeat(v.pass+"\n", times))
	if cerr := w.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	return fn(&secret.Vault{Prompt: &secret.Prompt{In: r, Out: io.Discard}})
}

package secret

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Vault guarda cargas secretas en archivos cifrados con age y frase de paso
// (implementa app.SecretVault). El valor cero pide la frase de paso por
// stdin/stderr y, si la carga llega por stdin ("-"), por la terminal.
type Vault struct {
	// Prompt pide la frase de paso; nil = stdin y stderr.
	Prompt *Prompt
	// Stdin es de donde se lee la carga con Unseal("-"); nil = os.Stdin.
	Stdin io.Reader
	// OpenTTY abre la terminal para la frase de paso cuando stdin ya trae la
	// carga; nil = OpenTTY.
	OpenTTY func() (*os.File, error)
}

var _ app.SecretVault = (*Vault)(nil)

func (v *Vault) prompt() *Prompt {
	if v.Prompt == nil {
		v.Prompt = &Prompt{}
	}
	return v.Prompt
}

// Seal pide una frase de paso nueva (dos veces), cifra p y crea dst con
// permisos 0600 (ACL solo del usuario en Windows). Nunca pisa un archivo.
func (v *Vault) Seal(ctx context.Context, dst string, p domain.SecretPayload) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s ya existe: no lo piso", dst)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	pass, err := v.prompt().ReadNewPassphrase()
	if err != nil {
		return err
	}
	plain, err := MarshalPayload(p)
	if err != nil {
		return err
	}
	enc, err := Encrypt(plain, pass)
	if err != nil {
		return err
	}
	if err := WriteNew(dst, enc); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s ya existe: no lo piso", dst)
		}
		return err
	}
	return nil
}

// Unseal lee src ("-" = stdin, y entonces la frase de paso se pide a la
// terminal), pide la frase de paso, descifra y valida la carga.
func (v *Vault) Unseal(ctx context.Context, src string) (domain.SecretPayload, error) {
	data, pr, done, err := v.readSealed(src)
	if err != nil {
		return domain.SecretPayload{}, err
	}
	defer done()
	if err := ctx.Err(); err != nil {
		return domain.SecretPayload{}, err
	}
	pass, err := pr.ReadHidden("Frase de paso: ")
	if err != nil {
		return domain.SecretPayload{}, err
	}
	plain, err := Decrypt(data, pass)
	if err != nil {
		return domain.SecretPayload{}, err
	}
	return ParsePayload(plain)
}

// readSealed lee el archivo cifrado y elige de dónde pedir la frase de paso.
func (v *Vault) readSealed(src string) (data []byte, pr *Prompt, done func(), err error) {
	const limit = 4 * MaxPayload
	if src != "-" {
		fi, err := os.Stat(src)
		if err != nil {
			return nil, nil, nil, err
		}
		if fi.Size() > limit {
			return nil, nil, nil, fmt.Errorf("%s es demasiado grande para ser un archivo de copysse", src)
		}
		data, err = os.ReadFile(src)
		return data, v.prompt(), func() {}, err
	}
	in := v.Stdin
	if in == nil {
		in = os.Stdin
	}
	if data, err = io.ReadAll(io.LimitReader(in, limit)); err != nil {
		return nil, nil, nil, err
	}
	open := v.OpenTTY
	if open == nil {
		open = OpenTTY
	}
	tty, err := open()
	if err != nil {
		return nil, nil, nil, err
	}
	return data, &Prompt{In: tty, Out: v.prompt().Out}, func() { tty.Close() }, nil
}

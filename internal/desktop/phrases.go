package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
)

// opPhrases es el app.Passphrases de una sola operación del servidor: la
// frase del espacio y la de entrega llegan del campo de contraseña de la
// pantalla (como la de StartAuthExport); la contraseña de sudo y la
// frase de la llave ssh, que solo hacen falta si se piden, llegan con op:input secreto. Vive en
// la goroutine de la operación: el puente no la guarda en ningún registro.
type opPhrases struct {
	space    string
	delivery string
	loose    string // la de lo que va suelto
	pair     string // el código de otro equipo
	password string // la del usuario del servidor (ssh)
	// input pide un dato secreto (op:input); nil = no se puede preguntar.
	input func(ctx context.Context, prompt string, secret bool) (string, error)
}

var _ app.Passphrases = (*opPhrases)(nil)

// errNoPhrase: la operación pidió una frase que la pantalla no dio.
var errNoPhrase = errors.New("falta la frase de paso")

// sudoPrompt es lo que se pregunta si el administrador necesita contraseña.
const sudoPrompt = "Contraseña de sudo del administrador en el servidor (solo se usa ahora y no se guarda)"

// keyPrompt es lo que se pregunta si la llave ssh tiene su propia frase.
const keyPrompt = "Frase de la llave ssh de este equipo (solo se usa ahora y no se guarda)"

// Passphrase da la frase kind. Una frase nueva sigue la regla de las frases
// del servidor (checkNewPhrase).
func (p *opPhrases) Passphrase(ctx context.Context, kind string, isNew bool) (string, error) {
	var v string
	switch kind {
	case app.PassSpace:
		v = p.space
	case app.PassDelivery:
		v = p.delivery
	case app.PassLoose:
		v = p.loose
	case app.PassPair:
		v = p.pair
	case app.PassSSH:
		return p.sshPassword()
	case app.PassSSHKey:
		return p.ask(ctx, keyPrompt)
	case app.PassSudo:
		return p.ask(ctx, sudoPrompt)
	default:
		return "", fmt.Errorf("%w: frase de paso desconocida %q", app.ErrMisconfig, kind)
	}
	if v == "" {
		return "", errNoPhrase
	}
	if isNew {
		if err := checkNewPhrase(v); err != nil {
			return "", err
		}
	}
	return v, nil
}

func (p *opPhrases) sshPassword() (string, error) {
	if p.password == "" {
		return "", errors.New("falta la contraseña")
	}
	return p.password, nil
}

// ask pide un secreto con op:input.
func (p *opPhrases) ask(ctx context.Context, prompt string) (string, error) {
	if p.input == nil {
		return "", fmt.Errorf("%w: no hay a quién pedir la contraseña", app.ErrMisconfig)
	}
	v, err := p.input(ctx, prompt, true)
	if err != nil {
		return "", err
	}
	if strings.ContainsAny(v, "\r\n") {
		return "", errors.New("la contraseña no puede tener saltos de línea")
	}
	return v, nil
}

// checkPhraseLine rechaza una frase con saltos de línea (viajaría partida).
func checkPhraseLine(p string) error {
	if strings.ContainsAny(p, "\r\n") {
		return errors.New("la frase de paso no puede tener saltos de línea")
	}
	return nil
}

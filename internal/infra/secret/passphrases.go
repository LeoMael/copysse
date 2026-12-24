package secret

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
)

// Passphrases pide las frases de paso del servidor (app.Passphrases): en la
// terminal sin eco o, con FromStdin (--passphrase-stdin), una línea de la
// entrada estándar por frase. Nunca se guardan.
type Passphrases struct {
	Prompt *Prompt
	// FromStdin lee cada frase como una línea de Prompt.In (sin repetirla).
	FromStdin bool
	// NoPrompt: no hay a quién preguntar (--json sin --passphrase-stdin).
	NoPrompt bool
}

var _ app.Passphrases = (*Passphrases)(nil)

var passLabels = map[string]string{
	app.PassSpace:    "Frase de paso de tu espacio en el servidor",
	app.PassDelivery: "Frase de entrega de la cuenta (no se guarda en ningún sitio)",
	app.PassLoose:    "Frase de lo que va suelto (no se guarda: hará falta para bajarlo)",
	app.PassPair:     "Código que te dio el otro equipo (XXXX-XXXX-XXXX)",
	app.PassSSH:      "Contraseña de tu usuario en el servidor (no se guarda)",
	app.PassSSHKey:   "Frase de paso de tu llave ssh (no se guarda)",
	app.PassSudo:     "Contraseña de sudo del administrador en el servidor (no se guarda)",
}

// Passphrase pide la frase kind; isNew aplica CheckNewPassphrase y, en una
// terminal, pide escribirla dos veces.
func (p *Passphrases) Passphrase(ctx context.Context, kind string, isNew bool) (string, error) {
	if p.NoPrompt {
		return "", fmt.Errorf("%w: con --json la frase de paso se pasa con --passphrase-stdin", app.ErrUsage)
	}
	label, ok := passLabels[kind]
	if !ok {
		return "", fmt.Errorf("%w: frase de paso desconocida %q", app.ErrMisconfig, kind)
	}
	pr := p.Prompt
	if pr == nil {
		pr = &Prompt{}
	}
	if isNew {
		label += fmt.Sprintf(" (nueva: mínimo %d caracteres, con letras y números, símbolos o espacios, "+
			"y sin apoyarse en palabras comunes como password o 123456)", MinPassphrase)
	}
	pass, err := pr.ReadHiddenCtx(ctx, label+": ")
	if err != nil {
		return "", err
	}
	if !isNew {
		return pass, nil
	}
	if err := CheckNewPassphrase(pass); err != nil {
		return "", err
	}
	if p.FromStdin || !pr.IsTerminal() {
		return pass, nil
	}
	again, err := pr.ReadHiddenCtx(ctx, "Repítela: ")
	if err != nil {
		return "", err
	}
	if again != pass {
		return "", errors.New("las frases de paso no coinciden")
	}
	return pass, nil
}

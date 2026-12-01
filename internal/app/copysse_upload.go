package app

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// ConfirmInstallCopysse es subir este copysse al servidor (§12.5), también si
// ya hay uno más antiguo.
const ConfirmInstallCopysse = "install_copysse"

// userBin es donde queda el copysse que se sube, dentro del $HOME del servidor.
const userBin = "/.local/bin/copysse"

// CopysseUploader sube un binario a ~/.local/bin/copysse del servidor
// (infra/handoff.Link). Si ya había uno, deja su copia en copysse.prev y, si
// el nuevo no arranca, la devuelve a su sitio.
type CopysseUploader interface {
	Install(ctx context.Context, s domain.Server, binary string) (string, error)
}

// CopysseUpload sube este copysse al servidor cuando falta o es más antiguo
// (§5.4 y §12.5): solo si el servidor es del mismo sistema y arquitectura, y
// tras la confirmación install_copysse. Lo usan `handoff --install-copysse` y
// `server check --install-copysse`.
type CopysseUpload struct {
	Link         CopysseUploader
	Self         func() (string, error) // este binario
	GOOS, GOARCH string
	Version      string
}

// Run sube el binario y devuelve dónde quedó.
func (u CopysseUpload) Run(ctx context.Context, s domain.Server, f *ServerFacts, c Confirmer) (string, error) {
	if u.Link == nil || u.Self == nil || !samePlatform(u.GOOS, u.GOARCH, f.OS, f.Arch) {
		return "", fmt.Errorf("%w: el servidor es %s %s y este equipo %s/%s: instala allí copysse desde "+
			"https://github.com/LeoMael/copysse/releases", ErrEnvIncomplete, f.OS, f.Arch, u.GOOS, u.GOARCH)
	}
	if f.CopyssePath != "" && !strings.HasSuffix(f.CopyssePath, userBin) {
		return "", fmt.Errorf("%w: el copysse de %s está en %s, que no es de copysse: actualízalo allí (subir otro a "+
			"~%s no cambiaría el que se usa)", ErrEnvIncomplete, s.Name, f.CopyssePath, userBin)
	}
	ask := domain.Confirmation{ID: ConfirmInstallCopysse, Text: u.question(s, f)}
	if err := gated(c, nil, confirmAll(ctx, c, ask)); err != nil {
		return "", err
	}
	self, err := u.Self()
	if err != nil {
		return "", err
	}
	return u.Link.Install(ctx, s, self)
}

func (u CopysseUpload) question(s domain.Server, f *ServerFacts) string {
	mine := fmt.Sprintf("este copysse (%s/%s, %s)", u.GOOS, u.GOARCH, u.Version)
	there := copysseThere(f, u.Version)
	if there.State == CopysseMissing {
		return fmt.Sprintf("copysse no está en %s: ¿subir %s a ~%s del servidor?", s.Name, mine, userBin)
	}
	return fmt.Sprintf("En %s hay copysse %s: ¿cambiarlo por %s? El de ahora queda en ~%s.prev y vuelve a su sitio si "+
		"el nuevo no arranca allí.", s.Name, cmp.Or(there.Version, "(no dice su versión)"), mine, userBin)
}

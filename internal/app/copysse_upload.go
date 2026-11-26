package app

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// ConfirmInstallCopysse es subir este copysse al servidor (§12.5).
const ConfirmInstallCopysse = "install_copysse"

// CopysseUploader sube un binario a ~/.local/bin/copysse del servidor
// (infra/handoff.Link).
type CopysseUploader interface {
	Install(ctx context.Context, s domain.Server, binary string) (string, error)
}

// CopysseUpload sube este copysse al servidor cuando falta (§5.4 y §12.5):
// solo si el servidor es del mismo sistema y arquitectura, y tras la
// confirmación install_copysse. Lo usan `handoff --install-copysse` y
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
	ask := domain.Confirmation{ID: ConfirmInstallCopysse, Text: fmt.Sprintf("copysse no está en %s: ¿subir este "+
		"copysse (%s/%s, %s) a ~/.local/bin/copysse del servidor?", s.Name, u.GOOS, u.GOARCH, u.Version)}
	if err := gated(c, nil, confirmAll(ctx, c, ask)); err != nil {
		return "", err
	}
	self, err := u.Self()
	if err != nil {
		return "", err
	}
	return u.Link.Install(ctx, s, self)
}

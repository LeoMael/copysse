package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
)

// ConfirmInstallCopysse es subir este copysse al servidor (§12.5), también si
// ya hay uno más antiguo.
const ConfirmInstallCopysse = "install_copysse"

// ConfirmReinstallCopysse es cambiar uno que dice ser igual o más nuevo, pero
// no se comporta como tal (peligro).
const ConfirmReinstallCopysse = "reinstall_copysse"

// userBin es donde queda el copysse que se sube, dentro del $HOME del servidor.
const userBin = "/.local/bin/copysse"

// CopysseUploader sube un binario a ~/.local/bin/copysse del servidor
// (infra/handoff.Link). Si ya había uno, deja su copia en copysse.prev y, si
// el nuevo no arranca, la devuelve a su sitio.
// Con inUse (el que se usa allí; "" = ninguno), solo si es ese.
type CopysseUploader interface {
	Install(ctx context.Context, s domain.Server, binary, inUse string) (string, error)
}

// CopysseAuditor comprueba cómo se porta el copysse del servidor
// (infra/handoff.Link).
type CopysseAuditor interface {
	// RefusesEmptyToken: como HandoffLink.RefusesEmptyToken.
	RefusesEmptyToken(ctx context.Context, s domain.Server, bin string) (bool, error)
}

// CopysseUpload sube este copysse al servidor cuando falta o es más antiguo
// (§5.4 y §12.5): solo si el servidor es del mismo sistema y arquitectura, y
// tras la confirmación install_copysse. Lo usan `handoff --install-copysse` y
// `server check --install-copysse`.
type CopysseUpload struct {
	Link         CopysseUploader
	Audit        CopysseAuditor         // nil = no se comprueba
	Self         func() (string, error) // este binario
	GOOS, GOARCH string
	Version      string
}

// lies dice si el copysse de allí, que se declara igual o más nuevo que este,
// no se comporta como tal: no lleva las correcciones de la auditoría.
func (u CopysseUpload) lies(ctx context.Context, s domain.Server, f *ServerFacts) (bool, error) {
	if u.Audit == nil {
		return false, nil
	}
	ok, err := u.Audit.RefusesEmptyToken(ctx, s, remoteBin(s, f))
	if errors.Is(err, ErrConnect) || ctx.Err() != nil {
		return false, errOr(err, ctx.Err())
	}
	return !ok, nil // no supo ni responder: tampoco
}

// Run sube el binario y devuelve dónde quedó.
func (u CopysseUpload) Run(ctx context.Context, s domain.Server, f *ServerFacts, c Confirmer) (string, error) {
	return u.run(ctx, s, f, c, domain.Confirmation{ID: ConfirmInstallCopysse, Text: u.question(s, f)})
}

// Reinstall es Run sobre uno que miente (lies): pide su propia confirmación.
func (u CopysseUpload) Reinstall(ctx context.Context, s domain.Server, f *ServerFacts, c Confirmer) (string, error) {
	return u.run(ctx, s, f, c, domain.Confirmation{ID: ConfirmReinstallCopysse, Danger: true, Text: fmt.Sprintf("En %s hay un copysse "+
		"que dice ser %s (aquí, %s), pero no se comporta como tal: le faltan correcciones de seguridad. ¿Cambiarlo por este? El de "+
		"ahora queda en ~%s.prev. Si lo compilaste tú, di que no y actualízalo allí.", s.Name,
		cmp.Or(copysseThere(f, u.Version).Version, "(no dice su versión)"), cmp.Or(cleanVersion(u.Version), "sin versión"), userBin)})
}

func (u CopysseUpload) run(ctx context.Context, s domain.Server, f *ServerFacts, c Confirmer, ask domain.Confirmation) (string, error) {
	if u.Link == nil || u.Self == nil || !samePlatform(u.GOOS, u.GOARCH, f.OS, f.Arch) {
		return "", fmt.Errorf("%w: el servidor es %s %s y este equipo %s/%s: instala allí copysse desde "+
			"https://github.com/LeoMael/copysse/releases", ErrEnvIncomplete, f.OS, f.Arch, u.GOOS, u.GOARCH)
	}
	if f.CopyssePath != "" && !strings.HasSuffix(f.CopyssePath, userBin) {
		return "", fmt.Errorf("%w: el copysse de %s está en %s, que no es de copysse: actualízalo allí (subir otro a "+
			"~%s no cambiaría el que se usa)", ErrEnvIncomplete, s.Name, f.CopyssePath, userBin)
	}
	if err := gated(c, nil, confirmAll(ctx, c, ask)); err != nil {
		return "", err
	}
	self, err := u.Self()
	if err != nil {
		return "", err
	}
	return u.Link.Install(ctx, s, self, f.CopyssePath)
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

package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"copysse/internal/domain"
)

// spaceOpener crea o abre la identidad de un espacio del servidor con su
// frase de paso (docs/SERVIDOR.md §2.2): la comparten Servers (el espacio
// personal) y Team (los grupos).
type spaceOpener struct {
	admin   HubAdmin
	cipher  SpaceCipher
	pass    PassCipher
	phrases Passphrases
	clock   func() time.Time
	// newPass da la frase de uno nuevo sin pedirla (un código de recuperación).
	newPass func() (string, error)
}

// connect abre el espacio si existe o lo crea (de tipo kind) si no; dice si
// lo creó.
func (o spaceOpener) connect(ctx context.Context, srv domain.Server, space, kind string) (bool, string, error) {
	ok, err := o.exists(ctx, srv, space)
	if err != nil {
		return false, "", err
	}
	if ok {
		id, err := o.open(ctx, srv, space)
		return false, id, err
	}
	id, err := o.create(ctx, srv, space, kind)
	if errors.Is(err, ErrHubExists) {
		id, err = o.open(ctx, srv, space)
		return false, id, err
	}
	return err == nil, id, err
}

// exists dice si el espacio ya está en el servidor.
func (o spaceOpener) exists(ctx context.Context, srv domain.Server, space string) (bool, error) {
	spaces, err := o.admin.Spaces(ctx, srv)
	if err != nil {
		return false, err
	}
	return slices.Contains(spaces, space), nil
}

// open pide la frase del espacio y abre su identidad.
func (o spaceOpener) open(ctx context.Context, srv domain.Server, space string) (string, error) {
	wrapped, err := o.admin.SpaceKey(ctx, srv, space)
	if err != nil {
		return "", err
	}
	pass, err := o.phrases.Passphrase(ctx, PassSpace, false)
	if err != nil {
		return "", err
	}
	id, err := o.pass.UnlockKey(wrapped, pass)
	if code, ok := domain.ParseRecoveryCode(pass); ok && code != pass && errors.Is(err, ErrWrongPassphrase) {
		id, err = o.pass.UnlockKey(wrapped, code) // el de recuperación, copiado a mano
	}
	if err != nil {
		return "", fmt.Errorf("abrir el espacio %s: %w", space, err)
	}
	return id, nil
}

// create pide una frase nueva, crea la identidad y la deja envuelta en el
// servidor (ErrHubExists si otro equipo lo creó antes).
func (o spaceOpener) create(ctx context.Context, srv domain.Server, space, kind string) (string, error) {
	id, rcp, wrapped, err := o.newKey(ctx)
	if err != nil {
		return "", err
	}
	info := domain.SpaceInfo{Name: space, Kind: kind, Recipient: rcp, CreatedAt: clockNow(o.clock).UTC()}
	if err := o.admin.InitSpace(ctx, srv, info, wrapped); err != nil {
		return "", err
	}
	return id, nil
}

// newKey pide una frase nueva y crea una identidad: ella, su destinatario y
// ella envuelta con la frase.
func (o spaceOpener) newKey(ctx context.Context) (id, rcp string, wrapped []byte, err error) {
	ask := o.newPass
	if ask == nil {
		ask = func() (string, error) { return o.phrases.Passphrase(ctx, PassSpace, true) }
	}
	pass, err := ask()
	if err != nil {
		return "", "", nil, err
	}
	if id, rcp, err = o.cipher.NewSpaceKey(); err != nil {
		return "", "", nil, err
	}
	wrapped, err = o.pass.LockKey(id, pass)
	return id, rcp, wrapped, err
}

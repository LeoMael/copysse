package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// ServerInstallKeyRequest es `server install-key`.
type ServerInstallKeyRequest struct {
	Name    string
	KeyPath string // "" = la dedicada o la primera de ssh por defecto
	ConnectOptions
}

// ServerInstallKeyPreview es la llave que se añadirá en el servidor.
type ServerInstallKeyPreview struct {
	Server     domain.Server
	Key        *SSHKey // nil: se creará la dedicada
	Restricted bool    // va limitada (restrict,pty)
}

func (*ServerInstallKeyPreview) isPreview() {}

// ServerInstallKeyResult es lo que quedó.
type ServerInstallKeyResult struct {
	Server     domain.Server
	Key        SSHKey
	KeyCreated bool
	KeyAdded   bool // false: ya estaba en el servidor
	Restricted bool
	Verified   bool // se entró solo con ella
}

// InstallKey es «no volver a pedir la contraseña», como ssh-copy-id: añade
// una llave de este equipo al usuario del servidor, comprueba que se entra
// solo con ella y la deja como la del servidor.
func (s *Servers) InstallKey(ctx context.Context, req ServerInstallKeyRequest, c Confirmer) (*ServerInstallKeyResult, error) {
	if s.d.KeyInstall == nil || s.d.SSHKeys == nil {
		return nil, fmt.Errorf("%w: a Servers le falta KeyInstall o SSHKeys", ErrMisconfig)
	}
	srv, err := s.personal(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	key, restricted, err := s.keyToInstall(ctx, req.KeyPath)
	if err != nil {
		return nil, err
	}
	pv := &ServerInstallKeyPreview{Server: srv, Key: key, Restricted: restricted}
	if err := gateAsk(ctx, c, pv, installKeyAsks(pv)...); err != nil {
		return nil, err
	}
	res := &ServerInstallKeyResult{Restricted: restricted}
	if key == nil {
		if key, err = s.d.SSHKeys.CreateKey(ctx); err != nil {
			return nil, fmt.Errorf("crear la llave ssh: %w", err)
		}
		res.KeyCreated = true
	}
	res.Key = *key
	err = s.dial(ctx, srv, req.ConnectOptions, c, func(ctx context.Context) (err error) {
		res.KeyAdded, err = s.d.KeyInstall.InstallKey(ctx, srv, key.Public, restricted)
		return err
	})
	if err != nil {
		return nil, err
	}
	srv.Identity = key.Private
	if err := s.d.KeyInstall.CheckKey(ctx, srv); err != nil {
		return nil, keyCheckError(srv, err)
	}
	res.Server, res.Verified = srv, true
	return res, s.d.Repo.SaveServer(ctx, srv)
}

// keyToInstall es la llave indicada o la de siempre (nil si hay que crearla)
// y si va limitada en el servidor.
func (s *Servers) keyToInstall(ctx context.Context, path string) (*SSHKey, bool, error) {
	key, err := s.findKey(ctx, ServerKeyRequest{KeyPath: path})
	if err != nil {
		return nil, false, err
	}
	if key != nil && key.Private == "" {
		return nil, false, usageError("de esa llave solo está la pública (%s): elige una que tenga las dos", key.Path)
	}
	restricted, err := s.isDedicated(ctx, key)
	return key, restricted, err
}

// isDedicated: la llave es la de copysse (o se va a crear), que no necesita
// reenvíos. Una tuya de siempre no se limita: cambiaría lo que hace tu ssh.
func (s *Servers) isDedicated(ctx context.Context, key *SSHKey) (bool, error) {
	if key == nil {
		return true, nil
	}
	d, err := s.d.SSHKeys.FindDedicated(ctx)
	return d != nil && d.Path == key.Path, err
}

func installKeyAsks(pv *ServerInstallKeyPreview) []domain.Confirmation {
	var out []domain.Confirmation
	name := "~/.ssh/copysse_ed25519"
	if pv.Key == nil {
		out = append(out, createKeyAsk())
	} else {
		name = pv.Key.Path
	}
	return append(out, domain.Confirmation{ID: domain.ConfirmInstallKey, Text: fmt.Sprintf(
		"Se añadirá tu llave pública %s a ~/.ssh/authorized_keys de %s, sin tocar las que haya. Desde entonces este equipo "+
			"entra sin contraseña. ¿Añadirla?", name, pv.Server.Target)})
}

func keyCheckError(srv domain.Server, err error) error {
	why := "el servidor no deja entrar solo con ella"
	if errors.Is(err, ErrConnect) || errors.Is(err, ErrNeedsPassword) {
		why = "el servidor no deja entrar solo con ella (puede que tenga una frase de paso o que allí no se acepten llaves)"
	}
	return fmt.Errorf("la llave se añadió a %s, pero %s: sigue pidiendo la contraseña. %w", srv.Target, why, err)
}

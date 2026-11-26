package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"copysse/internal/domain"
)

// ErrNoSSHKey: este equipo no tiene ninguna llave ssh que copysse pueda
// usar (server key sin --create).
var ErrNoSSHKey = errors.New("no hay llave ssh en este equipo")

// ServerKeyRequest es `copysse server key`.
type ServerKeyRequest struct {
	KeyPath string // llave indicada ("" = la dedicada o la primera de ssh por defecto)
	Create  bool   // si no hay ninguna, crear la dedicada (confirmación create_key)
}

// ServerKeyPreview es la llave dedicada que se va a crear.
type ServerKeyPreview struct{}

func (*ServerKeyPreview) isPreview() {}

// ServerKeyResult es la llave pública que usaría copysse en este equipo.
type ServerKeyResult struct {
	Key     SSHKey // la pública lleva el comentario "copysse", como viaja en setup
	Type    string // "ssh-ed25519", "ssh-rsa"…
	Created bool   // se acaba de crear
}

// createKeyAsk es la confirmación de crear la llave dedicada (server setup
// y server key --create).
func createKeyAsk() domain.Confirmation {
	return domain.Confirmation{ID: ConfirmCreateKey,
		Text: "No hay llave ssh en este equipo. ¿Crear la llave dedicada ~/.ssh/copysse_ed25519?"}
}

// Key muestra la llave pública que usaría copysse en este equipo: la misma
// búsqueda que `server setup` (docs/SERVIDOR.md §14, paso 1). Es la que un
// miembro pasa a quien administra el servidor del grupo. Con Create, si no
// hay ninguna, crea la dedicada tras la confirmación create_key; sin él, da
// ErrNoSSHKey.
func (s *Servers) Key(ctx context.Context, req ServerKeyRequest, c Confirmer) (*ServerKeyResult, error) {
	if s.d.SSHKeys == nil {
		return nil, fmt.Errorf("%w: a Servers le falta SSHKeys", ErrMisconfig)
	}
	if req.Create && req.KeyPath != "" {
		return nil, usageError("--create crea la llave dedicada ~/.ssh/copysse_ed25519: no va con --key")
	}
	key, err := s.d.SSHKeys.FindKey(ctx, req.KeyPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, usageError("no encuentro la llave %s", req.KeyPath)
		}
		return nil, err
	}
	if key != nil {
		return keyResult(*key, false), nil
	}
	if !req.Create {
		return nil, fmt.Errorf("%w: créala con «copysse server key --create»", ErrNoSSHKey)
	}
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if err := gateAsk(ctx, c, &ServerKeyPreview{}, createKeyAsk()); err != nil {
		return nil, err
	}
	k, err := s.d.SSHKeys.CreateKey(ctx)
	if err != nil {
		return nil, fmt.Errorf("crear la llave ssh: %w", err)
	}
	return keyResult(*k, true), nil
}

func keyResult(k SSHKey, created bool) *ServerKeyResult {
	typ, _, _ := strings.Cut(k.Public, " ")
	return &ServerKeyResult{Key: k, Type: typ, Created: created}
}

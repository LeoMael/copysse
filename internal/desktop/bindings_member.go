package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/present"
)

// Lo que hace un miembro de un grupo en este equipo (DESKTOP_BRIDGE.md,
// "Ampliación: servidor propio, fase 2"): ver o crear su llave ssh (server
// key) para pasársela a quien administra el servidor, y salir de un grupo
// (server rm del servidor del grupo, nunca --purge).

// SSHKey es la llave dedicada de copysse en este equipo
// (~/.ssh/copysse_ed25519; nunca otra, como id_ed25519), sin crear nada.
// Sin ella, Found es false: la crea StartSSHKeyCreate.
func (a *API) SSHKey() (SSHKeyInfo, error) {
	res, err := a.d.Server.Servers.Key(a.base, app.ServerKeyRequest{Dedicated: true}, nil)
	if errors.Is(err, app.ErrNoSSHKey) {
		return SSHKeyInfo{}, nil
	}
	if err != nil {
		return SSHKeyInfo{}, userError(err)
	}
	return SSHKeyInfo{Found: true, Path: san(res.Key.Path), Public: san(res.Key.Public), Type: san(res.Type)}, nil
}

// StartSSHKeyCreate crea la llave dedicada ~/.ssh/copysse_ed25519 si falta
// (aunque haya otras), tras op:confirm (create_key); si ya está, no crea
// nada. Después, SSHKey la enseña.
func (a *API) StartSSHKeyCreate() (string, error) {
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Servers.Key(ctx, app.ServerKeyRequest{Dedicated: true, Create: true}, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ServerKeyResult(res)}, nil
	}), nil
}

// StartTeamLeave sale del grupo en este equipo: quita el servidor del grupo
// server (op:confirm con lo que se borra y lo que se queda). Solo vale para
// el servidor de un grupo, y nunca borra su almacén.
func (a *API) StartTeamLeave(server string) (string, error) {
	server = strings.TrimSpace(server)
	if server == "" {
		return "", errors.New("elige el grupo del que quieres salir")
	}
	list, err := a.d.Server.Servers.List(a.base)
	if err != nil {
		return "", userError(err)
	}
	if !isTeamServer(list, server) {
		return "", fmt.Errorf("%s no es el servidor de un grupo: quítalo en Servidor → Estado", san(server))
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Servers.Remove(ctx, server, false, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ServerRemoveResult(res)}, nil
	}), nil
}

func isTeamServer(list []app.ServerEntry, name string) bool {
	for _, e := range list {
		if e.Server.Name == name {
			return e.Server.Team != ""
		}
	}
	return false
}

package desktop

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Servidor → Conectar (docs/DISENO_v0.5.0.md): entrar con contraseña o con
// llave, elegir entre los servidores, desconectar y olvidar.

// LocalSSHKeys son las llaves privadas de ~/.ssh.
func (a *API) LocalSSHKeys() ([]LocalKey, error) {
	r, err := a.d.Server.Servers.LocalKeys(a.base)
	if err != nil {
		return nil, userError(err)
	}
	return localKeysOf(r.Keys), nil
}

// SSHHosts son los alias de ~/.ssh/config, sin conectar.
func (a *API) SSHHosts() ([]SSHHost, error) {
	ls, err := a.d.Server.Servers.SSHHosts(a.base)
	if err != nil {
		return nil, userError(err)
	}
	return sshHostsOf(ls), nil
}

// PickSSHKey abre el diálogo de elegir un archivo en ~/.ssh ("" si se cancela).
func (a *API) PickSSHKey() (string, error) {
	home, err := a.d.HomeDir()
	if err != nil {
		return "", userError(err)
	}
	p, err := a.d.Dialogs.OpenFileIn("Elegir la llave privada", filepath.Join(home, ".ssh"), "")
	return p, userError(err)
}

// SelectServer lo deja como el último usado, sin conectar.
func (a *API) SelectServer(name string) error {
	_, err := a.d.Server.Servers.Use(a.base, app.ServerUseRequest{Name: name, NoConnect: true}, nil)
	return userError(err)
}

// ServerDisconnect cierra la conexión abierta con el servidor.
func (a *API) ServerDisconnect(name string) error {
	_, err := a.d.Server.Servers.Disconnect(a.base, name)
	return userError(err)
}

// errNoTarget: no se dijo a dónde conectar.
var errNoTarget = errors.New("di a qué servidor conectar")

// StartServerConnect conecta con el servidor: si no estaba registrado, lo
// registra (server add); si lo estaba, entra en él (server use). Una huella
// nueva llega como op:confirm de peligro y la frase de la llave, con op:input
// secreto. password "" = sin contraseña.
func (a *API) StartServerConnect(req ServerConnectReq, password string) (string, error) {
	srv := domain.Server{Name: strings.TrimSpace(req.Name), Target: strings.TrimSpace(req.Target), Port: req.Port,
		Identity: strings.TrimSpace(req.Identity)}
	if err := checkPassword(password); err != nil {
		return "", err
	}
	if strings.HasSuffix(srv.Identity, ".pub") {
		return "", errors.New("elige la llave privada: el archivo sin «.pub»")
	}
	known, err := a.registered(srv)
	if err != nil {
		return "", err
	}
	if !known {
		if srv.Target == "" {
			return "", errNoTarget
		}
		if err := srv.Validate(); err != nil {
			return "", userError(err)
		}
	}
	o := app.ConnectOptions{Password: password != "", AskKeyPass: true}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		s, _, err := a.hubWith(c, &opPhrases{password: password})
		if err != nil {
			return outcome{}, err
		}
		if known {
			res, err := s.Use(ctx, app.ServerUseRequest{Name: srv.Name, ConnectOptions: o}, c)
			if err != nil {
				return outcome{lines: hubFailure(err)}, err
			}
			return outcome{lines: deskLines(present.ServerUseResult(res))}, nil
		}
		res, err := s.Add(ctx, app.ServerAddRequest{Server: srv, ConnectOptions: o}, c)
		if err != nil {
			return outcome{lines: hubFailure(err)}, err
		}
		return outcome{lines: deskLines(present.ServerAddResult(res))}, nil
	}), nil
}

// registered dice si srv ya está en este equipo; con otro destino es un error
// (ese nombre ya es de otro).
func (a *API) registered(srv domain.Server) (bool, error) {
	list, err := a.d.Server.Servers.List(a.base)
	if err != nil {
		return false, userError(err)
	}
	for _, e := range list {
		if e.Server.Name != srv.Name || srv.Name == "" {
			continue
		}
		if srv.Target != "" && srv.Target != e.Server.Target {
			return false, errors.New("ya hay un servidor que se llama " + san(srv.Name) + ": ponle otro nombre")
		}
		return true, nil
	}
	return false, nil
}

// checkPassword rechaza una contraseña con saltos de línea.
func checkPassword(p string) error {
	if strings.ContainsAny(p, "\r\n\x00") {
		return errors.New("la contraseña no puede tener saltos de línea")
	}
	return nil
}

// StartServerInstallKey es «No volver a pedir la contraseña»: añade una llave
// de este equipo al usuario del servidor y comprueba que se entra con ella.
func (a *API) StartServerInstallKey(server, password string) (string, error) {
	if err := checkPassword(password); err != nil {
		return "", err
	}
	req := app.ServerInstallKeyRequest{Name: server, ConnectOptions: app.ConnectOptions{Password: password != "", AskKeyPass: true}}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		s, _, err := a.hubWith(c, &opPhrases{password: password})
		if err != nil {
			return outcome{}, err
		}
		res, err := s.InstallKey(ctx, req, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.InstallKeyResult(res))}, nil
	}), nil
}

// StartServerForget lo quita de este equipo sin tocar el servidor: op:choose
// forget_keys (qué hacer con las llaves de sus workspaces) y op:confirm.
func (a *API) StartServerForget(name string) (string, error) {
	if name == "" {
		return "", errors.New("elige el servidor que quieres olvidar")
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Servers.Forget(ctx, app.ServerForgetRequest{Name: name}, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.ServerForgetResult(res))}, nil
	}), nil
}

// ServerSummary es el resumen del servidor ("" = el último usado).
func (a *API) ServerSummary(server string) (ServerSummary, error) {
	r, err := a.d.Server.Summary.Summary(a.base, strings.TrimSpace(server))
	if err != nil {
		return ServerSummary{}, userError(err)
	}
	return serverSummaryOf(r), nil
}

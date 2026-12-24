package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
)

// Servidor → Estado (DESKTOP_BRIDGE.md, "Ampliación: servidor propio"): registrar,
// preparar, revisar y quitar servidores. Las confirmaciones de peligro
// (preparar como root, borrar el almacén) llegan como op:confirm con
// danger: el puente es el Confirmer, nunca un ConfirmGate con --accept.

// Servers son los servidores registrados en este equipo (no se conecta).
func (a *API) Servers() ([]Server, error) {
	list, err := a.d.Server.Servers.List(a.base)
	if err != nil {
		return nil, userError(err)
	}
	out := make([]Server, 0, len(list))
	for _, e := range list {
		out = append(out, serverOf(e))
	}
	return out, nil
}

// ServerChecks revisa el servidor name ("" = el de por defecto) con una sola
// conexión y sin cambiar nada. Un fallo de la revisión no es un error: las
// comprobaciones dicen qué falta (el arreglo de permisos es StartServerCheck).
func (a *API) ServerChecks(name string) ([]Check, error) {
	res, err := a.d.Server.Servers.Check(a.base, name, nil)
	if err != nil {
		var cf *app.CheckFailed
		if !errors.As(err, &cf) {
			return nil, userError(err)
		}
		if res == nil {
			res = &app.ServerCheckResult{Checks: cf.Checks}
		}
	}
	return serverChecks(res), nil
}

// StartServerSetup prepara en el servidor un usuario dedicado sin
// contraseña ni sudo, con una sola conexión como administrador, y lo
// registra. La frase del espacio llega aquí (dos veces en la pantalla); la
// contraseña de sudo, solo si hace falta, con op:input secreto. Con
// req.Team prepara el usuario de ese grupo, o añade o quita un miembro: el
// usuario del grupo no tiene espacio personal, así que no lleva frase.
func (a *API) StartServerSetup(req ServerSetupReq, spacePassphrase string) (string, error) {
	r, err := setupRequest(req)
	if err != nil {
		return "", err
	}
	if r.Team != "" {
		spacePassphrase = ""
	} else if err := checkNewPhrase(spacePassphrase); err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		srv, _, err := a.hubWith(c, &opPhrases{space: spacePassphrase})
		if err != nil {
			return outcome{}, err
		}
		res, err := srv.Setup(ctx, r, c)
		if err != nil {
			return outcome{lines: hubFailure(err)}, err
		}
		return outcome{lines: present.ServerSetupResultWith(res, desktopOpts)}, nil
	}), nil
}

// setupRequest valida lo que se puede validar sin conectarse.
func setupRequest(req ServerSetupReq) (app.ServerSetupRequest, error) {
	r := app.ServerSetupRequest{Admin: strings.TrimSpace(req.Admin), User: req.User, Name: strings.TrimSpace(req.Name),
		Default: req.Default, Team: strings.TrimSpace(req.Team), Member: strings.TrimSpace(req.Member),
		MemberKey: strings.TrimSpace(req.MemberKey), RemoveMember: strings.TrimSpace(req.RemoveMember)}
	if r.Admin == "" {
		return r, errors.New("escribe el administrador del servidor (usuario@equipo)")
	}
	if r.Team == "" {
		return r, nil
	}
	if err := domain.ValidTeamName(r.Team); err != nil {
		return r, userError(err)
	}
	return r, nil
}

// StartServerUse registra un usuario que ya existe en el servidor (dedicado
// o uno normal) y crea o abre su espacio personal, como `server add`: sin
// administrador y sin tocar nada allí más que la carpeta del almacén.
func (a *API) StartServerUse(req ServerUseReq, spacePassphrase string) (string, error) {
	srv := domain.Server{Name: strings.TrimSpace(req.Name), Target: strings.TrimSpace(req.Target),
		Identity: strings.TrimSpace(req.Identity)}
	if strings.HasSuffix(srv.Identity, ".pub") {
		return "", errors.New("elige la llave privada: el archivo sin «.pub»")
	}
	if err := srv.Validate(); err != nil {
		return "", userError(err)
	}
	if err := checkNewPhrase(spacePassphrase); err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		s, _, err := a.hubWith(c, &opPhrases{space: spacePassphrase})
		if err != nil {
			return outcome{}, err
		}
		res, err := s.Add(ctx, app.ServerAddRequest{Server: srv, OpenPersonal: true}, c)
		if err != nil {
			return outcome{lines: hubFailure(err)}, err
		}
		return outcome{lines: present.ServerAddResult(res)}, nil
	}), nil
}

// StartServerRemove olvida el servidor en este equipo; con purge borra antes
// su almacén (confirmación de peligro: afecta a todos tus equipos).
func (a *API) StartServerRemove(name string, purge bool) (string, error) {
	if name == "" {
		return "", errors.New("elige el servidor que quieres quitar")
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Servers.Remove(ctx, name, purge, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ServerRemoveResult(res)}, nil
	}), nil
}

// StartServerCheck revisa el servidor y, si los permisos del almacén están
// abiertos, ofrece corregirlos (op:review con la revisión y op:confirm).
func (a *API) StartServerCheck(name string) (string, error) {
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Servers.Check(ctx, name, c)
		if res != nil {
			return outcome{lines: present.ServerChecks(res)}, err
		}
		return outcome{}, err
	}), nil
}

// hubWith son Servers y Hub con las frases de una sola operación; la de
// sudo se pide con op:input (la operación es su TokenFlowUI).
func (a *API) hubWith(c app.Confirmer, p *opPhrases) (ServersService, HubService, error) {
	if ui, ok := c.(app.TokenFlowUI); ok {
		p.input = ui.Input
	}
	s, h, err := a.d.Server.With(p)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", app.ErrMisconfig, err)
	}
	return s, h, nil
}

// checkNewPhrase: una frase del espacio o de entrega sigue la regla de las
// frases nuevas del servidor (secret.CheckNewPassphrase; si el espacio ya
// existe, la suya también la cumplía) y cabe en una línea.
func checkNewPhrase(p string) error {
	if err := checkPhraseLine(p); err != nil {
		return err
	}
	return secret.CheckNewPassphrase(strings.TrimSpace(p))
}

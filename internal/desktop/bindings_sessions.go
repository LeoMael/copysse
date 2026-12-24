package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Servidor → Sesiones y Estado, leer una conversación guardada, borrar una
// entrega de cuenta y el nombre de este equipo (docs/DISENO_v0.4.0.md §5, §7).

// ServerSessions es lo que hay abierto en el servidor ("" = el de por
// defecto); con all, también las conversaciones cerradas. Solo lee.
func (a *API) ServerSessions(server string, all bool) (ServerSessions, error) {
	res, err := a.d.Manage.Sessions.List(a.base, app.ServerSessionsRequest{Server: strings.TrimSpace(server), All: all})
	if err != nil {
		return ServerSessions{}, userError(err)
	}
	return sessionsOf(res), nil
}

// ServerSessionAttach es la orden para entrar en un traspaso, para copiar.
func (a *API) ServerSessionAttach(server, id string) (AttachCommand, error) {
	h, err := a.d.Manage.Sessions.Attach(a.base, strings.TrimSpace(server), id)
	if err != nil {
		return AttachCommand{}, userError(err)
	}
	line, argv := attachOf(h.Attach)
	return AttachCommand{Command: line, Argv: argv}, nil
}

// StartServerSessionStop para un traspaso, una conversación abierta o un
// proceso del servidor: handoff_stop (normal) si lo pasó este equipo y, si
// no, la de peligro server_stop, con ConfirmEvent.Stop.
func (a *API) StartServerSessionStop(server, id string) (string, error) {
	if id == "" {
		return "", errors.New("elige qué quieres parar")
	}
	req := app.ServerStopRequest{Server: strings.TrimSpace(server), ID: id}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Sessions.Stop(ctx, req, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ServerStopResult(res)}, nil
	}), nil
}

// StartServerSessionRemove manda una conversación del servidor a la papelera
// de allí, con la confirmación normal server_session_rm.
func (a *API) StartServerSessionRemove(server, id string) (string, error) {
	if id == "" {
		return "", errors.New("elige la conversación")
	}
	req := app.ServerSessionRmRequest{Server: strings.TrimSpace(server), ID: id}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Sessions.Remove(ctx, req, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ServerSessionRmResult(res)}, nil
	}), nil
}

// ServerStatus revisa el servidor con una conexión y sin cambiar nada. Que
// una comprobación falle no es un error (OK false).
func (a *API) ServerStatus(server string) (ServerStatus, error) {
	res, err := a.d.Server.Servers.Check(a.base, strings.TrimSpace(server), nil)
	var cf *app.CheckFailed
	switch {
	case err != nil && !errors.As(err, &cf):
		return ServerStatus{}, userError(err)
	case res != nil:
		return statusOf(res.Server, res.Status, res.Checks), nil
	}
	return statusOf(domain.Server{Name: server}, cf.Status, cf.Checks), nil
}

// StartCopysseUpdate sube al servidor el copysse de aquí si allí falta, es
// más antiguo o no se puede saber (lo que dice ServerStatus): no hace falta
// que la comprobación falle. Confirmación normal install_copysse; uno que dice
// ser igual o más nuevo y no se comporta como tal (le faltan correcciones de
// seguridad) se cambia con la de peligro reinstall_copysse.
func (a *API) StartCopysseUpdate(server string) (string, error) { return a.StartInstallCopysse(server) }

// StartDeliveryRemove borra del servidor una entrega de cuenta, con la
// confirmación normal server_account_rm. La cuenta de cada equipo no se toca.
func (a *API) StartDeliveryRemove(server, id string) (string, error) {
	if id == "" {
		return "", errors.New("elige la entrega")
	}
	req := app.AccountRemoveRequest{Server: strings.TrimSpace(server), ID: id}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Hub.RemoveDelivery(ctx, req, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.AccountRemoveResult(res)}, nil
	}), nil
}

// ServerChatShow es una página de una conversación guardada en el servidor:
// se baja y se descifra en una carpeta temporal que se borra siempre.
func (a *API) ServerChatShow(req ServerChatReq) (ServerChatTranscript, error) {
	if req.Server == "" || req.ID == "" {
		return ServerChatTranscript{}, errors.New("elige la conversación")
	}
	ref := domain.ChatKey(domain.ToolID(req.Tool), req.ID)
	if req.Rev > 0 {
		ref = fmt.Sprintf("%s@%d", ref, req.Rev)
	}
	res, err := a.d.Server.Content.ShowChat(a.base, app.ServerChatShowRequest{Server: req.Server, Team: req.Team, Space: req.Space, Ref: ref,
		Page: app.TranscriptPage{From: req.From, Limit: req.Limit}})
	if err != nil {
		return ServerChatTranscript{}, userError(teamHubError(err, req.Team))
	}
	return ServerChatTranscript{Chat: storedOf(res.Chat), Version: versionOf(res.Version), Page: pageOf(res.Page)}, nil
}

// DeviceShow es el nombre fijo con el que este equipo se declara en lo que
// sube.
func (a *API) DeviceShow() (DeviceInfo, error) {
	d, err := a.d.Manage.Devices.Show(a.base)
	if err != nil {
		return DeviceInfo{}, userError(err)
	}
	return deviceOf(d), nil
}

// StartDeviceRename cambia ese nombre desde ahora; el de antes queda como
// alias y lo ya subido no cambia. No pregunta nada.
func (a *API) StartDeviceRename(name string) (string, error) {
	name = strings.TrimSpace(name)
	if err := domain.ValidDeviceName(name); err != nil {
		return "", userError(err)
	}
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Devices.Rename(ctx, name)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.DeviceLines(res.Device, res.Previous)}, nil
	}), nil
}

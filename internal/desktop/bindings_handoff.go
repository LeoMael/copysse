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

// Pasar el trabajo al servidor (DESKTOP_BRIDGE.md, "Ampliación: servidor
// propio, fase 3"): la vista previa con la comprobación (handoff
// --dry-run), pasarlo (handoff), mirar cómo va (handoff status), traerlo
// de vuelta (handoff back) y subir copysse al servidor (server check
// --install-copysse). Las confirmaciones de peligro (mandar la llave, los
// archivos ignorados, reemplazar un traspaso; al volver, dejar la llave allí
// y la memoria nueva) son op:confirm con danger, nunca --accept.

// HandoffPreview revisa el servidor y dice qué haría StartHandoff con la
// misma petición, sin pasar nada ni preguntar nada. Una comprobación que
// falla no es un error: Ready es false y las comprobaciones dicen qué
// falta. Sí lo es no poder conectar o una petición imposible (la
// conversación abierta aquí, fuera del proyecto…).
func (a *API) HandoffPreview(req HandoffReq) (HandoffPlan, error) {
	r, err := handoffRequest(req)
	if err != nil {
		return HandoffPlan{}, err
	}
	r.DryRun = true
	res, err := a.d.Server.Handoff.Start(a.base, r, noQuestions{})
	var cf *app.CheckFailed
	switch {
	case errors.As(err, &cf):
		return failedPlan(cf), nil
	case err != nil:
		return HandoffPlan{}, userError(handoffError(err))
	}
	return planOf(res.Preview), nil
}

// StartHandoff pasa el trabajo al servidor: revisa, enseña el plan
// (op:review) y pregunta (handoff y, si el usuario del servidor no es
// dedicado, handoff_shared_user, normales; handoff_token, with_file y
// replace de peligro).
// op:done.handoff trae la orden para ver el agente.
func (a *API) StartHandoff(req HandoffReq) (string, error) {
	r, err := handoffRequest(req)
	if err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Handoff.Start(ctx, r, c)
		if err != nil {
			return outcome{lines: handoffFailure(err)}, handoffError(err)
		}
		return outcome{lines: present.HandoffResultWith(res, desktopOpts), handoff: startedOf(res)}, nil
	}), nil
}

// StartServerRun usa en el servidor una conversación guardada en él: como
// StartHandoff, con la confirmación server_run. passphrase es la de algo suelto
// ("" si no lleva).
func (a *API) StartServerRun(req ServerRunReq, passphrase string) (string, error) {
	r, err := serverRunRequest(req)
	if err != nil {
		return "", err
	}
	if err := checkPhraseLine(passphrase); err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		s, err := a.d.Server.RunsWith(&opPhrases{loose: passphrase})
		if err != nil {
			return outcome{}, fmt.Errorf("%w: %v", app.ErrMisconfig, err)
		}
		res, err := s.Run(ctx, r, c)
		if err != nil {
			return outcome{lines: handoffFailure(err)}, handoffError(err)
		}
		return outcome{lines: present.HandoffResultWith(res, desktopOpts), handoff: startedOf(res)}, nil
	}), nil
}

func serverRunRequest(req ServerRunReq) (app.ServerRunRequest, error) {
	r := app.ServerRunRequest{Server: strings.TrimSpace(req.Server), Space: strings.TrimSpace(req.Space), Ref: strings.TrimSpace(req.Chat),
		Local: target("", req.Account), ProjectDir: strings.TrimSpace(req.Project), NoProject: req.NoProject,
		RemoteAccount: strings.TrimSpace(req.RemoteAccount), Auth: req.Auth, Replace: req.Replace}
	switch {
	case r.Ref == "":
		return r, errors.New("elige qué conversación usar en el servidor")
	case r.NoProject:
		r.ProjectDir = ""
	case r.ProjectDir == "":
		return r, errors.New("elige la carpeta del proyecto o úsala sin proyecto")
	}
	return r, checkHandoffAuth(r.Auth)
}

func checkHandoffAuth(auth string) error {
	switch auth {
	case "", "auto", domain.HandoffAuthNone, domain.HandoffAuthLogin, domain.HandoffAuthToken:
		return nil
	}
	return errors.New("elige cómo entra tu cuenta en el servidor: automático, tu llave de acceso o iniciar sesión allí")
}

// HandoffStatus son los traspasos de este equipo con lo que dice cada
// servidor (una llamada ssh por servidor). Si un servidor no responde, sus
// traspasos llegan igual, con Error.
func (a *API) HandoffStatus() ([]HandoffEntry, error) {
	ls, err := a.d.Server.Handoff.Status(a.base, app.HandoffStatusRequest{All: true})
	if err != nil {
		return nil, userError(err)
	}
	now := a.d.Clock()
	out := make([]HandoffEntry, 0, len(ls))
	for _, l := range ls {
		out = append(out, entryOf(l, now))
	}
	return out, nil
}

// StartHandoffBack trae el trabajo de vuelta: enseña el plan (op:review) y
// pregunta (handoff_back, normal; keep_auth de peligro). Si la memoria del
// proyecto trae algo nuevo, lo pregunta aparte (memory, de peligro, con
// sus detalles en op:confirm.memory): «No» trae todo lo demás sin ella.
// Con conflictos termina igual en op:done (lo del servidor ya está aquí) y
// op:done.back los lista.
func (a *API) StartHandoffBack(req HandoffBackReq) (string, error) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return "", errors.New("elige el trabajo que quieres traer de vuelta")
	}
	if err := domain.ValidHandoffID(id); err != nil {
		return "", userError(err)
	}
	r := app.HandoffBackRequest{Server: strings.TrimSpace(req.Server), ID: id, Stop: req.Stop, KeepRemote: req.KeepRemote,
		KeepAuth: req.KeepAuth}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Handoff.Back(ctx, r, c)
		var hc *app.HandoffConflicts
		if errors.As(err, &hc) {
			res, err = hc.Result, nil
		}
		if err != nil {
			return outcome{}, backError(err, req.Stop)
		}
		return outcome{lines: present.HandoffBackResultWith(res, desktopOpts), back: returnOf(res)}, nil
	}), nil
}

// StartInstallCopysse sube al servidor el copysse que va junto a la app si
// allí falta, es más antiguo o no se puede saber (server check
// --install-copysse), con la confirmación normal install_copysse (o la de
// peligro reinstall_copysse: StartCopysseUpdate). Si ya estaba al día, no sube
// nada.
func (a *API) StartInstallCopysse(server string) (string, error) {
	name := strings.TrimSpace(server)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		where, err := a.d.Server.Servers.InstallCopysse(ctx, name, c)
		if err != nil {
			return outcome{}, err
		}
		if where == "" {
			return outcome{lines: present.Lines{{Kind: present.KindOK, Text: "✓ copysse ya está al día en el servidor."}}}, nil
		}
		return outcome{lines: present.ServerChecks(&app.ServerCheckResult{Installed: where})}, nil
	}), nil
}

// handoffRequest valida lo que se puede validar sin conectarse.
func handoffRequest(req HandoffReq) (app.HandoffRequest, error) {
	r := app.HandoffRequest{Server: strings.TrimSpace(req.Server), ID: strings.TrimSpace(req.Chat),
		ProjectDir: strings.TrimSpace(req.Project), Local: target(req.Tool, req.Account),
		RemoteAccount: strings.TrimSpace(req.RemoteAccount), Auth: req.Auth, Snapshot: req.Snapshot, History: req.History,
		Files: append([]string(nil), req.Files...), Replace: req.Replace}
	if r.ProjectDir == "" {
		return r, errors.New("elige la carpeta del proyecto")
	}
	if err := checkHandoffAuth(r.Auth); err != nil {
		return r, err
	}
	switch r.Snapshot {
	case "", domain.SnapshotGit, domain.SnapshotRsync:
	default:
		return r, errors.New("elige qué foto del proyecto se lleva: con git o el árbol entero")
	}
	return r, nil
}

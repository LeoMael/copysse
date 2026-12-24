package desktop

import (
	"context"
	"errors"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Servidor → Conversaciones y entregas de cuenta (DESKTOP_BRIDGE.md,
// "Ampliación: servidor propio"). Sin carpeta actual, la app mira todos los
// proyectos: el destino de una conversación nueva sale de su paquete y se
// confirma, como al traer un archivo. Con req.Team, en lugar del espacio
// personal, el del grupo (en su servidor de grupo).

// HubList compara el espacio (personal o del grupo) con este equipo sin
// bajar nada.
func (a *API) HubList(req PullReq) (HubList, error) {
	res, err := a.d.Server.Hub.List(a.base, pullRequest(req))
	if err != nil {
		return HubList{}, userError(teamHubError(err, req.Team))
	}
	return hubListOf(res), nil
}

// Deliveries es el registro de entregas de cuenta de un workspace ("" = el
// último usado).
func (a *API) Deliveries(server, space string) ([]Delivery, error) {
	list, err := a.d.Server.Hub.Deliveries(a.base, app.HubTarget{Server: server, Workspace: space})
	if err != nil {
		return nil, userError(err)
	}
	return deliveriesOf(list), nil
}

// StartPush sube, cifradas, las conversaciones req.IDs (vacío = todas las
// que cambiaron aquí). Si el servidor también avanzó, lo de aquí se guarda
// como copia aparte: nunca se pisa nada. A un grupo, el motor pregunta
// además team_new (las que van por primera vez sin elegirlas por su id) y
// team_memory (con withMemory), las dos de peligro.
func (a *API) StartPush(req PushReq) (string, error) {
	r := pushRequest(req)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Hub.Push(ctx, r, c)
		if err != nil {
			return outcome{}, teamHubError(err, req.Team)
		}
		return outcome{lines: present.PushResult(res)}, nil
	}), nil
}

// StartPull trae las conversaciones req.IDs (vacío = todas las nuevas en el
// servidor) y da el comando para continuar cada una (op:done.resume). De
// una de otra persona del grupo, el comando es el de rama y
// op:done.resumeFork dice de quién es.
func (a *API) StartPull(req PullReq) (string, error) {
	r := pullRequest(req)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Hub.Pull(ctx, r, c)
		if err != nil {
			return outcome{}, teamHubError(err, req.Team)
		}
		return a.pullOutcome(res), nil
	}), nil
}

// StartAccountPush deja la sesión de una cuenta en un workspace,
// cifrada dos veces: con la llave del espacio y con la frase de entrega,
// que llega aquí y nunca se guarda. Caduca y, sin keep, sirve una sola vez.
// Con req.NoPassphrase (apagado por defecto) va solo con la llave del espacio:
// dos confirmaciones de peligro más (no_delivery_passphrase y, con keep,
// keep_no_passphrase), y la frase tiene que llegar vacía.
func (a *API) StartAccountPush(req AccountPushReq, deliveryPassphrase string) (string, error) {
	r, err := accountPushRequest(req)
	if err != nil {
		return "", err
	}
	if err := checkDeliveryPhrase(req.NoPassphrase, deliveryPassphrase); err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		_, hub, err := a.hubWith(c, &opPhrases{delivery: deliveryPassphrase})
		if err != nil {
			return outcome{}, err
		}
		res, err := hub.PushAccount(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.AccountPushResult(res))}, nil
	}), nil
}

// accountPushRequest valida lo que se puede sin conectarse.
func accountPushRequest(req AccountPushReq) (app.AccountPushRequest, error) {
	m := domain.AuthMode(req.Mode)
	if m != domain.AuthToken && m != domain.AuthCreds {
		return app.AccountPushRequest{}, errors.New("elige el modo: token o creds")
	}
	ttl := time.Duration(req.TTLHours) * time.Hour
	if req.TTLHours == 0 {
		ttl = domain.DefaultDeliveryTTL
	}
	if err := domain.ValidDeliveryTTL(ttl); err != nil {
		return app.AccountPushRequest{}, errors.New("la caducidad debe estar entre 1 hora y 7 días")
	}
	return app.AccountPushRequest{Hub: app.HubTarget{Server: req.Server, Workspace: req.Space}, Local: target(req.Tool, req.Account),
		Mode: m, TTL: ttl, Keep: req.Keep, NoPassphrase: req.NoPassphrase}, nil
}

// StartAccountPull instala una entrega de cuenta con su frase de entrega.
// Una frase incorrecta no revela nada y la entrega vuelve a su sitio. Con
// req.NoPassphrase, una entrega sin frase, que se nombra por su id: pide además
// la confirmación de peligro unverified_delivery. Si la entrega no es lo que
// dice req, es un error y no se instala.
func (a *API) StartAccountPull(req AccountPullReq, deliveryPassphrase string) (string, error) {
	if err := checkPullPhrase(req.NoPassphrase, deliveryPassphrase); err != nil {
		return "", err
	}
	r := app.AccountPullRequest{Hub: app.HubTarget{Server: req.Server, Workspace: req.Space}, Local: target(req.Tool, req.Account),
		Delivery: req.Delivery, NoPassphrase: req.NoPassphrase}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		_, hub, err := a.hubWith(c, &opPhrases{delivery: deliveryPassphrase})
		if err != nil {
			return outcome{}, err
		}
		res, err := hub.PullAccount(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		// La instalación con las pistas de la app; lo de la entrega (borrada
		// o no), como en la terminal.
		ls := present.AuthInstallResultWith(res.Install, desktopOpts)
		ls = append(ls, deskLines(present.AccountPullResult(&app.AccountPullResult{Delivery: res.Delivery}))...)
		return outcome{lines: ls}, nil
	}), nil
}

// checkDeliveryPhrase: una frase nueva, o ninguna si se pidió sin ella (con
// las dos cosas no se sabría qué se quería).
func checkDeliveryPhrase(none bool, phrase string) error {
	switch {
	case !none:
		return checkNewPhrase(phrase)
	case phrase != "":
		return errors.New("hay una frase de entrega escrita y se pidió sin frase: elige una de las dos cosas")
	}
	return nil
}

// checkPullPhrase: la frase de la entrega, o ninguna si se pidió sin ella.
func checkPullPhrase(none bool, phrase string) error {
	switch {
	case none && phrase != "":
		return errors.New("hay una frase de entrega escrita y se pidió una entrega sin frase: elige una de las dos cosas")
	case !none && phrase == "":
		return errors.New("escribe la frase de entrega")
	}
	return checkPhraseLine(phrase)
}

func pullRequest(req PullReq) app.PullRequest {
	return app.PullRequest{Hub: app.HubTarget{Server: req.Server, Space: req.Team, Workspace: req.Space}, Local: target(req.Tool, req.Account),
		IDs: append([]string(nil), req.IDs...), All: len(req.IDs) == 0, Cwd: req.Cwd}
}

func pushRequest(req PushReq) app.PushRequest {
	return app.PushRequest{Hub: app.HubTarget{Server: req.Server, Space: req.Team, Workspace: req.Space}, Local: target(req.Tool, req.Account),
		IDs: append([]string(nil), req.IDs...), All: len(req.IDs) == 0, WithMemory: req.WithMemory}
}

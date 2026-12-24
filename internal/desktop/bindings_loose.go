package desktop

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Lo suelto: cosas subidas fuera de un workspace, con su frase o sin cifrar.

// LooseList es lo que hay suelto en el servidor, lo más nuevo primero.
func (a *API) LooseList(server string) ([]LooseItem, error) {
	r, err := a.d.Server.Loose.List(a.base, server)
	if err != nil {
		return nil, userError(err)
	}
	return looseItemsOf(r.Items), nil
}

// loosePusher sube lo que pide una LoosePushReq.
type loosePusher func(context.Context, LooseService, app.Confirmer) (*app.LoosePushResult, error)

// StartLoosePush sube conversaciones, skills o una cuenta, sueltas: con una
// frase o, salvo una cuenta, sin cifrar (de peligro: loose_plain).
func (a *API) StartLoosePush(req LoosePushReq, passphrase string) (string, error) {
	if !domain.ValidLooseLabel(req.Label) {
		return "", fmt.Errorf("el nombre tiene que ser una línea corta (%d letras como mucho)", domain.MaxLooseLabel)
	}
	if req.Plain && passphrase != "" {
		return "", errors.New("hay una frase escrita y se pidió sin cifrar: elige una de las dos cosas")
	}
	if !req.Plain {
		if err := checkNewPhrase(passphrase); err != nil {
			return "", err
		}
	}
	push, err := loosePushOf(req)
	if err != nil {
		return "", err
	}
	return a.startLoose(passphrase, func(ctx context.Context, l LooseService, c app.Confirmer) (outcome, error) {
		res, err := push(ctx, l, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.LoosePush(res))}, nil
	}), nil
}

func loosePushOf(req LoosePushReq) (loosePusher, error) {
	switch req.Kind {
	case domain.LooseChat:
		if len(req.IDs) == 0 {
			return nil, errors.New("elige al menos una conversación")
		}
		r := app.LoosePushRequest{Server: req.Server, Local: target(req.Tool, req.Account), IDs: append([]string(nil), req.IDs...),
			WithMemory: req.WithMemory, Plain: req.Plain, Label: req.Label}
		return func(ctx context.Context, l LooseService, c app.Confirmer) (*app.LoosePushResult, error) {
			return l.Push(ctx, r, c)
		}, nil
	case domain.LooseSkill:
		from, sel, err := extSource(req.Refs)
		if err != nil {
			return nil, err
		}
		r := app.LooseExtRequest{ExtPushRequest: app.ExtPushRequest{Hub: extHub(req.Server, ""), From: from, Select: sel,
			WithSecrets: req.WithSecrets}, Plain: req.Plain, Label: req.Label}
		return func(ctx context.Context, l LooseService, c app.Confirmer) (*app.LoosePushResult, error) {
			return l.PushExts(ctx, r, c)
		}, nil
	case domain.LooseAccount:
		if req.Plain {
			return nil, errors.New("una cuenta nunca se guarda sin cifrar: escribe una frase de entrega")
		}
		r, err := accountPushRequest(AccountPushReq{Server: req.Server, Tool: req.Tool, Account: req.Account, Mode: req.Mode,
			TTLHours: req.TTLHours, Keep: req.Keep})
		if err != nil {
			return nil, err
		}
		return func(ctx context.Context, l LooseService, c app.Confirmer) (*app.LoosePushResult, error) {
			return l.PushAccount(ctx, r, req.Label, c)
		}, nil
	}
	return nil, errors.New("elige qué subir")
}

// StartLoosePull baja algo suelto, lo abre con su frase y lo instala.
func (a *API) StartLoosePull(req LoosePullReq, passphrase string) (string, error) {
	if !domain.ValidLooseID(req.ID) {
		return "", errors.New("elige qué traer")
	}
	if err := checkPhraseLine(passphrase); err != nil {
		return "", err
	}
	r := app.LoosePullRequest{Server: req.Server, ID: req.ID, Local: target(req.Tool, req.Account), Cwd: req.Cwd, Replace: req.Replace,
		AllowPlugin: req.AllowPlugin}
	return a.startLoose(passphrase, func(ctx context.Context, l LooseService, c app.Confirmer) (outcome, error) {
		res, err := l.Pull(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return a.loosePullOutcome(res), nil
	}), nil
}

// StartLooseRemove las borra del servidor (de peligro: loose_rm).
func (a *API) StartLooseRemove(server string, ids []string) (string, error) {
	if len(ids) == 0 {
		return "", errors.New("elige qué borrar")
	}
	r := app.LooseRemoveRequest{Server: server, IDs: append([]string(nil), ids...)}
	return a.startLoose("", func(ctx context.Context, l LooseService, c app.Confirmer) (outcome, error) {
		res, err := l.Remove(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.LooseRemove(res))}, nil
	}), nil
}

func (a *API) startLoose(passphrase string, run func(context.Context, LooseService, app.Confirmer) (outcome, error)) string {
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		// La de una cuenta es su frase de entrega.
		l, err := a.d.Server.LooseWith(&opPhrases{loose: passphrase, delivery: passphrase})
		if err != nil {
			return outcome{}, fmt.Errorf("%w: %v", app.ErrMisconfig, err)
		}
		return run(ctx, l, c)
	})
}

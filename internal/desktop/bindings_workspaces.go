package desktop

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Servidor → Workspaces (docs/DISENO_v0.5.0.md).

// Workspaces son los del servidor; con items, cuenta lo de dentro de los que
// se pueden leer aquí.
func (a *API) Workspaces(server string, items bool) (WorkspaceList, error) {
	r, err := a.d.Server.Workspaces.List(a.base, app.WorkspaceListRequest{Server: server, Items: items})
	if err != nil {
		return WorkspaceList{}, userError(err)
	}
	return workspaceListOf(r), nil
}

// StartWorkspaceNew crea un workspace: con frase o sin cifrar (op:confirm de
// peligro plain_space).
func (a *API) StartWorkspaceNew(server, name string, encrypted bool, passphrase string) (string, error) {
	if err := domain.ValidWorkspaceName(name); err != nil {
		return "", userError(err)
	}
	if encrypted {
		if err := checkNewPhrase(passphrase); err != nil {
			return "", err
		}
	} else if passphrase != "" {
		return "", errors.New("un workspace sin cifrar no lleva frase")
	}
	req := app.WorkspaceNewRequest{Server: server, Name: name, Encrypted: encrypted}
	return a.startWorkspace(&opPhrases{space: passphrase}, func(ctx context.Context, w WorkspacesService, c app.Confirmer) (present.Lines, error) {
		res, err := w.New(ctx, req, c)
		if err != nil {
			return nil, err
		}
		return present.WorkspaceNew(res), nil
	}), nil
}

// StartWorkspaceOpen lo abre en este equipo con su frase ("" si no lleva o ya
// está abierto).
func (a *API) StartWorkspaceOpen(server, name, passphrase string) (string, error) {
	if name == "" {
		return "", errNoWorkspace
	}
	if err := checkPhraseLine(passphrase); err != nil {
		return "", err
	}
	return a.startWorkspace(&opPhrases{space: passphrase}, func(ctx context.Context, w WorkspacesService, _ app.Confirmer) (present.Lines, error) {
		res, err := w.Open(ctx, app.WorkspaceOpenRequest{Server: server, Name: name})
		if err != nil {
			return nil, err
		}
		return present.WorkspaceOpen(res), nil
	}), nil
}

// StartWorkspaceRemove lo borra entero del servidor (de peligro: space_rm).
func (a *API) StartWorkspaceRemove(server, name string) (string, error) {
	if name == "" {
		return "", errNoWorkspace
	}
	return a.startWorkspace(&opPhrases{}, func(ctx context.Context, w WorkspacesService, c app.Confirmer) (present.Lines, error) {
		res, err := w.Remove(ctx, app.WorkspaceRemoveRequest{Server: server, Name: name}, c)
		if err != nil {
			return nil, err
		}
		return present.WorkspaceRemove(res), nil
	}), nil
}

var errNoWorkspace = errors.New("elige el workspace")

// startWorkspace lanza run con las frases de esta operación.
func (a *API) startWorkspace(p *opPhrases, run func(context.Context, WorkspacesService, app.Confirmer) (present.Lines, error)) string {
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		w, err := a.d.Server.WorkspacesWith(p)
		if err != nil {
			return outcome{}, fmt.Errorf("%w: %v", app.ErrMisconfig, err)
		}
		ls, err := run(ctx, w, c)
		return outcome{lines: deskLines(ls)}, err
	})
}

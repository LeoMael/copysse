package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
)

// Códigos que hacen de frase de un workspace: el de emparejar otro equipo, que
// llega una vez a la pantalla (op:done.secretCode), y el de recuperación, que
// solo va al archivo que elige el usuario y no cruza el puente.

// StartWorkspacePair da un código para abrir name en otro equipo.
func (a *API) StartWorkspacePair(server, name string) (string, error) {
	if name == "" {
		return "", errNoWorkspace
	}
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		res, err := a.d.Server.Workspaces.Pair(ctx, app.WorkspacePairRequest{Server: server, Name: name})
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.WorkspacePair(res, "", desktopOpts), secretCode: res.Code}, nil
	}), nil
}

// StartWorkspaceOpenCode abre name con el código que dio otro equipo.
func (a *API) StartWorkspaceOpenCode(server, name, code string) (string, error) {
	if name == "" {
		return "", errNoWorkspace
	}
	if _, ok := domain.ParsePairCode(code); !ok {
		return "", errors.New("eso no es un código de otro equipo: son 12 letras y números, como XXXX-XXXX-XXXX")
	}
	return a.startWorkspace(&opPhrases{pair: code}, func(ctx context.Context, w WorkspacesService, _ app.Confirmer) (present.Lines, error) {
		res, err := w.Open(ctx, app.WorkspaceOpenRequest{Server: server, Name: name, Code: true})
		if err != nil {
			return nil, err
		}
		return present.WorkspaceOpen(res), nil
	}), nil
}

// StartWorkspaceNewRecovery crea un workspace con frase generada: el código de
// recuperación se guarda en path (nuevo, 0600) antes de crearlo.
func (a *API) StartWorkspaceNewRecovery(server, name, path string) (string, error) {
	if err := domain.ValidWorkspaceName(name); err != nil {
		return "", userError(err)
	}
	if path == "" {
		return "", errors.New("elige dónde guardar el código de recuperación")
	}
	if _, err := os.Lstat(path); err == nil {
		return "", fmt.Errorf("%s ya existe: elige otro nombre", san(path))
	}
	req := app.WorkspaceNewRequest{Server: server, Name: name, Encrypted: true,
		Recovery: func(code string) error { return secret.WriteNew(path, []byte(code+"\n")) }}
	return a.startWorkspace(&opPhrases{}, func(ctx context.Context, w WorkspacesService, c app.Confirmer) (present.Lines, error) {
		res, err := w.New(ctx, req, c)
		if err != nil {
			return nil, err
		}
		return present.WorkspaceNewRecovery(res, "", path), nil
	}), nil
}

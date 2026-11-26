package desktop

import (
	"context"
	"errors"

	"copysse/internal/app"
	"copysse/internal/present"
)

// StartTeamMembers lista las llaves de un grupo (server setup --team G
// --list-members) con una conexión como administrador y sin cambiar nada:
// sin confirmación, y la contraseña de sudo, si hace falta, por op:input.
// op:done trae las líneas de present.TeamMembers y, en memberKeys, los
// nombres de las llaves (los que se usan para quitar a alguien).
func (a *API) StartTeamMembers(req ServerSetupReq) (string, error) {
	r, err := setupRequest(ServerSetupReq{Admin: req.Admin, Name: req.Name, Team: req.Team})
	if err != nil {
		return "", err
	}
	if r.Team == "" {
		return "", errors.New("elige el grupo")
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		srv, _, err := a.hubWith(c, &opPhrases{})
		if err != nil {
			return outcome{}, err
		}
		res, err := srv.ListTeamMembers(ctx, r)
		if err != nil {
			return outcome{lines: hubFailure(err)}, err
		}
		return outcome{lines: present.TeamMembers(res), memberKeys: res.Keys.Members}, nil
	}), nil
}

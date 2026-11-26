package hub

import (
	"context"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.TeamKeyLister = Client{}

// ListTeamKeys lista las llaves del usuario de un grupo con UNA conexión
// como administrador: `setup team … ls`. Root solo comprueba la cuenta (no
// la crea ni la cambia) y authorized_keys lo lee el propio usuario con
// setup_team.sh, sin seguir enlaces; root solo deja pasar las líneas con su
// forma (member=, others=, keys2= y max_store=). La contraseña de sudo, como
// en Provision, solo por la entrada estándar.
func (c Client) ListTeamKeys(ctx context.Context, admin domain.Server, req app.ProvisionRequest, pass string) (*app.TeamKeys, error) {
	argv, err := listKeysArgv(req)
	if err != nil {
		return nil, err
	}
	var in []byte
	if req.Sudo == app.SudoPassword {
		in = []byte(pass + "\n")
		defer clear(in)
	}
	out, err := c.run(ctx, admin, argv, in)
	if err != nil {
		return nil, provisionError(err)
	}
	return parseTeamKeys(out), nil
}

// listKeysArgv es `setup team USUARIO ALMACÉN 0 SCRIPT GRUPO "" ls keep ""`.
func listKeysArgv(req app.ProvisionRequest) ([]string, error) {
	pre, err := sudoPrefix(req.Sudo)
	if err != nil {
		return nil, err
	}
	if err := checkTeamUser(req); err != nil {
		return nil, err
	}
	return append(pre, "sh", "-c", setupScript, "setup", "team", req.User, req.HubDir, "0", teamUserScript(),
		req.Team, "", "ls", "keep", ""), nil
}

func parseTeamKeys(out string) *app.TeamKeys {
	k := &app.TeamKeys{Members: []string{}, MaxStore: -1}
	for _, line := range strings.Split(out, "\n") {
		name, v, _ := strings.Cut(line, "=")
		switch name {
		case "member":
			if domain.ValidKeyLabel(v) == nil {
				k.Members = append(k.Members, v)
			}
		case "others":
			k.Others, _ = strconv.Atoi(v)
		case "keys2":
			k.Keys2 = v == "1"
		case "max_store":
			k.MaxStore = parseMaxStore(v)
		}
	}
	return k
}

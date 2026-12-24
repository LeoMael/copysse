package hub

import (
	_ "embed" // gate.sh, setup_team.sh
	"errors"
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// gateScript es la puerta de un grupo: la orden forzada de la llave de cada
// miembro (docs/SERVIDOR.md §14). Solo deja pasar las órdenes del almacén
// del grupo y ejecuta el hub.sh instalado junto a ella.
//
//go:embed gate.sh
var gateSource string

var gateScript = compact(gateSource)

var gateHubScript = gateHub(hubSource)

// setupTeamScript es lo que hace el usuario del grupo en su carpeta: la
// puerta, las llaves limitadas y el almacén (root nunca escribe allí).
//
//go:embed setup_team.sh
var setupTeamSource string

var setupTeamScript = compact(setupTeamSource)

// GateDir es la carpeta de la puerta, relativa a la del usuario del grupo.
const GateDir = ".copysse-gate"

// gateEOF y hubEOF cierran los documentos en línea con los que el script del
// usuario del grupo recibe la puerta y hub.sh (ninguno puede tener esa línea).
const (
	gateEOF = "COPYSSE_GATE_EOF"
	hubEOF  = "COPYSSE_HUB_EOF"
)

// ForcedCommand es la orden forzada de las llaves del grupo: sshd la ejecuta
// desde la carpeta del usuario, con su shell (/bin/sh).
func ForcedCommand(team, hubDir string) string {
	return "/bin/sh " + GateDir + "/gate.sh " + team + " " + hubDir
}

// GateFiles son los archivos de la puerta, con su ruta relativa a la carpeta
// del usuario del grupo: lo que instala setup_team.sh.
func GateFiles() map[string]string {
	return map[string]string{GateDir + "/gate.sh": gateScript, GateDir + "/hub.sh": gateHubScript}
}

// teamUserScript es setup_team.sh con la puerta y hub.sh delante, como dos
// funciones que los escriben (documentos en línea sin expansión).
func teamUserScript() string {
	return heredocFunc("gate_file", gateEOF, gateScript) + heredocFunc("hub_file", hubEOF, gateHubScript) + setupTeamScript
}

func heredocFunc(name, eof, body string) string {
	return name + "() {\n\tcat <<'" + eof + "'\n" + strings.TrimSuffix(body, "\n") + "\n" + eof + "\n}\n"
}

// teamArgv es la preparación de un grupo como root: setup team USUARIO
// ALMACÉN 0 SCRIPT GRUPO MIEMBRO add|rm TOPE [LLAVE]. Nunca con --adopt.
func teamArgv(pre []string, req app.ProvisionRequest) ([]string, error) {
	if err := checkTeamUser(req); err != nil {
		return nil, err
	}
	if err := domain.ValidKeyLabel(req.Member); err != nil {
		return nil, err
	}
	if req.MaxStore < 0 {
		return nil, fmt.Errorf("%w: tope del almacén negativo", app.ErrMisconfig)
	}
	action, key := "add", req.PublicKey
	if req.Remove {
		action, key = "rm", ""
	} else if key == "" {
		return nil, errors.New("falta la llave pública del miembro")
	}
	return append(pre, "sh", "-c", setupScript, "setup", "team", req.User, req.HubDir, "0",
		teamUserScript(), req.Team, req.Member, action, maxStoreArg(req), key), nil
}

// checkTeamUser valida el grupo y su usuario (nunca una cuenta adoptada).
func checkTeamUser(req app.ProvisionRequest) error {
	if err := domain.ValidTeamName(req.Team); err != nil {
		return err
	}
	if req.User != domain.TeamUser(req.Team) {
		return fmt.Errorf("%w: el usuario de un grupo es %s", app.ErrMisconfig, domain.TeamUser(req.Team))
	}
	if req.Adopt {
		return fmt.Errorf("%w: un grupo nunca usa una cuenta adoptada", app.ErrUsage)
	}
	return nil
}

// maxStoreArg es el TOPE de setup.sh: set:BYTES con --max-store y, si no,
// default:BYTES (solo si el grupo aún no tiene tope).
func maxStoreArg(req app.ProvisionRequest) string {
	if req.MaxStoreSet {
		return "set:" + strconv.FormatInt(req.MaxStore, 10)
	}
	return "default:" + strconv.FormatInt(req.MaxStore, 10)
}

// teamCallArgv es una orden del almacén para el usuario de un grupo: solo
// «hub ORDEN ARGUMENTOS», sin script ni carpeta, porque la puerta ejecuta
// su propio hub.sh con su almacén. Todo tiene que pasar su filtro.
func teamCallArgv(op string, args []string) ([]string, error) {
	argv := append([]string{"hub", op}, args...)
	for _, a := range argv {
		if a == "" || strings.Trim(a, "abcdefghijklmnopqrstuvwxyz0123456789._-") != "" {
			return nil, fmt.Errorf("%w: argumento no válido para la puerta del grupo: %q", app.ErrMisconfig, a)
		}
	}
	return argv, nil
}

package hub

import (
	"bytes"
	"context"
	_ "embed" // setup.sh
	"errors"
	"fmt"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

//go:embed setup.sh
var setupSource string

var setupScript = compact(setupSource)

// setupUserScript es lo que hace el propio usuario dentro de su carpeta
// (setup.sh lo ejecuta con runuser, setpriv o su): root nunca escribe allí.
//
//go:embed setup_user.sh
var setupUserSource string

var setupUserScript = compact(setupUserSource)

var _ app.ServerProvisioner = Client{}

// sudoPrefix es lo que va delante de sh para hacerse root. Con contraseña,
// `sudo -S -p ”` la lee de la entrada estándar (que viene por ssh).
func sudoPrefix(mode string) ([]string, error) {
	switch mode {
	case app.SudoRoot:
		return nil, nil
	case app.SudoNoPasswd:
		return []string{"sudo", "-n"}, nil
	case app.SudoPassword:
		return []string{"sudo", "-S", "-p", ""}, nil
	}
	return nil, fmt.Errorf("%w: modo de sudo %q", app.ErrMisconfig, mode)
}

func provisionArgv(req app.ProvisionRequest) ([]string, error) {
	pre, err := sudoPrefix(req.Sudo)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidUnixUser(req.User); err != nil {
		return nil, err
	}
	if strings.ContainsAny(req.PublicKey, "\r\n'\"\\$`") {
		return nil, errors.New("la llave pública tiene caracteres no válidos")
	}
	if req.Team != "" {
		return teamArgv(pre, req)
	}
	return append(pre, "sh", "-c", setupScript, "setup", "provision", req.User, req.HubDir, req.PublicKey,
		adoptArg(req.Adopt), setupUserScript), nil
}

func adoptArg(adopt bool) string {
	if adopt {
		return "1"
	}
	return "0"
}

// SudoMode pregunta al servidor, como el administrador, si es root o si
// sudo necesita contraseña (sin pedirla).
func (c Client) SudoMode(ctx context.Context, admin domain.Server) (string, error) {
	out, err := c.run(ctx, admin, []string{"sh", "-c", setupScript, "setup", "sudomode"}, nil)
	if err != nil {
		return "", err
	}
	mode := strings.TrimSpace(out)
	switch mode {
	case app.SudoRoot, app.SudoNoPasswd, app.SudoPassword, app.SudoNone:
		return mode, nil
	}
	return "", errors.New("el servidor no respondió como se esperaba al comprobar sudo")
}

// Describe es la orden como root, con el script abreviado.
func (c Client) Describe(admin domain.Server, req app.ProvisionRequest) string {
	pre, _ := sudoPrefix(req.Sudo)
	parts := append([]string{"ssh", "--", admin.Target}, pre...)
	parts = append(parts, "sh", "-c", "'<script de preparación de copysse>'")
	key := "'" + text.Trunc(req.PublicKey, 40) + "'"
	if req.Team == "" {
		parts = append(parts, "setup", "provision", req.User, req.HubDir, key, adoptArg(req.Adopt), "'<script del usuario>'")
		return strings.Join(parts, " ")
	}
	action := "add"
	if req.Remove {
		action, key = "rm", "''"
	}
	parts = append(parts, "setup", "team", req.User, req.HubDir, adoptArg(req.Adopt), "'<script del usuario del grupo>'",
		req.Team, req.Member, action, maxStoreArg(req), key)
	return strings.Join(parts, " ")
}

// Provision ejecuta la preparación como root. La contraseña de sudo, si
// hace falta, es la única línea de la entrada estándar: sudo -S la lee y
// nunca aparece en argv ni en el entorno de ningún proceso.
func (c Client) Provision(ctx context.Context, admin domain.Server, req app.ProvisionRequest, pass string) (*app.ProvisionFacts, error) {
	argv, err := provisionArgv(req)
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
	return parseFacts(out), nil
}

// run ejecuta argv (sin la carpeta del almacén) y devuelve lo que hay
// tras la marca.
func (c Client) run(ctx context.Context, s domain.Server, argv []string, in []byte) (string, error) {
	lw := &limitWriter{max: maxSmall}
	mw := &markWriter{dst: lw}
	code, err := c.SSH.Exec(ctx, s, argv, bytes.NewReader(in), mw)
	if err != nil {
		return "", err
	}
	if code != 0 || !mw.seen {
		return "", setupExit(code)
	}
	return lw.buf.String(), nil
}

// setupErrors son las salidas de setup.sh (y de setup_user.sh, que corre
// como el usuario).
var setupErrors = map[int]error{
	21: errors.New("la preparación no se ejecutó como root"),
	22: errNoUseradd,
	23: errNoUseradd,
	24: errors.New("el usuario no tiene carpeta personal"),
	25: errors.New("la carpeta del usuario tiene enlaces simbólicos donde van la llave o el almacén: no se siguen"),
	26: errors.New("no se pudieron preparar la carpeta, la llave o el almacén del usuario (tienen que quedar suyos, " +
		"las carpetas en 0700 y authorized_keys en 0600)"),
	27: fmt.Errorf("%w: es root o una cuenta del sistema (uid fuera de UID_MIN–UID_MAX de /etc/login.defs)", app.ErrUnsafeUser),
	28: fmt.Errorf("%w: es el propio administrador", app.ErrUnsafeUser),
	29: app.ErrForeignUser,
	30: fmt.Errorf("%w: ya existe y tiene contraseña", app.ErrUnsafeUser),
	31: fmt.Errorf("%w: ya existe y puede hacerse root (sudo, doas o un grupo como docker, lxd o disk), "+
		"o sudo no respondió claro", app.ErrUnsafeUser),
	32: errors.New("el servidor no tiene runuser, setpriv (de util-linux) ni su para actuar como el usuario"),
	33: errors.New("no se pudo marcar la cuenta como de copysse (falta usermod)"),
	34: fmt.Errorf("%w: %w: por su grupo principal o por una regla de sudo o de doas que la nombra, o porque sudo "+
		"no respondió claro (míralo con «sudo -l -U» en el servidor)", app.ErrUnsafeUser, app.ErrStillRoot),
	35: errors.New("la parte que hace el usuario en su carpeta no terminó bien o tardó más de un minuto " +
		"(¿hay otro proceso suyo en marcha?)"),
	36: errors.New("hay otra preparación de este usuario en marcha (o se cortó hace menos de 2 minutos): " +
		"espera un poco y repítela"),
	37: errors.New("la cuenta del grupo no tiene /bin/sh como shell y no se pudo cambiar (falta usermod): con otra " +
		"shell, sshd le haría leer sus archivos de arranque. Cámbiala en el servidor con «sudo usermod -s /bin/sh» y repite"),
	38: fmt.Errorf("%w: el usuario de ese grupo (prepáralo antes)", app.ErrHubMissing),

	exitUsage: fmt.Errorf("%w: el servidor rechazó los datos de la preparación", app.ErrMisconfig),
}

var errNoUseradd = errors.New("no se pudo crear el usuario (falta useradd o adduser, o el sistema lo rechazó)")

func setupExit(code int) error {
	if err, ok := setupErrors[code]; ok {
		return err
	}
	return fmt.Errorf("sudo no aceptó la contraseña o la preparación falló (código %d)", code)
}

func provisionError(err error) error {
	if errors.Is(err, app.ErrConnect) || errors.Is(err, app.ErrForeignUser) || errors.Is(err, app.ErrUnsafeUser) {
		return err
	}
	return fmt.Errorf("preparar el usuario en el servidor: %w", err)
}

func parseFacts(out string) *app.ProvisionFacts {
	f := &app.ProvisionFacts{MaxStore: -1}
	for _, line := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(line, "=")
		v = text.Sanitize(v)
		switch k {
		case "created":
			f.Created = v == "1"
		case "adopted":
			f.Adopted = v == "1"
		case "key_added":
			f.KeyAdded = v == "1"
		case "locked":
			f.PasswordLocked = v == "1"
		case "sudo":
			f.HasSudo = v == "1"
		case "linger":
			f.Linger, f.LingerOffFailed = v, v == "off_failed"
		case "home":
			f.Home = v
		case "shell":
			f.Shell = v
		default:
			teamFact(f, k, v)
		}
	}
	return f
}

// teamFact guarda lo que dice la preparación de un grupo.
func teamFact(f *app.ProvisionFacts, k, v string) {
	switch k {
	case "removed":
		f.Removed = v == "1"
	case "members":
		f.Members, _ = strconv.Atoi(v)
	case "dropped":
		f.Dropped, _ = strconv.Atoi(v)
	case "cut":
		f.Uncut = v == "0"
	case "replaced":
		f.Replaced = v == "1"
	case "keys2":
		f.Keys2Moved = v == "1"
	case "sshd":
		f.SSHD = v
	case "max_store":
		f.MaxStore = parseMaxStore(v)
	}
}

// parseMaxStore es el tope que dice el servidor (-1 si no hay ninguno o
// no se entiende).
func parseMaxStore(v string) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return -1
	}
	return n
}

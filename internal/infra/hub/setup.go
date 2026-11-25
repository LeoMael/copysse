package hub

import (
	"bytes"
	"context"
	_ "embed" // setup.sh
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

//go:embed setup.sh
var setupScript string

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
	return append(pre, "sh", "-c", setupScript, "setup", "provision", req.User, req.HubDir, req.PublicKey), nil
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
	parts = append(parts, "sh", "-c", "'<script de preparación de copysse>'", "setup", "provision", req.User, req.HubDir,
		"'"+text.Trunc(req.PublicKey, 40)+"'")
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

func setupExit(code int) error {
	switch code {
	case 21:
		return errors.New("la preparación no se ejecutó como root")
	case 22, 23:
		return errors.New("no se pudo crear el usuario (falta useradd o adduser, o el sistema lo rechazó)")
	case 24:
		return errors.New("el usuario no tiene carpeta personal")
	case 25:
		return errors.New("la carpeta del usuario tiene enlaces simbólicos donde van la llave o el almacén: no los sigo como root")
	case 26:
		return errors.New("no se pudieron ajustar la carpeta, la llave o el almacén del usuario")
	case exitUsage:
		return fmt.Errorf("%w: el servidor rechazó los datos de la preparación", app.ErrMisconfig)
	}
	return fmt.Errorf("sudo no aceptó la contraseña o la preparación falló (código %d)", code)
}

func provisionError(err error) error {
	if errors.Is(err, app.ErrConnect) {
		return err
	}
	return fmt.Errorf("preparar el usuario en el servidor: %w", err)
}

func parseFacts(out string) *app.ProvisionFacts {
	f := &app.ProvisionFacts{}
	for _, line := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(line, "=")
		v = text.Sanitize(v)
		switch k {
		case "created":
			f.Created = v == "1"
		case "key_added":
			f.KeyAdded = v == "1"
		case "locked":
			f.PasswordLocked = v == "1"
		case "sudo":
			f.HasSudo = v == "1"
		case "linger":
			f.Linger = v
		case "home":
			f.Home = v
		case "shell":
			f.Shell = v
		}
	}
	return f
}

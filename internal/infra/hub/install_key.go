package hub

import (
	"context"
	_ "embed" // install_key.sh
	"errors"
	"fmt"
	"io"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

//go:embed install_key.sh
var installKeySource string

var installKeyScript = compact(installKeySource)

var _ app.KeyInstaller = Client{}

// keyOnlyExec es opcional: una conexión nueva en la que solo vale la llave
// (remote.SSH.ExecKeyOnly).
type keyOnlyExec interface {
	ExecKeyOnly(ctx context.Context, s domain.Server, argv []string, in io.Reader, out io.Writer) (int, error)
}

// Códigos de install_key.sh.
const (
	exitKeyLink = 25
	exitKeyIO   = 26
	exitKeyBusy = 36
)

// InstallKey añade public a ~/.ssh/authorized_keys del usuario de s.
func (c Client) InstallKey(ctx context.Context, s domain.Server, public string, restricted bool) (bool, error) {
	if strings.ContainsAny(public, "\r\n") || public == "" {
		return false, fmt.Errorf("%w: llave pública no válida", app.ErrMisconfig)
	}
	line := public
	if restricted {
		line = "restrict,pty " + public
	}
	out := &limitWriter{max: maxSmall}
	mw := &markWriter{dst: out}
	code, err := c.storeExec(ctx, s, []string{"sh", "-c", installKeyScript, "install-key"}, strings.NewReader(line+"\n"), mw)
	if err != nil {
		return false, err
	}
	switch code {
	case 0:
	case exitKeyLink:
		return false, errors.New("~/.ssh o authorized_keys del servidor es un enlace: no lo toco. Añade la llave a mano")
	case exitKeyBusy:
		return false, app.ErrHubLocked
	case exitKeyIO:
		return false, errors.New("el servidor no dejó escribir en ~/.ssh/authorized_keys")
	default:
		return false, fmt.Errorf("el servidor respondió con el código %d al añadir la llave", code)
	}
	switch strings.TrimSpace(out.buf.String()) {
	case "key_added=1":
		return true, nil
	case "key_added=0":
		return false, nil
	}
	return false, errors.New("el servidor no respondió como se esperaba al añadir la llave")
}

// CheckKey entra solo con la llave s.Identity, en una conexión nueva.
func (c Client) CheckKey(ctx context.Context, s domain.Server) error {
	exec := c.SSH.Exec
	if k, ok := c.SSH.(keyOnlyExec); ok {
		exec = k.ExecKeyOnly
	}
	code, err := exec(ctx, s, []string{"true"}, nil, io.Discard)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("el servidor respondió con el código %d", code)
	}
	return nil
}

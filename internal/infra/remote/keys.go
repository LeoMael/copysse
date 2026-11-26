package remote

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
)

// DedicatedKey es la llave que crea `server setup` si no hay ninguna.
const DedicatedKey = "copysse_ed25519"

// defaultKeys son las llaves que ssh prueba por defecto, en orden.
var defaultKeys = []string{DedicatedKey, "id_ed25519", "id_ecdsa", "id_ed25519_sk", "id_ecdsa_sk", "id_rsa"}

var pubKeyRe = regexp.MustCompile(`^(ssh-ed25519|ecdsa-sha2-nistp(?:256|384|521)|sk-ssh-ed25519@openssh\.com|` +
	`sk-ecdsa-sha2-nistp256@openssh\.com|ssh-rsa) ([A-Za-z0-9+/]+={0,3})(?:\s.*)?$`)

// Keys busca y crea llaves ssh de este equipo (app.LocalSSHKeys).
type Keys struct {
	// Dir es la carpeta de las llaves ("" = ~/.ssh).
	Dir string
	// Keygen es ssh-keygen ("" = el del PATH).
	Keygen string
	Runner sys.Runner
}

var _ app.LocalSSHKeys = Keys{}

func (k Keys) dir() (string, error) {
	if k.Dir != "" {
		return k.Dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ssh"), nil
}

// FindKey lee la llave indicada o la primera de defaultKeys que exista.
func (k Keys) FindKey(ctx context.Context, path string) (*app.SSHKey, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if path != "" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		return readKey(strings.TrimSuffix(abs, ".pub"))
	}
	dir, err := k.dir()
	if err != nil {
		return nil, err
	}
	for _, name := range defaultKeys {
		key, err := readKey(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return key, err
	}
	return nil, nil
}

// FindDedicated lee solo ~/.ssh/copysse_ed25519 (nil si no existe).
func (k Keys) FindDedicated(ctx context.Context) (*app.SSHKey, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, err := k.dir()
	if err != nil {
		return nil, err
	}
	key, err := readKey(filepath.Join(dir, DedicatedKey))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return key, err
}

// readKey lee <priv>.pub y comprueba su forma. El comentario se cambia por
// "copysse": viaja como argumento y no debe llevar nada del usuario.
func readKey(priv string) (*app.SSHKey, error) {
	f, err := os.Open(priv + ".pub")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil && line == "" {
		return nil, fmt.Errorf("leer %s.pub: %w", priv, err)
	}
	m := pubKeyRe.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil, fmt.Errorf("%s.pub no es una llave pública ssh", priv)
	}
	key := &app.SSHKey{Public: m[1] + " " + m[2] + " copysse", Path: priv + ".pub"}
	if fi, err := os.Stat(priv); err == nil && fi.Mode().IsRegular() {
		key.Private = priv
	}
	return key, nil
}

// CreateKey crea ~/.ssh/copysse_ed25519 con ssh-keygen (sin frase: es
// una llave dedicada; se le puede poner una con ssh-keygen -p). Nunca pisa.
func (k Keys) CreateKey(ctx context.Context) (*app.SSHKey, error) {
	dir, err := k.dir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	priv := filepath.Join(dir, DedicatedKey)
	if _, err := os.Lstat(priv); err == nil {
		return nil, fmt.Errorf("%s ya existe: no lo piso", priv)
	}
	bin := k.Keygen
	if bin == "" {
		bin = "ssh-keygen"
	}
	out, err := k.Runner.Run(ctx, sys.Cmd{Bin: bin, Args: []string{"-q", "-t", "ed25519", "-N", "", "-C", "copysse", "-f", priv}})
	if err != nil {
		return nil, fmt.Errorf("ssh-keygen: %w", err)
	}
	if out.ExitCode != 0 {
		return nil, fmt.Errorf("ssh-keygen terminó con código %d", out.ExitCode)
	}
	return readKey(priv)
}

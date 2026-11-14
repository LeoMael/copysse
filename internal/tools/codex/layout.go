package codex

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

// EnvVar es la variable con la que Codex elige su carpeta de datos.
const EnvVar = "CODEX_HOME"

// Layout implementa app.AccountLayout: la cuenta principal es $CODEX_HOME
// (o ~/.codex) y la cuenta "x" es ~/.codex-x.
type Layout struct{}

// EnvVar devuelve "CODEX_HOME".
func (Layout) EnvVar() string { return EnvVar }

// Home devuelve la carpeta de la cuenta. No comprueba que exista (Codex sí
// lo exige: la crea app.Accounts al dar de alta la cuenta; ver CheckHome).
func (Layout) Home(name string) (string, error) {
	if name == "" || name == domain.DefaultAccount {
		if d := os.Getenv(EnvVar); d != "" {
			return filepath.Clean(d), nil
		}
		return inUserHome(".codex")
	}
	if err := domain.ValidAccountName(name); err != nil {
		return "", err
	}
	return inUserHome(".codex-" + name)
}

// MainHome es ~/.codex, aunque CODEX_HOME apunte a otra carpeta.
func (Layout) MainHome() (string, error) { return inUserHome(".codex") }

func inUserHome(dir string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("carpeta personal: %w", err)
	}
	return filepath.Join(home, dir), nil
}

// ErrNoHome indica que la carpeta CODEX_HOME no existe. Codex no la crea
// por su cuenta cuando se fija CODEX_HOME.
var ErrNoHome = errors.New("la carpeta de Codex no existe")

// CheckHome comprueba que home existe y es una carpeta.
func CheckHome(home string) error {
	return checkHome(home, "créala con mkdir")
}

// CheckAccountHome es CheckHome con la pista adecuada a la cuenta: la
// principal la crea Codex al usarlo (o mkdir); una cuenta extra, copysse
// account add.
func CheckAccountHome(acc domain.Account) error {
	hint := "ejecuta `codex` una vez o créala con mkdir"
	if !acc.IsMain() {
		hint = "créala con mkdir, o quita la cuenta con `copysse account remove " + acc.Name +
			" -t codex` y vuelve a crearla con `copysse account add " + acc.Name + " -t codex`"
	}
	return checkHome(acc.Home, hint)
}

func checkHome(home, hint string) error {
	if home == "" {
		return fmt.Errorf("%w: la cuenta no tiene carpeta", ErrNoHome)
	}
	fi, err := os.Stat(home)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s (%s)", ErrNoHome, home, hint)
	}
	if err != nil {
		return fmt.Errorf("comprobar %s: %w", home, err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s no es una carpeta", home)
	}
	return nil
}

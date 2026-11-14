package claude

import (
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

// EnvConfigDir es la variable con la que Claude Code elige su carpeta.
const EnvConfigDir = "CLAUDE_CONFIG_DIR"

// layout implementa app.AccountLayout: la principal es $CLAUDE_CONFIG_DIR o
// ~/.claude; la cuenta "x" es ~/.claude-x.
type layout struct{}

// Home devuelve la carpeta de la cuenta name.
func (layout) Home(name string) (string, error) {
	if name == "" || name == domain.DefaultAccount {
		if d := os.Getenv(EnvConfigDir); d != "" {
			return filepath.Clean(d), nil
		}
	} else if err := domain.ValidAccountName(name); err != nil {
		return "", err
	}
	if name == "" || name == domain.DefaultAccount {
		return inUserHome(".claude")
	}
	return inUserHome(".claude-" + name)
}

// MainHome es ~/.claude, aunque CLAUDE_CONFIG_DIR apunte a otra carpeta.
func (layout) MainHome() (string, error) { return inUserHome(".claude") }

func inUserHome(dir string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("no sé cuál es la carpeta personal: %w", err)
	}
	return filepath.Join(home, dir), nil
}

// EnvVar es CLAUDE_CONFIG_DIR.
func (layout) EnvVar() string { return EnvConfigDir }

// envSetsConfigDir indica si al lanzar claude para acc hay que fijar
// CLAUDE_CONFIG_DIR: siempre en las cuentas registradas; en la principal
// solo si ya estaba definida (fijarla cambiaría dónde busca Claude
// .claude.json).
func envSetsConfigDir(acc domain.Account) bool {
	return !acc.IsMain() || os.Getenv(EnvConfigDir) != ""
}

// configDirFor es la carpeta que se pasa en CLAUDE_CONFIG_DIR a los
// procesos de claude para acc; "" = no se fija.
func configDirFor(acc domain.Account) string {
	if envSetsConfigDir(acc) {
		return acc.Home
	}
	return ""
}

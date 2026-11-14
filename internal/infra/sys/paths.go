package sys

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// absEnv devuelve la variable name si es una ruta absoluta; "" si no está
// definida o es relativa (una ruta relativa dependería de la carpeta actual:
// los respaldos de secretos podrían acabar dentro del proyecto del usuario).
func absEnv(name string) string {
	if d := os.Getenv(name); d != "" && filepath.IsAbs(d) {
		return d
	}
	return ""
}

// StateDir es donde copysse guarda respaldos y estado propio:
//   - Windows: %LOCALAPPDATA%\copysse
//   - resto: $XDG_STATE_HOME/copysse o ~/.local/state/copysse
//
// Las variables con rutas relativas se ignoran.
func StateDir() (string, error) {
	if runtime.GOOS == "windows" {
		if d := absEnv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "copysse"), nil
		}
	}
	if d := absEnv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "copysse"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "copysse"), nil
}

// BackupsDir es la carpeta que agrupa los respaldos (no la crea).
func BackupsDir() (string, error) {
	base, err := StateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "backups"), nil
}

// NewBackupDir crea una carpeta de respaldo nueva (0700) bajo BackupsDir(),
// con la fecha como prefijo y un sufijo aleatorio: es única aunque se pidan
// varias en el mismo segundo y nunca reutiliza una existente.
func NewBackupDir() (string, error) {
	root, err := BackupsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	return os.MkdirTemp(root, time.Now().Format("20060102-150405")+"-")
}

// ConfigDir es la carpeta de configuración de copysse (registro de cuentas,
// tokens, funciones de shell). No crea nada:
//   - Linux y otros Unix: $XDG_CONFIG_HOME/copysse o ~/.config/copysse
//   - macOS: ~/Library/Application Support/copysse
//   - Windows: %APPDATA%\copysse
func ConfigDir() (string, error) {
	return configDirFor(runtime.GOOS)
}

func configDirFor(goos string) (string, error) {
	switch goos {
	case "windows":
		d := absEnv("APPDATA")
		if d == "" {
			return "", errors.New("la variable APPDATA no está definida o no es una ruta absoluta")
		}
		return filepath.Join(d, "copysse"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "copysse"), nil
	default:
		if d := absEnv("XDG_CONFIG_HOME"); d != "" {
			return filepath.Join(d, "copysse"), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".config", "copysse"), nil
	}
}

// UserBinDir es la carpeta de comandos del usuario donde copysse deja la
// CLI y los lanzadores de las cuentas (no la crea): ~/.local/bin en Unix y
// %USERPROFILE%\.local\bin en Windows (os.UserHomeDir usa USERPROFILE).
func UserBinDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

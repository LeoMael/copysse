//go:build windows

package sys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"

	"copysse/internal/app"
)

// UserEnv son las variables de entorno persistentes del usuario
// (HKCU\Environment, app.UserEnv): REG_SZ, respaldo del valor anterior
// (archivo 600 en una carpeta de respaldo nueva, dentro del perfil del
// usuario) y aviso a Windows (WM_SETTINGCHANGE) para que los programas
// nuevos lo vean. Nunca setx.
type UserEnv struct{}

var _ app.UserEnv = UserEnv{}

// Supported es true en Windows.
func (UserEnv) Supported() bool { return true }

// Lookup lee la variable del usuario.
func (UserEnv) Lookup(name string) (string, bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, userEnvKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("leer las variables del usuario: %w", err)
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if errors.Is(err, registry.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("leer %s: %w", name, err)
	}
	return v, true, nil
}

// Set escribe la variable (REG_SZ) tras respaldar el valor anterior.
func (e UserEnv) Set(name, value string) (string, error) {
	bk, err := e.backup(name)
	if err != nil {
		return "", err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, userEnvKey, registry.SET_VALUE)
	if err != nil {
		return bk, fmt.Errorf("abrir las variables del usuario: %w", err)
	}
	defer k.Close()
	if err := k.SetStringValue(name, value); err != nil {
		return bk, fmt.Errorf("escribir %s: %w", name, err)
	}
	broadcastEnvChange()
	return bk, nil
}

// Unset borra la variable tras respaldarla ("" si no existía).
func (e UserEnv) Unset(name string) (string, error) {
	bk, err := e.backup(name)
	if err != nil || bk == "" {
		return bk, err
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, userEnvKey, registry.SET_VALUE)
	if err != nil {
		return bk, fmt.Errorf("abrir las variables del usuario: %w", err)
	}
	defer k.Close()
	if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return bk, fmt.Errorf("borrar %s: %w", name, err)
	}
	broadcastEnvChange()
	return bk, nil
}

// backup guarda el valor actual de name ("" si no existe).
func (e UserEnv) backup(name string) (string, error) {
	old, ok, err := e.Lookup(name)
	if err != nil || !ok {
		return "", err
	}
	dir, err := NewBackupDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo respaldar %s (no la cambio): %w", name, err)
	}
	p := filepath.Join(dir, "user-env-"+name+".txt")
	if err := os.WriteFile(p, []byte(old+"\r\n"), 0o600); err != nil {
		return "", fmt.Errorf("no se pudo respaldar %s (no la cambio): %w", name, err)
	}
	return p, nil
}

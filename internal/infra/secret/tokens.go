package secret

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// ErrNoToken indica que no hay token guardado para esa cuenta.
var ErrNoToken = errors.New("no hay token guardado para esa cuenta")

// TokenStore guarda los tokens de larga duración en <Dir>/<tool>-<cuenta>
// (archivo 0600 escrito de forma atómica, carpeta 0700). El valor cero usa
// sys.ConfigDir()/tokens.
type TokenStore struct {
	Dir string
}

var _ app.TokenStore = TokenStore{}

// Path es la ruta del archivo de token de una cuenta ("" = la principal).
// No crea nada. Rechaza identificadores de herramienta mal formados
// (domain.ToolID.Valid: qué herramientas existen lo decide el registro) y
// nombres de cuenta no válidos, así que la ruta nunca sale de la carpeta de
// tokens.
func (s TokenStore) Path(tool domain.ToolID, account string) (string, error) {
	if account == "" {
		account = domain.DefaultAccount
	}
	if !tool.Valid() {
		return "", fmt.Errorf("herramienta no válida para un token: %q", tool)
	}
	if err := domain.ValidAccountName(account); err != nil {
		return "", err
	}
	dir := s.Dir
	if dir == "" {
		d, err := sys.ConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(d, "tokens")
	}
	return filepath.Join(dir, string(tool)+"-"+account), nil
}

// HasToken indica si existe un archivo de token no vacío para la cuenta.
func (s TokenStore) HasToken(_ context.Context, tool domain.ToolID, account string) (bool, error) {
	p, err := s.Path(tool, account)
	if err != nil {
		return false, err
	}
	fi, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return fi.Mode().IsRegular() && fi.Size() > 0, nil
}

// Token lee el token guardado (sin espacios ni salto final). Devuelve
// ErrNoToken si no hay archivo o está vacío.
func (s TokenStore) Token(_ context.Context, tool domain.ToolID, account string) (string, error) {
	p, err := s.Path(tool, account)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", ErrNoToken
	}
	if err != nil {
		return "", err
	}
	t := strings.TrimSpace(string(b))
	if t == "" {
		return "", ErrNoToken
	}
	return t, nil
}

// SetToken guarda el token de forma atómica, sin respaldar el anterior
// (app.TokenStore: el adaptador decide si respalda, como hace el de Claude).
func (s TokenStore) SetToken(_ context.Context, tool domain.ToolID, account, token string) error {
	p, token, err := s.checkToken(tool, account, token)
	if err != nil {
		return err
	}
	return WriteFileAtomic(p, []byte(token+"\n"))
}

// checkToken valida el token y devuelve su ruta y el token limpio.
func (s TokenStore) checkToken(tool domain.ToolID, account, token string) (string, string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", "", errors.New("el token está vacío")
	}
	if strings.ContainsAny(token, "\r\n\x00") {
		return "", "", errors.New("el token tiene saltos de línea o caracteres no válidos")
	}
	p, err := s.Path(tool, account)
	return p, token, err
}

// ReplaceToken guarda el token de forma atómica. Si la cuenta ya tenía otro
// distinto, primero lo respalda (archivo 0600 en una carpeta de respaldo
// nueva) y devuelve su ruta; si no se puede respaldar, no lo reemplaza.
func (s TokenStore) ReplaceToken(ctx context.Context, tool domain.ToolID, account, token string) (backup string, err error) {
	p, token, err := s.checkToken(tool, account, token)
	if err != nil {
		return "", err
	}
	old, err := s.Token(ctx, tool, account)
	switch {
	case err == nil && old != token:
		name := filepath.Base(p) + ".token"
		if backup, err = BackupNew(name, []byte(old+"\n")); err != nil {
			return "", fmt.Errorf("la cuenta ya tenía otro token y no se pudo respaldar (no lo reemplazo): %w", err)
		}
	case err != nil && !errors.Is(err, ErrNoToken):
		return "", err
	}
	return backup, WriteFileAtomic(p, []byte(token+"\n"))
}

// DeleteToken borra el token guardado. Devuelve ErrNoToken si no existía.
func (s TokenStore) DeleteToken(_ context.Context, tool domain.ToolID, account string) error {
	p, err := s.Path(tool, account)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNoToken
	}
	return err
}

var _ app.TokenForgetter = TokenStore{}

// ForgetToken respalda el token guardado (archivo 0600 en una carpeta de
// respaldo nueva) y lo borra; devuelve la ruta del respaldo. Si no se puede
// respaldar, no lo borra. Devuelve ErrNoToken si no había.
func (s TokenStore) ForgetToken(ctx context.Context, tool domain.ToolID, account string) (string, error) {
	p, err := s.Path(tool, account)
	if err != nil {
		return "", err
	}
	old, err := s.Token(ctx, tool, account)
	if err != nil {
		return "", err
	}
	backup, err := BackupNew(filepath.Base(p)+".token", []byte(old+"\n"))
	if err != nil {
		return "", fmt.Errorf("no se pudo respaldar el token (no lo borro): %w", err)
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return backup, err
	}
	return backup, nil
}

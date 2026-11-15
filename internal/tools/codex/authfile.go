package codex

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// ErrKeyring indica que las credenciales no están en auth.json sino en el
// llavero del sistema, que copysse no lee.
var ErrKeyring = errors.New("Codex guarda las credenciales de esta cuenta en el llavero del sistema " +
	"(cli_auth_credentials_store), no en auth.json: copysse no las saca de ahí. Opciones: " +
	"inicia sesión en el destino con `codex login --device-auth` (recomendado) o pon " +
	"cli_auth_credentials_store = \"file\" en config.toml, vuelve a iniciar sesión y exporta")

// errEphemeral: con "ephemeral" las credenciales no se guardan en disco.
var errEphemeral = errors.New("esta cuenta de Codex usa cli_auth_credentials_store = \"ephemeral\": " +
	"las credenciales no se guardan en disco. Inicia sesión en el destino con `codex login --device-auth`")

// autoWarning: en modo "auto" el llavero tiene prioridad sobre auth.json.
const autoWarning = "config.toml dice cli_auth_credentials_store = \"auto\": si el llavero tiene otra sesión, Codex usa esa y no auth.json"

// authPath es la ruta de auth.json de la cuenta.
func authPath(home string) string { return filepath.Join(home, AuthFile) }

// Export lee y valida auth.json para copiarlo a otro equipo (modo creds,
// Copiar mi sesión).
// Solo funciona con las credenciales en archivo: con llavero devuelve
// ErrKeyring. Los dos equipos comparten la sesión (ver Import).
func (t *Tool) Export(_ context.Context, acc domain.Account, mode domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	if mode != domain.AuthCreds {
		return domain.SecretPayload{}, nil, fmt.Errorf("%w: Codex no tiene tokens de larga duración; usa el modo creds "+
			"o inicia sesión en el destino con `codex login --device-auth`", app.ErrUnsupported)
	}
	data, warns, err := readAuthFile(acc)
	if err != nil {
		return domain.SecretPayload{}, nil, err
	}
	warns = append(warns, warning(domain.WarnCredsShared, "%s", SharedWarning))
	return domain.SecretPayload{Format: domain.SecretFormat, Tool: domain.ToolCodex, Mode: domain.AuthCreds,
		Account: acc.Name, Data: string(data)}, warns, nil
}

// readAuthFile comprueba el modo de almacenamiento y lee auth.json.
func readAuthFile(acc domain.Account) ([]byte, []domain.Warning, error) {
	home := acc.Home
	if err := CheckAccountHome(acc); err != nil {
		return nil, nil, err
	}
	mode, _, err := StoreMode(home)
	if err != nil {
		return nil, nil, err
	}
	switch mode {
	case StoreKeyring:
		return nil, nil, ErrKeyring
	case StoreEphemeral:
		return nil, nil, errEphemeral
	}
	data, err := readAuthData(authPath(home), mode)
	if err != nil {
		return nil, nil, err
	}
	if mode == StoreAuto {
		return data, []domain.Warning{warning(domain.WarnGeneric, "%s", autoWarning)}, nil
	}
	return data, nil, nil
}

// readAuthData lee y valida auth.json; en modo auto, sin archivo, las
// credenciales están en el llavero.
func readAuthData(p, mode string) ([]byte, error) {
	data, err := os.ReadFile(p)
	switch {
	case errors.Is(err, fs.ErrNotExist) && mode == StoreAuto:
		return nil, ErrKeyring
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("no hay credenciales en %s: inicia sesión con `codex login` en esa cuenta", p)
	case err != nil:
		return nil, fmt.Errorf("leer %s: %w", p, err)
	}
	if _, err := AuthKind(data); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return data, nil
}

// Import escribe la carga tal cual como <home>/auth.json con el escritor de
// secretos inyectado (0600 + ACL, escritura atómica), sin fusionar (Copiar
// mi sesión: sesión compartida). Si ya había uno, lo respalda antes.
// home debe existir. En modo keyring o ephemeral Codex ignoraría el archivo.
func (t *Tool) Import(_ context.Context, acc domain.Account, p domain.SecretPayload) (*app.AuthImportResult, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if p.Mode != domain.AuthCreds {
		return nil, fmt.Errorf("%w: Codex solo importa credenciales (modo creds)", app.ErrUnsupported)
	}
	data := []byte(p.Data)
	warns, err := checkAuthTarget(acc, data)
	if err != nil {
		return nil, err
	}
	res := &app.AuthImportResult{Mode: domain.AuthCreds, Warnings: warns}
	dst := authPath(acc.Home)
	res.Backup, err = t.Secrets.ReplaceWithBackup(dst, data)
	if err != nil {
		return res, fmt.Errorf("escribir %s: %w", dst, err)
	}
	res.Written = []string{dst}
	res.Warnings = append(res.Warnings, warning(domain.WarnCredsShared, "%s", SharedWarning))
	return res, nil
}

// checkAuthTarget valida la carga y el modo de almacenamiento del destino.
func checkAuthTarget(acc domain.Account, data []byte) ([]domain.Warning, error) {
	home := acc.Home
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	if _, err := AuthKind(data); err != nil {
		return nil, err
	}
	mode, _, err := StoreMode(home)
	if err != nil {
		return nil, err
	}
	switch mode {
	case StoreKeyring, StoreEphemeral:
		return nil, fmt.Errorf("la cuenta de destino tiene cli_auth_credentials_store = %q en config.toml: Codex no leería auth.json. "+
			"Cámbialo a \"file\" o inicia sesión allí con `codex login --device-auth`", mode)
	case StoreAuto:
		return []domain.Warning{warning(domain.WarnGeneric, "%s", autoWarning)}, nil
	}
	return nil, nil
}

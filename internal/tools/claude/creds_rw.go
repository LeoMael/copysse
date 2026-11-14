package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/secretwrite"
)

// credsWrite es el resultado de escribir credenciales.
type credsWrite struct {
	Location Location // dónde quedaron
	Backup   string   // respaldo (0600) del contenido anterior, si lo había
	Warnings []domain.Warning
}

func (t *Tool) fileStore(configDir string) fileStore {
	return fileStore{dir: configDir}
}

// secrets es el escritor de secretos compartido (infra/secretwrite)
// inyectado en Options.
func (t *Tool) secrets() secretwrite.Writer { return t.opt.Secrets }

// readFrom lee st y devuelve solo {"claudeAiOauth": …}.
func readFrom(ctx context.Context, st credStore) ([]byte, error) {
	b, err := st.load(ctx)
	if err != nil {
		return nil, err
	}
	out, err := oauthOnly(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", st.location(), err)
	}
	return out, nil
}

// mergeWrite fusiona oauth (el valor de claudeAiOauth) en st conservando
// sus demás claves (p. ej. mcpOAuth). Si había contenido, antes lo respalda
// (0600, sin pisar nada) y devuelve la ruta del respaldo. Si el contenido
// anterior no es un objeto JSON, se respalda y se sustituye.
func (t *Tool) mergeWrite(ctx context.Context, st credStore, oauth json.RawMessage) (backup string, err error) {
	merged := map[string]json.RawMessage{}
	old, err := st.load(ctx)
	switch {
	case err == nil:
		if json.Unmarshal(old, &merged) != nil || merged == nil {
			merged = map[string]json.RawMessage{}
		}
	case errors.Is(err, errNoCreds):
		old = nil
	default:
		return "", err
	}
	merged[OAuthKey] = oauth
	out, err := json.Marshal(merged)
	if err != nil {
		return "", err
	}
	return st.replace(ctx, t.secrets(), old, out)
}

// replace (credStore) respalda old, si lo hay, y guarda data en la entrada
// del Llavero.
func (s keychainStore) replace(ctx context.Context, w secretwrite.Writer, old, data []byte) (string, error) {
	var backup string
	if old != nil {
		b, err := w.BackupData(s.backupName(), old)
		if err != nil {
			return "", fmt.Errorf("no se pudo crear el respaldo: %w", err)
		}
		backup = b
	}
	return backup, s.save(ctx, data)
}

// readCredentials lee las credenciales de configDir y devuelve solo la
// sección claudeAiOauth y de dónde salieron. En macOS prefiere el Llavero
// (EXPERIMENTAL) y, si no hay entrada o no se puede leer, usa el archivo,
// que es adonde Claude Code recurre cuando el Llavero rechaza la escritura.
func (t *Tool) readCredentials(ctx context.Context, configDir string) ([]byte, Location, error) {
	var kcErr error
	if t.kc.enabled {
		out, loc, done, err := t.readKeychain(ctx, configDir)
		if done {
			return out, loc, err
		}
		kcErr = err
	}
	file := t.fileStore(configDir)
	out, err := readFrom(ctx, file)
	if errors.Is(err, errNoCreds) {
		return nil, Location{}, t.noCredsError(configDir, kcErr)
	}
	if err != nil {
		return nil, Location{}, err
	}
	return out, file.location(), nil
}

// readKeychain intenta el Llavero; done indica que su resultado es el
// definitivo (lectura correcta o servicio ambiguo).
func (t *Tool) readKeychain(ctx context.Context, configDir string) (out []byte, loc Location, done bool, err error) {
	tg, err := t.kc.resolve(ctx, configDir)
	var amb *AmbiguousServiceError
	switch {
	case errors.As(err, &amb):
		return nil, Location{}, true, err
	case err != nil:
		return nil, Location{}, false, err
	case !tg.Exists:
		return nil, Location{}, false, nil
	}
	kc := keychainStore{k: t.kc, t: tg}
	out, err = readFrom(ctx, kc)
	switch {
	case err == nil:
		return out, kc.location(), true, nil
	case errors.Is(err, errNoCreds):
		return nil, Location{}, false, nil
	}
	return nil, Location{}, false, err
}

func (t *Tool) noCredsError(configDir string, kcErr error) error {
	p := credentialsPath(configDir)
	switch {
	case kcErr != nil:
		return fmt.Errorf("no se pudo leer el Llavero (%v) y no hay %s", kcErr, p)
	case t.kc.enabled:
		return fmt.Errorf("no hay credenciales ni en el Llavero ni en %s: inicia sesión con `claude` "+
			"(o `claude auth login`) en esa cuenta. Si ya iniciaste sesión, el nombre del servicio del Llavero "+
			"puede ser otro (EXPERIMENTAL): defínelo con %s", p, KeychainServiceEnv)
	}
	return fmt.Errorf("no hay credenciales en %s: inicia sesión con `claude` (o `claude auth login`) en esa cuenta", p)
}

// CredentialsLocation dice dónde están las credenciales de la cuenta o, si
// no hay, dónde se escribirían. No lee ningún secreto (diagnósticos).
func (t *Tool) CredentialsLocation(ctx context.Context, acc domain.Account) (Location, error) {
	file := t.fileStore(acc.Home)
	if !t.kc.enabled {
		return file.location(), nil
	}
	tg, err := t.kc.resolve(ctx, acc.Home)
	var amb *AmbiguousServiceError
	if errors.As(err, &amb) {
		return Location{}, err
	}
	fl := file.location()
	switch {
	case err != nil:
		return fl, nil
	case tg.Exists:
		return keychainStore{k: t.kc, t: tg}.location(), nil
	case fl.Exists || !tg.Confirmed:
		return fl, nil
	}
	return keychainStore{k: t.kc, t: tg}.location(), nil
}

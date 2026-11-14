package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// writeCredentials valida data y fusiona su sección claudeAiOauth en las
// credenciales de configDir, conservando las demás claves del destino.
// Cualquier otra clave que traiga data se ignora. Lo anterior se respalda.
//
// En macOS escribe en el Llavero (EXPERIMENTAL) cuando el servicio es
// seguro: lo fijó COPYSSE_CLAUDE_KEYCHAIN_SERVICE, es la carpeta principal o
// ya hay una entrada que coincide. Si no es seguro, o el Llavero falla,
// escribe <configDir>/.credentials.json (el respaldo que usa Claude Code) y
// lo avisa. Si el servicio es ambiguo, da error y pide la variable.
func (t *Tool) writeCredentials(ctx context.Context, configDir string, data []byte) (credsWrite, error) {
	oauth, err := oauthValue(data)
	if err != nil {
		return credsWrite{}, err
	}
	var res credsWrite
	if t.kc.enabled {
		r, done, err := t.writeKeychain(ctx, configDir, oauth)
		if done {
			return r, err
		}
		res.Warnings = r.Warnings
	}
	file := t.fileStore(configDir)
	res.Backup, err = t.mergeWrite(ctx, file, oauth)
	if err != nil {
		return res, err
	}
	res.Location = file.location()
	return res, nil
}

// writeKeychain intenta el Llavero; done indica que su resultado es el
// definitivo. Si no, devuelve el aviso de por qué se usa el archivo.
func (t *Tool) writeKeychain(ctx context.Context, configDir string, oauth json.RawMessage) (credsWrite, bool, error) {
	tg, err := t.kc.resolve(ctx, configDir)
	var amb *AmbiguousServiceError
	switch {
	case errors.As(err, &amb):
		return credsWrite{}, true, err
	case err != nil:
		return warnOnly(fmt.Sprintf("no se pudo consultar el Llavero (%v); "+
			"las credenciales se escriben en el archivo, que Claude Code usa cuando el Llavero falla", err)), false, nil
	case !tg.Confirmed:
		return warnOnly(fmt.Sprintf("no sé con certeza qué servicio del Llavero usa Claude Code para %s "+
			"(no está documentado; EXPERIMENTAL). Las credenciales se escriben en el archivo, que Claude Code usa "+
			"cuando el Llavero falla. Si después de iniciar sesión ves la entrada en Acceso a Llaveros, "+
			"indícala con %s=<servicio>", configDir, KeychainServiceEnv)), false, nil
	}
	if tg.Account == "" {
		tg.Account = currentUser()
	}
	backup, err := t.mergeWrite(ctx, keychainStore{k: t.kc, t: tg}, oauth)
	if err == nil {
		tg.Exists = true
		return credsWrite{Location: keychainStore{k: t.kc, t: tg}.location(), Backup: backup}, true, nil
	}
	return warnOnly(keychainFailure(tg, err, backup)), false, nil
}

func keychainFailure(tg keychainTarget, err error, backup string) string {
	w := fmt.Sprintf("no se pudo escribir en el Llavero (servicio %q: %v); se usa el archivo, "+
		"que Claude Code usa cuando el Llavero falla", tg.Service, err)
	if tg.Exists {
		w += ". Ojo: el Llavero conserva la entrada anterior y Claude Code puede leerla antes que el archivo"
	}
	if backup != "" {
		w += fmt.Sprintf(". El contenido anterior del Llavero quedó respaldado en %s (permisos 600; bórralo cuando ya no lo necesites)", backup)
	}
	return w
}

func warnOnly(msg string) credsWrite {
	return credsWrite{Warnings: []domain.Warning{{Code: domain.WarnExperimental, Text: msg}}}
}

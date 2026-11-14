package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/infra/text"
)

// Archivos de CODEX_HOME relacionados con el inicio de sesión.
const (
	AuthFile   = "auth.json"
	ConfigFile = "config.toml"
)

// Modos de cli_auth_credentials_store en config.toml.
const (
	StoreFile      = "file"      // auth.json (por defecto)
	StoreKeyring   = "keyring"   // llavero del sistema
	StoreAuto      = "auto"      // llavero si hay; si no, archivo
	StoreEphemeral = "ephemeral" // solo en memoria
)

// storeKey es la clave de config.toml que elige dónde se guardan las credenciales.
const storeKey = "cli_auth_credentials_store"

// StoreMode lee cli_auth_credentials_store de <home>/config.toml con un
// análisis de líneas sencillo (solo claves de primer nivel, antes de la
// primera tabla [..]). Sin archivo o sin clave: StoreFile, explicit=false.
// Un valor desconocido es un error (Codex tampoco arrancaría).
func StoreMode(home string) (mode string, explicit bool, err error) {
	data, err := os.ReadFile(filepath.Join(home, ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return StoreFile, false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("leer %s: %w", ConfigFile, err)
	}
	mode, explicit = topLevelValue(string(data), storeKey)
	if !explicit {
		return StoreFile, false, nil
	}
	switch mode {
	case StoreFile, StoreKeyring, StoreAuto, StoreEphemeral:
		return mode, true, nil
	}
	return "", true, fmt.Errorf("%s: valor desconocido en %s: %q (se espera file, keyring, auto o ephemeral)",
		filepath.Join(home, ConfigFile), storeKey, text.Sanitize(mode))
}

// topLevelValue busca key antes de la primera tabla; gana la última.
func topLevelValue(data, key string) (string, bool) {
	val, found := "", false
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(stripComment(line))
		if strings.HasPrefix(line, "[") {
			break // a partir de aquí las claves son de una tabla
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.Trim(strings.TrimSpace(k), `"'`) != key {
			continue
		}
		val, found = unquote(strings.TrimSpace(v)), true
	}
	return val, found
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}

// stripComment quita un comentario # que no esté dentro de comillas.
func stripComment(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0 && c == '\\' && quote == '"':
			i++
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
		case c == '"' || c == '\'':
			quote = c
		case c == '#':
			return line[:i]
		}
	}
	return line
}

// Tipos de credencial de auth.json.
const (
	AuthKindChatGPT = "chatgpt" // tokens de inicio de sesión con ChatGPT
	AuthKindAPIKey  = "apikey"  // OPENAI_API_KEY
)

type authShape struct {
	APIKey *string `json:"OPENAI_API_KEY"`
	Tokens *struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"tokens"`
}

// AuthKind valida la forma de un auth.json y dice qué credencial lleva. Los
// errores nunca incluyen valores.
func AuthKind(data []byte) (string, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil || top == nil {
		return "", errors.New("auth.json no es un objeto JSON válido")
	}
	var a authShape
	if err := json.Unmarshal(data, &a); err != nil {
		return "", errors.New("auth.json no tiene la forma esperada")
	}
	switch {
	case a.Tokens != nil && a.Tokens.AccessToken != "" && a.Tokens.RefreshToken != "":
		return AuthKindChatGPT, nil
	case a.APIKey != nil && *a.APIKey != "":
		return AuthKindAPIKey, nil
	}
	return "", errors.New("auth.json no trae ni tokens de ChatGPT (access_token y refresh_token) ni OPENAI_API_KEY")
}

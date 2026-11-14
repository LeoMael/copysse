package claude

import (
	"encoding/json"
	"errors"
)

// OAuthKey es la única clave de .credentials.json que copysse lleva de un
// equipo a otro. Las demás (p. ej. mcpOAuth, con los tokens de los
// servidores MCP) se quedan donde están.
const OAuthKey = "claudeAiOauth"

type credsShape struct {
	ClaudeAiOauth *struct {
		AccessToken  string          `json:"accessToken"`
		RefreshToken string          `json:"refreshToken"`
		ExpiresAt    json.RawMessage `json:"expiresAt"`
		Scopes       []string        `json:"scopes"`
	} `json:"claudeAiOauth"`
}

// ValidateCredentials comprueba que data tiene la forma
// {"claudeAiOauth":{"accessToken":…,"refreshToken":…,…}}. Los mensajes de
// error nunca incluyen valores.
func ValidateCredentials(data []byte) error {
	var c credsShape
	if err := json.Unmarshal(data, &c); err != nil {
		return errors.New("las credenciales no son un JSON válido")
	}
	if c.ClaudeAiOauth == nil {
		return errors.New("las credenciales no tienen la sección claudeAiOauth (¿iniciaste sesión con claude.ai?)")
	}
	if c.ClaudeAiOauth.AccessToken == "" || c.ClaudeAiOauth.RefreshToken == "" {
		return errors.New("a las credenciales les falta accessToken o refreshToken")
	}
	return nil
}

// oauthOnly devuelve {"claudeAiOauth": …} a partir de unas credenciales
// completas, sin ninguna otra clave. Valida la forma.
func oauthOnly(data []byte) ([]byte, error) {
	v, err := oauthValue(data)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]json.RawMessage{OAuthKey: v})
}

// oauthValue valida data y devuelve el valor de su clave claudeAiOauth.
func oauthValue(data []byte) (json.RawMessage, error) {
	if err := ValidateCredentials(data); err != nil {
		return nil, err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, errors.New("las credenciales no son un objeto JSON")
	}
	return top[OAuthKey], nil
}

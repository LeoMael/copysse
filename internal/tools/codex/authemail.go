package codex

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

var _ app.PayloadEmailer = (*Tool)(nil)

// maxEmail es la longitud máxima de una dirección de correo (RFC 5321).
const maxEmail = 254

// PayloadEmail es el email del id_token de una carga de credenciales de
// Codex. Solo decodifica el JWT de la propia carga (sin red y sin validar
// la firma: sirve para recomendar una opción, no para autenticar).
func (t *Tool) PayloadEmail(p domain.SecretPayload) string {
	if p.Mode != domain.AuthCreds {
		return ""
	}
	return idTokenEmail([]byte(p.Data))
}

// accountEmail es el email del auth.json de la cuenta, si las credenciales
// están en archivo ("" si no se sabe).
func accountEmail(home string) string {
	if mode, _, err := StoreMode(home); err != nil || mode == StoreKeyring || mode == StoreEphemeral {
		return ""
	}
	data, err := os.ReadFile(authPath(home))
	if err != nil {
		return ""
	}
	return idTokenEmail(data)
}

// idTokenEmail saca el claim email del tokens.id_token de un auth.json.
func idTokenEmail(data []byte) string {
	var a struct {
		Tokens *struct {
			IDToken string `json:"id_token"`
		} `json:"tokens"`
	}
	if json.Unmarshal(data, &a) != nil || a.Tokens == nil {
		return ""
	}
	parts := strings.Split(a.Tokens.IDToken, ".")
	if len(parts) != 3 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return ""
	}
	var c struct {
		Email string `json:"email"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return ""
	}
	return plausibleEmail(c.Email)
}

// plausibleEmail devuelve e si parece una dirección (una @, sin espacios ni
// caracteres de control, no demasiado larga); si no, "".
func plausibleEmail(e string) string {
	if len(e) > maxEmail || strings.Count(e, "@") != 1 || strings.HasPrefix(e, "@") || strings.HasSuffix(e, "@") ||
		strings.ContainsFunc(e, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return ""
	}
	return e
}

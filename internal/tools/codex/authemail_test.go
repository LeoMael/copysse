package codex

import (
	"encoding/base64"
	"path/filepath"
	"testing"

	"copysse/internal/domain"
)

// jwtWith es un id_token (sin firma válida) con el payload dado.
func jwtWith(payload string) string {
	return "eyJhbGciOiJub25lIn0." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".firma"
}

func authWithIDToken(tok string) string {
	return `{"tokens":{"id_token":"` + tok + `","access_token":"a","refresh_token":"r"}}`
}

func TestPayloadEmail(t *testing.T) {
	tool := &Tool{}
	p := domain.SecretPayload{Mode: domain.AuthCreds, Data: authWithIDToken(jwtWith(`{"email":"yo@ejemplo.com"}`))}
	if got := tool.PayloadEmail(p); got != "yo@ejemplo.com" {
		t.Errorf("email = %q", got)
	}
	bad := map[string]string{
		"modo token":    "",
		"sin tokens":    `{"OPENAI_API_KEY":"sk"}`,
		"jwt roto":      authWithIDToken("no.es-base64!.x"),
		"sin email":     authWithIDToken(jwtWith(`{"sub":"x"}`)),
		"email raro":    authWithIDToken(jwtWith(`{"email":"a b@c"}`)),
		"dos arrobas":   authWithIDToken(jwtWith(`{"email":"a@b@c"}`)),
		"no es JSON":    "{",
		"dos segmentos": authWithIDToken("a.b"),
	}
	for name, data := range bad {
		q := domain.SecretPayload{Mode: domain.AuthCreds, Data: data}
		if name == "modo token" {
			q = domain.SecretPayload{Mode: domain.AuthToken, Data: p.Data}
		}
		if got := tool.PayloadEmail(q); got != "" {
			t.Errorf("%s: email = %q", name, got)
		}
	}
}

func TestAccountEmail(t *testing.T) {
	home := t.TempDir()
	if got := accountEmail(home); got != "" {
		t.Errorf("sin auth.json: %q", got)
	}
	write(t, authPath(home), authWithIDToken(jwtWith(`{"email":"yo@ejemplo.com"}`)))
	if got := accountEmail(home); got != "yo@ejemplo.com" {
		t.Errorf("email = %q", got)
	}
	write(t, filepath.Join(home, ConfigFile), "cli_auth_credentials_store = \"keyring\"\n")
	if got := accountEmail(home); got != "" {
		t.Errorf("con llavero, auth.json no vale: %q", got)
	}
}

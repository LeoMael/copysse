package agy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

const tokenFile = "antigravity-oauth-token"

// Status only inspects this account's file. It never falls back to the
// machine keyring, and does not claim the server accepted the credential.
func (t *Tool) Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error) {
	if err := ctx.Err(); err != nil {
		return domain.AuthStatus{}, err
	}
	if acc.IsMain() {
		return domain.AuthStatus{Detail: "La cuenta principal usa el inicio de sesión nativo de agy; crea una cuenta adicional para aislarla."}, nil
	}
	p := filepath.Join(acc.Home, "antigravity-cli", tokenFile)
	fi, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return domain.AuthStatus{Verified: true, Detail: "Sin sesión; inicia sesión en esta cuenta."}, nil
	}
	if err != nil {
		return domain.AuthStatus{}, fmt.Errorf("comprobar credenciales de agy: %w", err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > 1<<20 {
		return domain.AuthStatus{}, errors.New("el archivo de credenciales de agy no es un archivo regular válido")
	}
	f, err := os.Open(p)
	if err != nil {
		return domain.AuthStatus{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return domain.AuthStatus{}, err
	}
	return storedStatus(b)
}

func storedStatus(b []byte) (domain.AuthStatus, error) {
	var doc map[string]json.RawMessage
	if len(b) > 1<<20 || json.Unmarshal(b, &doc) != nil || doc == nil {
		return domain.AuthStatus{}, errors.New("las credenciales guardadas de agy no tienen un formato válido")
	}
	// The CLI stores an OAuth token with optional profile metadata.
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	raw := b
	for _, key := range []string{"token", "Token"} {
		if v, ok := doc[key]; ok {
			raw = v
			break
		}
	}
	if json.Unmarshal(raw, &tok) != nil || (tok.AccessToken == "" && tok.RefreshToken == "") {
		return domain.AuthStatus{}, errors.New("no hay un token OAuth reconocible en la cuenta de agy; vuelve a iniciar sesión")
	}
	var email string
	_ = json.Unmarshal(doc["id_token_email"], &email)
	return domain.AuthStatus{Verified: true, LoggedIn: true, FormatOnly: true, Method: "Google", Email: domain.PlausibleEmail(email), Detail: "Credenciales guardadas en esta cuenta; pendientes de comprobar con Google."}, nil
}

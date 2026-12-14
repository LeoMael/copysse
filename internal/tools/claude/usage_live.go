package claude

// Lo que le queda a una cuenta, preguntado en vivo (app.UsageProber): lo
// mismo que hace Claude Code en /usage, GET /api/oauth/usage con el token de
// acceso de la sesión de la cuenta. No gasta turnos ni tokens, y no escribe
// nada: ni en la carpeta de la cuenta ni en sus credenciales.
//
// Si el token de acceso caducó, NO se renueva: el refreshToken es de un solo
// uso y renovarlo aquí dejaría fuera a Claude Code (y al otro equipo, si la
// sesión se copió). Se pide abrir claude en esa cuenta y volver a consultar.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"copysse/internal/domain"
)

// usageURL es el mismo punto que usa Claude Code para sus límites.
const usageURL = "https://api.anthropic.com/api/oauth/usage"

// oauthBeta es la cabecera anthropic-beta que exige ese punto.
const oauthBeta = "oauth-2025-04-20"

const (
	probeTimeout = 20 * time.Second
	// maxUsageBody es lo más que se lee de la respuesta.
	maxUsageBody = 1 << 20
	// expirySlack: un token que caduca antes de este margen ya no se usa.
	expirySlack = 30 * time.Second
)

// ErrSessionExpired: la sesión guardada de la cuenta caducó y copysse no la
// renueva (lo hace Claude Code al abrirse).
var ErrSessionExpired = errors.New("la sesión guardada de Claude caducó: abre claude en esa cuenta (basta con abrirlo) " +
	"y vuelve a consultar. copysse no la renueva para no dejar fuera a Claude Code")

// usageHTTP hace la petición (las pruebas lo cambian).
type usageHTTP func(req *http.Request) (*http.Response, error)

var defaultUsageHTTP usageHTTP = (&http.Client{Timeout: probeTimeout}).Do

// ProbeUsage pregunta al servidor de Claude cuánto le queda a la cuenta.
func (t *Tool) ProbeUsage(ctx context.Context, acc domain.Account) (domain.Usage, error) {
	tok, err := t.probeToken(ctx, acc)
	if err != nil {
		return domain.Usage{}, err
	}
	body, err := t.fetchUsage(ctx, tok)
	if err != nil {
		return domain.Usage{}, err
	}
	return parseLiveUsage(body, t.now())
}

// probeToken es el token de acceso de la sesión de la cuenta o, si no tiene
// sesión de claude.ai, la llave de acceso que guarda copysse.
func (t *Tool) probeToken(ctx context.Context, acc domain.Account) (string, error) {
	data, _, credErr := t.readCredentials(ctx, acc.Home)
	if credErr == nil {
		return accessToken(data, t.now())
	}
	if t.opt.Tokens != nil {
		if has, err := t.opt.Tokens.HasToken(ctx, domain.ToolClaude, accountName(acc)); err == nil && has {
			return t.opt.Tokens.Token(ctx, domain.ToolClaude, accountName(acc))
		}
	}
	return "", credErr
}

// accessToken saca el token de {"claudeAiOauth":{…}} si sigue vigente.
func accessToken(data []byte, now time.Time) (string, error) {
	var c credsShape
	if json.Unmarshal(data, &c) != nil || c.ClaudeAiOauth == nil || c.ClaudeAiOauth.AccessToken == "" {
		return "", errors.New("las credenciales de la cuenta no tienen sesión de claude.ai")
	}
	if exp, ok := expiresAt(c.ClaudeAiOauth.ExpiresAt); ok && !now.Add(expirySlack).Before(exp) {
		return "", ErrSessionExpired
	}
	return c.ClaudeAiOauth.AccessToken, nil
}

// expiresAt lee expiresAt (milisegundos, como número o como texto).
func expiresAt(raw json.RawMessage) (time.Time, bool) {
	var ms int64
	if json.Unmarshal(raw, &ms) != nil {
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return time.Time{}, false
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return time.Time{}, false
		}
		ms = n
	}
	if ms <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(ms), true
}

// fetchUsage hace la petición. Los errores nunca llevan el token.
func (t *Tool) fetchUsage(ctx context.Context, tok string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, usageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("anthropic-beta", oauthBeta)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "copysse")
	do := t.usageHTTP
	if do == nil {
		do = defaultUsageHTTP
	}
	resp, err := do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("el servidor de Claude no respondió a tiempo")
		}
		return nil, errors.New("no se pudo contactar con el servidor de Claude (¿hay conexión?)")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxUsageBody))
	if err != nil {
		return nil, errors.New("la respuesta del servidor de Claude se cortó")
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, ErrSessionExpired
	case resp.StatusCode == http.StatusForbidden:
		return nil, errors.New("el servidor de Claude no deja ver los límites con esta sesión " +
			"(la llave de acceso de larga duración no sirve para esto: hace falta la sesión de claude.ai)")
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, errors.New("el servidor de Claude pide esperar un poco antes de volver a consultar")
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("el servidor de Claude respondió %d al preguntar los límites", resp.StatusCode)
	}
	return body, nil
}

// parseLiveUsage lee {"five_hour":{"utilization":…,"resets_at":…},…}: el
// mismo formato que Claude Code guarda en cachedUsageUtilization.
func parseLiveUsage(body []byte, now time.Time) (domain.Usage, error) {
	var m map[string]json.RawMessage
	if json.Unmarshal(body, &m) != nil {
		return domain.Usage{}, errors.New("el servidor de Claude respondió algo que no se entiende")
	}
	u := domain.Usage{ReadAt: now}
	for _, w := range usageWindows {
		if win, ok := usageWindow(m[w.key]); ok {
			win.Kind, win.Scope, win.Minutes = w.kind, w.scope, w.mins
			u.Windows = append(u.Windows, win)
		}
	}
	if len(u.Windows) == 0 {
		return domain.Usage{}, errors.New("el servidor de Claude no dio ningún límite para esta cuenta")
	}
	return u, nil
}

func (t *Tool) now() time.Time {
	if t.clock != nil {
		return t.clock()
	}
	return time.Now()
}

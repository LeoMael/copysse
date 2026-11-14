package codex

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// maxStatusText limita el texto de Codex que se guarda en AuthStatus.Detail.
const maxStatusText = 500

// Status ejecuta `codex login status` con CODEX_HOME de la cuenta (Codex
// escribe el estado en stderr). Código 0: con sesión. Código 1 y "Not
// logged in": sin sesión (no es error). Cualquier otra cosa (p. ej.
// config.toml inválido) es un error con Verified=false. Codex enmascara las
// claves de API en esta salida.
func (t *Tool) Status(ctx context.Context, acc domain.Account) (domain.AuthStatus, error) {
	res, err := t.run(ctx, acc.Home, "login", "status")
	if err != nil {
		return domain.AuthStatus{}, err
	}
	msg := statusText(res.stderr + "\n" + res.stdout)
	st := domain.AuthStatus{Detail: msg}
	switch {
	case res.code == 0:
		st.Verified, st.LoggedIn, st.Method = true, true, loginMethod(msg)
		st.Email = accountEmail(acc.Home)
	case res.code == 1 && strings.Contains(strings.ToLower(msg), "not logged in"):
		st.Verified = true
	default:
		if msg == "" {
			msg = "sin detalles"
		}
		return st, fmt.Errorf("`codex login status` terminó con código %d: %s", res.code, msg)
	}
	return st, nil
}

// statusText limpia la salida: quita los avisos "WARNING:" de Codex, sanea
// cada línea y recorta.
func statusText(s string) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "WARNING:") {
			continue
		}
		lines = append(lines, text.Sanitize(l))
	}
	return text.Trunc(strings.Join(lines, "\n"), maxStatusText)
}

// loginMethod extrae el método de "Logged in using ChatGPT" o "Logged in
// using an API key - sk-…".
func loginMethod(msg string) string {
	first, _, _ := strings.Cut(msg, "\n")
	_, after, ok := strings.Cut(strings.ToLower(first), "logged in using ")
	switch {
	case !ok:
		return ""
	case strings.HasPrefix(after, "chatgpt"):
		return "ChatGPT"
	case strings.Contains(after, "api key"):
		return "api key"
	}
	return text.Trunc(after, 40)
}

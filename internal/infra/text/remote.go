package text

import (
	"net/url"
	"strings"
)

// StripRemoteCredentials quita de un remoto git el usuario y la contraseña o
// el token (https://token@host/…, https://usuario:clave@host/…). Con la forma
// usuario@host:ruta, sin esquema, solo quita lo que va tras «:» en la parte
// del usuario (usuario:clave@host:ruta), que no es la sintaxis de git pero
// podría llevar un secreto. Pura: sin E/S (auditoría M1 de la fase 2).
func StripRemoteCredentials(remote string) string {
	r := strings.TrimSpace(remote)
	if r == "" {
		return r
	}
	if u, err := url.Parse(r); err == nil && u.Scheme != "" && u.Host != "" {
		if u.User == nil {
			return r
		}
		u.User = nil
		return u.String()
	}
	at := strings.LastIndex(r, "@")
	if at < 0 {
		return r
	}
	if user := r[:at]; strings.Contains(user, ":") {
		return r[at+1:]
	}
	return r
}

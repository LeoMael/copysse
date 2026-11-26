package remote

import (
	"os"
	"strings"

	"copysse/internal/infra/sys"
)

// envAllow son las únicas variables del entorno que recibe ssh: las que
// necesita para encontrar su configuración, el agente y las llaves (también
// Kerberos y FIDO), pedir una frase con askpass en un escritorio y, en
// Windows, funcionar. Todo lo demás (llaves de API, tokens de las
// herramientas…) se queda en este proceso: con un SendEnv en la
// configuración de ssh llegaría al servidor. "LC_" vale como prefijo.
var envAllow = []string{
	"HOME", "USER", "LOGNAME", "PATH", "SHELL", "TMPDIR", "TERM", "LANG", "LANGUAGE", "LC_",
	"SSH_AUTH_SOCK", "SSH_ASKPASS", "SSH_ASKPASS_REQUIRE", "SSH_SK_PROVIDER", "KRB5CCNAME",
	"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS",
	"SYSTEMROOT", "WINDIR", "SYSTEMDRIVE", "USERPROFILE", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA",
	"PROGRAMDATA", "TEMP", "TMP", "PATHEXT", "COMSPEC", "USERNAME", "USERDOMAIN", "COMPUTERNAME", "OS",
}

// allowedEnv deja de env solo las variables de envAllow (sin distinguir
// mayúsculas, como Windows).
func allowedEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if envAllowed(k) {
			out = append(out, kv)
		}
	}
	return out
}

func envAllowed(k string) bool {
	for _, a := range envAllow {
		if prefix := strings.HasSuffix(a, "_"); prefix && len(k) > len(a) && strings.EqualFold(k[:len(a)], a) ||
			!prefix && strings.EqualFold(k, a) {
			return true
		}
	}
	return false
}

// withAllowedEnv es r con el entorno heredado reducido a envAllow.
func withAllowedEnv(r sys.Runner) sys.Runner {
	base := r.Environ
	if base == nil {
		base = os.Environ
	}
	r.Environ = func() []string { return allowedEnv(base()) }
	return r
}

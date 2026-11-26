package remote

import (
	"os"
	"strings"

	"copysse/internal/infra/sys"
)

// envAllow son las únicas variables del entorno que recibe ssh: las que
// necesita para encontrar su configuración, el agente y las llaves (también
// Kerberos y FIDO), pedir una frase con askpass en un escritorio, funcionar
// en Windows y, en un ProxyCommand, salir por un proxy o llegar por AWS SSM
// o gcloud IAP (los perfiles, la región, la configuración). Todo lo demás
// (llaves de API, tokens de las herramientas…) se queda en este proceso: con
// un SendEnv en la configuración de ssh llegaría al servidor. Las que acaban
// en "_" valen como prefijo.
var envAllow = []string{
	"HOME", "USER", "LOGNAME", "PATH", "SHELL", "TMPDIR", "TERM", "LANG", "LANGUAGE", "LC_",
	"SSH_AUTH_SOCK", "SSH_ASKPASS", "SSH_ASKPASS_REQUIRE", "SSH_SK_PROVIDER", "KRB5CCNAME",
	"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS",
	"SYSTEMROOT", "WINDIR", "SYSTEMDRIVE", "USERPROFILE", "HOMEDRIVE", "HOMEPATH", "APPDATA", "LOCALAPPDATA",
	"PROGRAMDATA", "TEMP", "TMP", "PATHEXT", "COMSPEC", "USERNAME", "USERDOMAIN", "COMPUTERNAME", "OS",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY", "AWS_", "CLOUDSDK_",
}

// envSecretWords: aunque esté en envAllow, nunca pasa una variable cuyo
// nombre dice que es un secreto: las llaves de AWS en el entorno
// (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_SESSION_TOKEN) son también
// las de Claude Code con Bedrock (con AWS_BEARER_TOKEN_BEDROCK), y con un
// SendEnv llegarían al servidor. Un ProxyCommand de la nube las toma de su
// perfil (~/.aws, ~/.config/gcloud), que sí llega: HOME, AWS_PROFILE,
// AWS_CONFIG_FILE, CLOUDSDK_CONFIG…
var envSecretWords = []string{"SECRET", "TOKEN", "PASSWORD", "ACCESS_KEY"}

// allowedEnv deja de env solo las variables de envAllow (sin distinguir
// mayúsculas, como Windows) que no son secretos.
func allowedEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if envAllowed(k) && !envSecret(k) {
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

func envSecret(k string) bool {
	k = strings.ToUpper(k)
	for _, w := range envSecretWords {
		if strings.Contains(k, w) {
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

package askpass

import (
	"regexp"
	"strings"
)

// HostKey es la huella de un servidor que ssh aún no conoce.
type HostKey struct {
	Host        string // como lo nombra ssh: «nombre (ip)»
	Type        string // ED25519, ECDSA…
	Fingerprint string // SHA256:…
}

// Tipos de pregunta.
type kind int

const (
	kindOther kind = iota
	kindPassword
	kindKeyPassphrase
	kindHostKey
)

type question struct {
	kind kind
	dest string // usuario@host, de una contraseña
	path string // de la frase de una llave
	host HostKey
}

var (
	passwordRe = regexp.MustCompile(`^([^\s@]+@\S+)'s password: ?$`)
	// Teclado interactivo: ssh pone delante (usuario@host) y el resto lo
	// escribe el servidor. Solo vale la pregunta de la contraseña de siempre:
	// ni un segundo factor ni una contraseña nueva.
	interactiveRe = regexp.MustCompile(`^\(([^\s@]+@[^\s)]+)\) (.*)$`)
	plainPassRe   = regexp.MustCompile(`(?i)^\s*(?:password|contraseña|passwort|mot de passe|senha)(?: for \S+)?\s*:\s*$`)
	keyPassRe     = regexp.MustCompile(`^Enter passphrase for (?:key )?'?(.+?)'?: ?$`)
	hostRe        = regexp.MustCompile(`^The authenticity of host '([^'\n]{1,400})' can't be established\.`)
	hostPrintRe   = regexp.MustCompile(`(?m)^(\S{1,32}) key fingerprint is:? (SHA256:[A-Za-z0-9+/]{43})\.?$`)
)

// classify dice qué pregunta ssh.
func classify(prompt string) question {
	if m := passwordRe.FindStringSubmatch(prompt); m != nil {
		return question{kind: kindPassword, dest: m[1]}
	}
	if m := interactiveRe.FindStringSubmatch(prompt); m != nil {
		if plainPassRe.MatchString(m[2]) {
			return question{kind: kindPassword, dest: m[1]}
		}
		return question{}
	}
	if m := keyPassRe.FindStringSubmatch(prompt); m != nil {
		return question{kind: kindKeyPassphrase, path: m[1]}
	}
	h, p := hostRe.FindStringSubmatch(prompt), hostPrintRe.FindAllStringSubmatch(prompt, -1)
	if h != nil && len(p) == 1 && strings.Contains(prompt, "Are you sure you want to continue connecting") {
		return question{kind: kindHostKey, host: HostKey{Host: h[1], Type: p[0][1], Fingerprint: p[0][2]}}
	}
	return question{}
}

// sameDest compara usuario@host de la pregunta con el destino final (ssh
// antiguos recortan el usuario a 30 letras y el equipo a 128).
func sameDest(got, user, host string) bool {
	if user == "" || host == "" {
		return false
	}
	return strings.EqualFold(got, user+"@"+host) || strings.EqualFold(got, cut(user, 30)+"@"+cut(host, 128))
}

// sameKey compara la ruta de la pregunta (recortada a 100) con las del destino.
func sameKey(got string, paths []string) bool {
	for _, p := range paths {
		if p != "" && (got == p || got == cut(p, 100)) {
			return true
		}
	}
	return false
}

func cut(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

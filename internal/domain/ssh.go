package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// SSHHost es un alias de ~/.ssh/config, resuelto con `ssh -G` si se pudo.
type SSHHost struct {
	Alias     string   // tal cual en «Host» (sin comodines ni «!»)
	User      string   // "" si no se sabe
	HostName  string   // "" si no se sabe
	Port      int      // 0 si no se sabe
	Identity  []string // IdentityFile, rutas absolutas
	ProxyJump string   // "" = directo
	// Resolved: false si hay «Match exec» o ssh -G falló; entonces los campos
	// salen del propio bloque Host.
	Resolved bool
}

// LocalKey es una llave privada de ~/.ssh. De la privada nunca se lee más
// que la cabecera.
type LocalKey struct {
	Path        string // la privada, absoluta
	Name        string // nombre del archivo
	Type        string // ssh-ed25519, ecdsa-sha2-nistp256… ("" sin .pub)
	Fingerprint string // SHA256:… de la .pub ("" sin .pub)
	Dedicated   bool   // es ~/.ssh/copysse_ed25519
}

// ConnState es el estado de la conexión de este equipo con un servidor.
type ConnState string

const (
	// ConnConnected: hay una conexión maestra viva (ssh -O check).
	ConnConnected ConnState = "connected"
	// ConnClosed: no la hay; la próxima orden conecta (con llave) o pide la
	// contraseña.
	ConnClosed ConnState = "closed"
	// ConnUnknown: Windows (sin multiplexado) o no se pudo mirar.
	ConnUnknown ConnState = "unknown"
)

// Confirmaciones y elecciones al conectar.
const (
	// ConfirmInstallKey: añadir la llave a authorized_keys del servidor.
	ConfirmInstallKey = "install_key"
	// ConfirmHostKey: aceptar la huella de un servidor nuevo (peligro).
	ConfirmHostKey = "host_key"
	// ChoiceForgetKeys: al olvidar un servidor, qué hacer con las llaves de
	// sus workspaces en este equipo.
	ChoiceForgetKeys = "forget_keys"
)

// WarnDefaultPinned: otro servidor sigue fijado como el de por defecto.
const WarnDefaultPinned = "default_pinned"

var fingerprintRe = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

// ValidFingerprint es la forma de una huella de ssh (SHA256 en base64).
func ValidFingerprint(s string) error {
	if !fingerprintRe.MatchString(s) {
		return fmt.Errorf("huella no válida %q: es SHA256: y 43 letras", s)
	}
	return nil
}

// ValidPort: 0 (el de ssh) o 1–65535.
func ValidPort(p int) error {
	if p < 0 || p > 65535 {
		return fmt.Errorf("puerto no válido: %d", p)
	}
	return nil
}

// ServerNameFor es un nombre de servidor válido a partir de un equipo o de
// un alias de ssh (sin usuario; de un equipo con puntos, la primera parte,
// salvo que sea una IP).
func ServerNameFor(host string) string {
	host = strings.ToLower(strings.Trim(host[strings.LastIndex(host, "@")+1:], "[]"))
	if i := strings.IndexByte(host, '.'); i > 0 && strings.Trim(host, "0123456789.") != "" {
		host = host[:i]
	}
	var b strings.Builder
	for _, r := range host {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('-')
	}
	n := strings.Trim(b.String(), "-")
	if len(n) > 32 {
		n = strings.Trim(n[:32], "-")
	}
	if n == "" {
		return "servidor"
	}
	return n
}

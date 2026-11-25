package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Server es un servidor SSH propio registrado en este equipo
// (docs/SERVIDOR.md §6). No lleva secretos: el acceso lo da ssh.
type Server struct {
	Name    string `json:"name"`
	Target  string `json:"target"`            // usuario@host o alias de ~/.ssh/config
	HubDir  string `json:"hub_dir,omitempty"` // "" = DefaultHubDir
	Bin     string `json:"bin,omitempty"`     // copysse allí ("" = "copysse")
	Default bool   `json:"default,omitempty"`
	// Identity es la llave privada ssh de este equipo para el servidor
	// (la de `server setup`); "" = las de ssh por defecto.
	Identity string `json:"identity,omitempty"`
}

// DefaultHubDir es la carpeta del almacén en el servidor, relativa a su $HOME.
const DefaultHubDir = "~/.copysse-hub"

// PersonalSpace es el espacio de cada servidor que no se comparte.
const PersonalSpace = "personal"

// Tipos de espacio (space.json).
const (
	SpacePersonal = "personal"
	SpaceTeam     = "team"
)

var (
	serverNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	spaceNameRe  = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
	sshTargetRe  = regexp.MustCompile(`^[A-Za-z0-9_.@%\[\]:-]{1,255}$`)
	hubDirRe     = regexp.MustCompile(`^[A-Za-z0-9_./~-]{1,200}$`)
)

// ValidServerName exige minúsculas, dígitos y '-' (máx. 32), empezando
// por letra o dígito: es nombre de carpeta local.
func ValidServerName(s string) error {
	if !serverNameRe.MatchString(s) {
		return fmt.Errorf("nombre de servidor no válido %q: usa minúsculas, dígitos y '-' (máx. 32)", s)
	}
	return nil
}

// ValidSpaceName es la forma de un espacio: [a-z0-9-]{1,32}.
func ValidSpaceName(s string) error {
	if !spaceNameRe.MatchString(s) {
		return fmt.Errorf("nombre de espacio no válido %q: usa minúsculas, dígitos y '-' (máx. 32)", s)
	}
	return nil
}

// ValidSSHTarget rechaza un destino que ssh podría leer como opción o que
// trae caracteres que el shell interpretaría.
func ValidSSHTarget(s string) error {
	if s == "" || s[0] == '-' || !sshTargetRe.MatchString(s) {
		return fmt.Errorf("destino ssh no válido: %q (usa usuario@host o un alias de ~/.ssh/config)", s)
	}
	return nil
}

// tmpRoots son carpetas compartidas donde nunca va el almacén.
var tmpRoots = []string{"/tmp", "/var/tmp", "/dev/shm"}

// ValidHubDir valida la carpeta del almacén: relativa al $HOME del servidor,
// con "~/" o absoluta; sin "..", sin opciones y nunca en una carpeta temporal
// compartida (docs/SERVIDOR.md §10: nada en /tmp).
func ValidHubDir(s string) error {
	if s == "" || s[0] == '-' || !hubDirRe.MatchString(s) {
		return fmt.Errorf("carpeta del almacén no válida: %q", s)
	}
	for _, part := range strings.Split(s, "/") {
		if part == ".." {
			return fmt.Errorf("carpeta del almacén no válida (sin ..): %q", s)
		}
	}
	if s == "~" || s == "/" || s == "." {
		return fmt.Errorf("el almacén necesita una carpeta propia, no %q", s)
	}
	for _, t := range tmpRoots {
		if s == t || strings.HasPrefix(s, t+"/") {
			return fmt.Errorf("el almacén no puede estar en %s: es una carpeta compartida", t)
		}
	}
	return nil
}

// Hub es la carpeta del almacén (HubDir o la de por defecto).
func (s Server) Hub() string {
	if s.HubDir == "" {
		return DefaultHubDir
	}
	return s.HubDir
}

// Validate comprueba nombre, destino y carpeta del almacén.
func (s Server) Validate() error {
	if err := ValidServerName(s.Name); err != nil {
		return err
	}
	if err := ValidSSHTarget(s.Target); err != nil {
		return err
	}
	if err := ValidHubDir(s.Hub()); err != nil {
		return err
	}
	return ValidIdentityPath(s.Identity)
}

// ValidIdentityPath: una ruta absoluta sin caracteres de control ("" vale).
func ValidIdentityPath(p string) error {
	if p == "" {
		return nil
	}
	if strings.ContainsAny(p, "\x00\r\n") || !(strings.HasPrefix(p, "/") || (len(p) > 2 && p[1] == ':')) {
		return fmt.Errorf("ruta de llave ssh no válida: %q (tiene que ser absoluta)", p)
	}
	return nil
}

var unixUserRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

// ValidUnixUser es la forma de un usuario del servidor (useradd).
func ValidUnixUser(s string) error {
	if !unixUserRe.MatchString(s) {
		return fmt.Errorf("usuario no válido %q: minúsculas, dígitos, '_' y '-' (máx. 32)", s)
	}
	return nil
}

// SpaceInfo es lo que el servidor sabe de un espacio (space.json; sin secretos).
type SpaceInfo struct {
	Name      string
	Kind      string
	Recipient string // destinatario age X25519 (público)
	CreatedAt time.Time
}

// HubHead es lo que apunta HEAD: la revisión del índice y el sha256 del
// índice cifrado.
type HubHead struct {
	Rev int
	SHA string
}

var (
	sha256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	credObjRe = regexp.MustCompile(`^[0-9]{1,12}-[0-9a-f]{64}\.age$`)
)

// ValidObject dice si s es el nombre de un objeto (sha256 en hexadecimal).
func ValidObject(s string) bool { return sha256Re.MatchString(s) }

// ValidCredObject dice si s es el nombre de una entrega de cuenta:
// "<caducidad unix>-<sha256>.age".
func ValidCredObject(s string) bool { return credObjRe.MatchString(s) }

// CredObjectName es el nombre de una entrega en credenciales/.
func CredObjectName(expires time.Time, sha string) string {
	return fmt.Sprintf("%d-%s.age", expires.Unix(), sha)
}

// Límites de caducidad de una entrega de cuenta (docs/SERVIDOR.md §13.3).
const (
	MinDeliveryTTL     = time.Hour
	MaxDeliveryTTL     = 7 * 24 * time.Hour
	DefaultDeliveryTTL = 24 * time.Hour
)

// ErrDeliveryTTL: la caducidad pedida está fuera de 1 h–7 d.
var ErrDeliveryTTL = errors.New("--ttl debe estar entre 1h y 168h (7 días)")

// ValidDeliveryTTL comprueba los límites de --ttl.
func ValidDeliveryTTL(d time.Duration) error {
	if d < MinDeliveryTTL || d > MaxDeliveryTTL {
		return ErrDeliveryTTL
	}
	return nil
}

// Confirmaciones del servidor. Las de peligro necesitan --accept.
const (
	ConfirmHubPush = "hub_push" // subir conversaciones
	ConfirmHubPull = "hub_pull" // instalar conversaciones bajadas
	// ConfirmAccountShare: dejar la sesión de una cuenta en el servidor o
	// instalarla desde él (peligro).
	ConfirmAccountShare = "account_share"
	// ConfirmKeepDelivery: --keep deja la entrega para varios equipos (peligro).
	ConfirmKeepDelivery = "keep_delivery"
	// ConfirmCredsShared: la entrega es "Copiar mi sesión" (peligro).
	ConfirmCredsShared = "creds_shared"
	// ConfirmPurge: borrar el almacén entero del servidor (peligro).
	ConfirmPurge = "purge"
	// ConfirmFixPerms: corregir los permisos del almacén en el servidor.
	ConfirmFixPerms = "fix_perms"
)

// WarnForked: un chat se separó y se guardó como rama (código 0).
const WarnForked = "forked"

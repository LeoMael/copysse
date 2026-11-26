package app

import (
	"context"

	"copysse/internal/domain"
)

// SSHKey es una llave ssh de este equipo: la pública (sin comentario) y la
// ruta de la privada.
type SSHKey struct {
	Public  string // "ssh-ed25519 AAAA…"
	Private string // ruta absoluta ("" si solo está la pública)
	Path    string // archivo .pub
}

// LocalSSHKeys busca y crea llaves ssh de este equipo (infra/remote).
type LocalSSHKeys interface {
	// FindKey usa path (pública o privada) o, si es "", la dedicada de
	// copysse y después las de ssh por defecto. nil si no hay ninguna.
	FindKey(ctx context.Context, path string) (*SSHKey, error)
	// CreateKey crea la llave ed25519 dedicada ~/.ssh/copysse_ed25519.
	CreateKey(ctx context.Context) (*SSHKey, error)
}

// Formas de hacerse root en el servidor (ServerProvisioner.SudoMode).
const (
	SudoRoot     = "root"     // el administrador ya es root
	SudoNoPasswd = "nopasswd" // sudo sin contraseña
	SudoPassword = "password" // sudo con contraseña (se pide aquí y va por stdin)
	SudoNone     = "none"     // no hay sudo
)

// ProvisionRequest es lo que hace `server setup` como root en el servidor.
type ProvisionRequest struct {
	User      string
	PublicKey string
	HubDir    string // relativa a la carpeta del usuario
	Sudo      string // SudoRoot, SudoNoPasswd o SudoPassword
	// Adopt deja usar una cuenta que ya existe y no creó copysse (--adopt):
	// se marca como suya si no tiene contraseña ni forma de hacerse root.
	Adopt bool
	// Team prepara el usuario del grupo (User = copysse-<grupo>): instala la
	// puerta (la orden forzada) y añade la llave de Member limitada a ella,
	// o con Remove la quita (PublicKey vacía).
	Team   string
	Member string
	Remove bool
}

// ProvisionFacts es lo que el servidor dice que hizo.
type ProvisionFacts struct {
	Created        bool   // el usuario no existía
	Adopted        bool   // existía, no era de copysse y se adoptó (--adopt)
	KeyAdded       bool   // la llave no estaba en authorized_keys
	PasswordLocked bool   // no se puede entrar con contraseña
	HasSudo        bool   // el usuario sigue pudiendo hacerse root: Setup no lo registra
	Linger         string // on, failed o na (sin loginctl)
	Home           string
	Shell          string
	// En un grupo: si se quitó el miembro, cuántos quedan y cuántas líneas
	// ajenas a la puerta se quitaron de authorized_keys.
	Removed bool
	Members int
	Dropped int
	// Uncut: al quitar un miembro no se pudieron cortar las sesiones
	// abiertas del usuario del grupo (sin pkill ni ps -u).
	Uncut bool
}

// ServerProvisioner prepara el usuario dedicado (infra/hub).
type ServerProvisioner interface {
	SudoMode(ctx context.Context, admin domain.Server) (string, error)
	// Provision crea o repara el usuario; con SudoPassword, pass va por la
	// entrada estándar de ssh a `sudo -S` (nunca en argv ni en el entorno).
	// Una cuenta ajena da ErrForeignUser (sin Adopt) y una que nunca puede
	// ser la dedicada, ErrUnsafeUser; en los dos casos no se toca nada,
	// salvo con ErrStillRoot: la de copysse sigue pudiendo hacerse root
	// después de quitarle los grupos, y no recibe la llave.
	Provision(ctx context.Context, admin domain.Server, req ProvisionRequest, pass string) (*ProvisionFacts, error)
	// Describe es la orden que se ejecutará como root, para mostrarla.
	Describe(admin domain.Server, req ProvisionRequest) string
}

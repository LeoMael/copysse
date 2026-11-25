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
}

// ProvisionFacts es lo que el servidor dice que hizo.
type ProvisionFacts struct {
	Created        bool   // el usuario no existía
	KeyAdded       bool   // la llave no estaba en authorized_keys
	PasswordLocked bool   // no se puede entrar con contraseña
	HasSudo        bool   // el usuario sigue pudiendo usar sudo (peligro)
	Linger         string // on, failed o na (sin loginctl)
	Home           string
	Shell          string
}

// ServerProvisioner prepara el usuario dedicado (infra/hub).
type ServerProvisioner interface {
	SudoMode(ctx context.Context, admin domain.Server) (string, error)
	// Provision crea o repara el usuario; con SudoPassword, pass va por la
	// entrada estándar de ssh a `sudo -S` (nunca en argv ni en el entorno).
	Provision(ctx context.Context, admin domain.Server, req ProvisionRequest, pass string) (*ProvisionFacts, error)
	// Describe es la orden que se ejecutará como root, para mostrarla.
	Describe(admin domain.Server, req ProvisionRequest) string
}

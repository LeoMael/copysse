package app

import (
	"context"

	"copysse/internal/domain"
)

// Frases que se piden al conectar (Passphrases): ninguna se guarda ni pasa
// la regla de fortaleza.
const (
	PassSSH    = "ssh_password"       // la contraseña del usuario del servidor
	PassSSHKey = "ssh_key_passphrase" // la de la llave ssh de este equipo
)

// SSHOffer es lo que se le puede contestar a ssh mientras conecta.
type SSHOffer struct {
	Password      []byte
	KeyPassphrase []byte
	HostKeys      []string // huellas nuevas que la persona ya aceptó
}

// SSHPasswords deja una oferta lista para las conexiones con s: ssh la pide
// por askpass (infra/askpass) y nunca pasa por argv ni por el entorno.
// También vale vacía: así se sabe qué pregunta ssh (una huella nueva, la
// contraseña). release la borra y cierra el canal; hay que llamarlo siempre.
type SSHPasswords interface {
	Offer(ctx context.Context, s domain.Server, o SSHOffer) (release func(), err error) // ErrAskpassUnsupported
}

// SSHConnections mira y cierra la conexión maestra de un servidor (sin red).
type SSHConnections interface {
	State(ctx context.Context, s domain.Server) domain.ConnState
	Disconnect(ctx context.Context, s domain.Server) (wasConnected bool, err error)
}

// SSHConfigHosts lista los alias de ~/.ssh/config (y sus Include) y dice a
// dónde lleva un destino. No conecta con nadie.
type SSHConfigHosts interface {
	Hosts(ctx context.Context) ([]domain.SSHHost, error)
	// ResolveTarget es a dónde lleva s según ssh -G; false si no se pudo.
	ResolveTarget(ctx context.Context, s domain.Server) (domain.SSHHost, bool)
}

// SSHKeyLister lista las llaves privadas de ~/.ssh (remote.Keys) y su carpeta.
type SSHKeyLister interface {
	ListKeys(ctx context.Context) (dir string, keys []domain.LocalKey, err error)
}

// KeyInstaller añade una llave pública al usuario del servidor (infra/hub).
type KeyInstaller interface {
	// InstallKey añade public a ~/.ssh/authorized_keys, sin tocar las demás;
	// restricted le quita los reenvíos (restrict,pty). added es false si ya estaba.
	InstallKey(ctx context.Context, s domain.Server, public string, restricted bool) (added bool, err error)
	// CheckKey entra solo con la llave s.Identity, con una conexión nueva.
	CheckKey(ctx context.Context, s domain.Server) error
}

// ServerMemory recuerda el último servidor usado. Es opcional: se descubre
// en el ServerRepo.
type ServerMemory interface {
	LastUsed(ctx context.Context) (string, error) // "" si no hay
	SetLastUsed(ctx context.Context, name string) error
}

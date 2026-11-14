package app

import (
	"time"
)

// AccountsDeps son las dependencias de Accounts. Todas son obligatorias
// salvo Clock (nil = la hora del sistema).
type AccountsDeps struct {
	Tools    ToolSource
	Resolver AccountLookup // la cuenta de origen de --from
	Repo     AccountRepo
	Shell    ShellIntegration
	Lister   ShellLister // aviso de funciones que tapan un ejecutable
	Homes    HomeStore
	Tokens   TokenStore
	FS       Installer
	Clock    func() time.Time
}

// Accounts agrupa los casos de uso que cambian el registro de cuentas:
// crear, quitar, elegir la activa y guardar el modo de inicio de sesión
// (AuthModeRecorder). Se construye con NewAccounts.
type Accounts struct{ d AccountsDeps }

var _ AuthModeRecorder = (*Accounts)(nil)

// NewAccounts valida las dependencias y construye el servicio.
func NewAccounts(d AccountsDeps) (*Accounts, error) {
	err := requireDeps("Accounts", has("Tools", d.Tools != nil), has("Resolver", d.Resolver != nil),
		has("Repo", d.Repo != nil), has("Shell", d.Shell != nil), has("Lister", d.Lister != nil),
		has("Homes", d.Homes != nil), has("Tokens", d.Tokens != nil), has("FS", d.FS != nil))
	if err != nil {
		return nil, err
	}
	return &Accounts{d: d}, nil
}

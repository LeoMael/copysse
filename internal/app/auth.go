package app

import (
	"context"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// AuthDeps son las dependencias de Auth. Todas son obligatorias salvo
// Clock (nil = la hora del sistema), Hostname (nil = sin nombre), Creator,
// Exists, Emails, Shell, Launchers, Path, GOOS, UserEnv y FS.
type AuthDeps struct {
	Tools      ToolSource
	Accounts   AccountLookup
	Vault      SecretVault
	Transport  Transport
	Modes      AuthModeRecorder // guarda el modo tras instalar (registro y funciones de shell)
	Tokens     TokenStore       // Forget y avisos
	TokenPaths TokenPather      // dónde está el token (para mostrarlo)
	Files      FileRemover      // borra el archivo de un secreto ya importado (RemoveFile)
	// Creator, opcional, crea la cuenta nueva cuando al importar se elige
	// "agregar como cuenta nueva" (nil = no se ofrece: se reemplaza).
	Creator AccountCreator
	// Exists, opcional, dice si los archivos de credenciales (SecretFiler)
	// de la cuenta de destino existen, para saber si ya tiene sesión.
	Exists OutputChecker
	// Emails, opcional, recuerda el último email de cada cuenta (el
	// registro de cuentas) y lo da cuando el estado no lo dice (nil = no).
	Emails EmailRecorder
	Clock  func() time.Time
	// Hostname es el nombre de este equipo que se pone en las cargas
	// (SourceHost); los adaptadores no lo rellenan.
	Hostname func() string
	// Shell, Launchers y Path, opcionales, dicen qué abrirá de verdad el
	// comando del usuario tras instalar (funciones de shell cargadas,
	// lanzadores y PATH); nil = no se comprueba.
	Shell     ShellIntegration
	Launchers LauncherInstaller
	Path      UserPath
	// GOOS es el sistema para el que se avisa ("" = el actual).
	GOOS string
	// UserEnv, opcional, guarda la llave de la principal en el entorno
	// persistente del usuario (Windows: "Usar la llave en todo Windows").
	UserEnv UserEnv
	// FS, opcional, crea los archivos iniciales de la principal tras
	// instalarle una llave (AccountSeeder).
	FS Installer
}

// Auth agrupa los casos de uso de inicio de sesión: estado, exportar e
// importar en archivo cifrado, y enviar/recibir por ssh. Se construye con
// NewAuth.
type Auth struct{ d AuthDeps }

// NewAuth valida las dependencias y construye el servicio.
func NewAuth(d AuthDeps) (*Auth, error) {
	err := requireDeps("Auth", has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil),
		has("Vault", d.Vault != nil), has("Transport", d.Transport != nil), has("Modes", d.Modes != nil),
		has("Tokens", d.Tokens != nil), has("TokenPaths", d.TokenPaths != nil), has("Files", d.Files != nil))
	if err != nil {
		return nil, err
	}
	return &Auth{d: d}, nil
}

// AccountAuth es una fila del estado de autenticación.
type AccountAuth struct {
	Account domain.Account
	Status  domain.AuthStatus
	Err     error // no se pudo comprobar esta cuenta
}

// Status devuelve el estado de una cuenta o, con all, de todas las de la herramienta.
func (a *Auth) Status(ctx context.Context, tg Target, all bool) ([]AccountAuth, error) {
	if all && tg.Account != "" {
		return nil, fmt.Errorf("usa una cuenta o todas, no ambas")
	}
	_, prov, err := port[AuthStatusProvider](a.d.Tools, tg.Tool, "estado de autenticación")
	if err != nil {
		return nil, err
	}
	accs, err := a.statusAccounts(ctx, tg, all)
	if err != nil {
		return nil, err
	}
	out := make([]AccountAuth, 0, len(accs))
	for _, acc := range accs {
		st, err := a.status(ctx, prov, acc)
		if err != nil {
			err = fmt.Errorf("estado de %s: %w", acc.Name, err)
		}
		out = append(out, AccountAuth{Account: acc, Status: st, Err: err})
	}
	return out, nil
}

// status es el estado de acc con el email completado y recordado (emailMemory).
func (a *Auth) status(ctx context.Context, prov AuthStatusProvider, acc domain.Account) (domain.AuthStatus, error) {
	return emailMemory{tools: a.d.Tools, rec: a.d.Emails}.status(ctx, prov, acc)
}

func (a *Auth) statusAccounts(ctx context.Context, tg Target, all bool) ([]domain.Account, error) {
	if all {
		accs, err := a.d.Accounts.ListAccounts(ctx, tg.Tool)
		if err != nil {
			return nil, fmt.Errorf("cuentas de %s: %w", tg.Tool, err)
		}
		return accs, nil
	}
	acc, err := a.d.Accounts.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return nil, fmt.Errorf("cuenta de %s: %w", tg.Tool, err)
	}
	return []domain.Account{acc}, nil
}

// LoginGuide devuelve los pasos para iniciar sesión a mano en la cuenta.
func (a *Auth) LoginGuide(ctx context.Context, tg Target) (string, error) {
	_, prov, err := port[LoginGuider](a.d.Tools, tg.Tool, "guía de inicio de sesión")
	if err != nil {
		return "", err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return "", err
	}
	return prov.LoginGuide(acc), nil
}

// RevokeGuide devuelve cómo cerrar la sesión de la cuenta y qué se puede
// revocar (RevokeGuider de la herramienta).
func (a *Auth) RevokeGuide(ctx context.Context, tg Target) (string, error) {
	_, prov, err := port[RevokeGuider](a.d.Tools, tg.Tool, "guía para cerrar sesión y revocar")
	if err != nil {
		return "", err
	}
	acc, err := a.resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return "", err
	}
	return prov.RevokeGuide(acc), nil
}

func (a *Auth) resolve(ctx context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	acc, err := a.d.Accounts.Resolve(ctx, tool, name)
	if err != nil {
		return domain.Account{}, fmt.Errorf("cuenta de %s: %w", tool, err)
	}
	return acc, nil
}

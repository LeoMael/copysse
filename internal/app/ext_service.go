package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// ScratchDir crea una carpeta temporal privada (0700) y devuelve cómo
// borrarla. Es donde Export deja el secreto cifrado hasta que se empaqueta.
type ScratchDir func() (dir string, cleanup func() error, err error)

// ExtensionsDeps son las dependencias de Extensions. Todas son obligatorias
// salvo Secrets y Clock (nil = la hora del sistema).
type ExtensionsDeps struct {
	Tools    ToolSource
	Accounts AccountLookup
	Bundles  BundleIO
	Output   OutputChecker // ¿ya existe el paquete? (antes de confirmar)
	FS       Installer
	Vault    SecretVault // cifra los secretos de un paquete (--with-secrets)
	Scratch  ScratchDir
	Secrets  SecretScanner // tapa posibles secretos de lo que se enseña (nil = no)
	Clock    func() time.Time
}

// Extensions agrupa los casos de uso de extensiones: listar, comparar,
// pasar, exportar e importar. Se construye con NewExtensions.
type Extensions struct{ d ExtensionsDeps }

// NewExtensions valida las dependencias y construye el servicio.
func NewExtensions(d ExtensionsDeps) (*Extensions, error) {
	err := requireDeps("Extensions", has("Tools", d.Tools != nil), has("Accounts", d.Accounts != nil),
		has("Bundles", d.Bundles != nil), has("Output", d.Output != nil), has("FS", d.FS != nil),
		has("Vault", d.Vault != nil), has("Scratch", d.Scratch != nil))
	if err != nil {
		return nil, err
	}
	return &Extensions{d: d}, nil
}

func (e *Extensions) now() time.Time { return clockNow(e.d.Clock) }

// resolve devuelve la cuenta de tg (la principal si no se indica).
func (e *Extensions) resolve(ctx context.Context, tg Target) (domain.Account, error) {
	if tg.Tool == "" {
		return domain.Account{}, errors.New("falta indicar la herramienta de la cuenta")
	}
	acc, err := e.d.Accounts.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return domain.Account{}, fmt.Errorf("cuenta de %s: %w", tg.Tool, err)
	}
	return acc, nil
}

// extSource es lo leído del origen de una operación.
type extSource struct {
	tool     Tool
	acc      domain.Account
	items    []domain.Extension
	payloads []domain.ExtPayload
	warnings []domain.Warning
}

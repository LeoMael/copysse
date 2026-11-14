package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
)

// Credentials lista, activa y cierra las credenciales nativas de una cuenta
// (CredentialSwitcher). Se construye con NewCredentials.
type Credentials struct {
	tools    ToolSource
	accounts AccountLookup
}

// NewCredentials valida las dependencias y construye el servicio.
func NewCredentials(tools ToolSource, accounts AccountLookup) (*Credentials, error) {
	if err := requireDeps("Credentials", has("Tools", tools != nil), has("Accounts", accounts != nil)); err != nil {
		return nil, err
	}
	return &Credentials{tools: tools, accounts: accounts}, nil
}

// CredentialList son las credenciales nativas de una cuenta.
type CredentialList struct {
	Account     domain.Account
	Credentials []domain.Credential
}

// List lista las credenciales nativas de la cuenta.
func (a *Credentials) List(ctx context.Context, tg Target) (*CredentialList, error) {
	acc, sw, err := a.switcher(ctx, tg, "listar credenciales")
	if err != nil {
		return nil, err
	}
	cs, err := sw.Credentials(ctx, acc)
	if err != nil {
		return nil, fmt.Errorf("credenciales de %s: %w", acc.Name, err)
	}
	return &CredentialList{Account: acc, Credentials: cs}, nil
}

// Switch activa la credencial credID de provider en la cuenta.
func (a *Credentials) Switch(ctx context.Context, tg Target, provider, credID string) error {
	if provider == "" || credID == "" {
		return errors.New("indica el proveedor y la credencial")
	}
	acc, sw, err := a.switcher(ctx, tg, "cambiar de credencial")
	if err != nil {
		return err
	}
	if err := sw.SwitchCredential(ctx, acc, provider, credID); err != nil {
		return fmt.Errorf("activar %s/%s en %s: %w", provider, credID, acc.Name, err)
	}
	return nil
}

// Logout cierra la credencial credID de provider en la cuenta, tras
// confirmarlo con c (domain.ConfirmLogoutCred).
func (a *Credentials) Logout(ctx context.Context, tg Target, provider, credID string, c Confirmer) error {
	if provider == "" || credID == "" {
		return errors.New("indica el proveedor y la credencial")
	}
	acc, sw, err := a.switcher(ctx, tg, "cerrar una credencial")
	if err != nil {
		return err
	}
	ask := domain.Confirmation{ID: domain.ConfirmLogoutCred, Danger: true,
		Text: fmt.Sprintf("¿Cerrar la sesión de %s/%s en la cuenta %s?", provider, credID, acc.Name)}
	if err := confirmAll(ctx, c, ask); err != nil {
		return err
	}
	if err := sw.LogoutCredential(ctx, acc, provider, credID); err != nil {
		return fmt.Errorf("cerrar %s/%s en %s: %w", provider, credID, acc.Name, err)
	}
	return nil
}

func (a *Credentials) switcher(ctx context.Context, tg Target, what string) (domain.Account, CredentialSwitcher, error) {
	_, sw, err := port[CredentialSwitcher](a.tools, tg.Tool, what)
	if err != nil {
		return domain.Account{}, nil, err
	}
	acc, err := a.accounts.Resolve(ctx, tg.Tool, tg.Account)
	if err != nil {
		return domain.Account{}, nil, err
	}
	return acc, sw, nil
}

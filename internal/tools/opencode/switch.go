package opencode

// app.CredentialSwitcher: cambio de cuenta nativo de opencode (varias
// credenciales por proveedor).

import (
	"context"
	"fmt"

	"copysse/internal/domain"
)

// Credentials lista las credenciales de `opencode auth list` (sin secretos;
// opencode no dice cuál es la activa, así que Active siempre es false).
func (t *Tool) Credentials(ctx context.Context, _ domain.Account) ([]domain.Credential, error) {
	in, err := t.Client.AuthList(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.Credential
	for _, p := range in {
		for _, c := range p.Connections {
			out = append(out, domain.Credential{Provider: p.ID, ID: c.ID, Label: c.Label, Method: c.Method})
		}
	}
	return out, nil
}

// SwitchCredential hace activa la credencial (ID o etiqueta) del proveedor.
func (t *Tool) SwitchCredential(ctx context.Context, _ domain.Account, provider, credential string) error {
	if err := t.Client.AuthSwitch(ctx, provider, credential); err != nil {
		return fmt.Errorf("cambiar la cuenta de %s: %w", provider, err)
	}
	return nil
}

// LogoutCredential borra la credencial (ID o etiqueta) del proveedor en este equipo.
func (t *Tool) LogoutCredential(ctx context.Context, _ domain.Account, provider, credential string) error {
	if err := t.Client.AuthLogout(ctx, provider, credential); err != nil {
		return fmt.Errorf("cerrar la cuenta de %s: %w", provider, err)
	}
	return nil
}

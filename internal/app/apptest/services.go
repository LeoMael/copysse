package apptest

import (
	"context"
	"sync"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Installer es un app.Installer que anota cada plan, sus opciones y si el
// contexto se podía cancelar. Sin OnApply devuelve Res (o un resultado con
// "/dst/a" escrito) y Err; con OnApply, lo que devuelva.
type Installer struct {
	mu         sync.Mutex
	Plans      []fsplan.Plan
	Opts       []fsplan.ApplyOptions
	Cancelable []bool
	Res        *fsplan.Result
	Err        error
	OnApply    func(context.Context, fsplan.Plan, fsplan.ApplyOptions) (*fsplan.Result, error)
}

// Apply anota el plan y responde según la configuración.
func (i *Installer) Apply(ctx context.Context, p fsplan.Plan, o fsplan.ApplyOptions) (*fsplan.Result, error) {
	i.mu.Lock()
	i.Plans, i.Opts = append(i.Plans, p), append(i.Opts, o)
	i.Cancelable = append(i.Cancelable, ctx.Done() != nil)
	i.mu.Unlock()
	switch {
	case i.OnApply != nil:
		return i.OnApply(ctx, p, o)
	case i.Res == nil:
		return &fsplan.Result{Written: []string{"/dst/a"}}, i.Err
	}
	return i.Res, i.Err
}

// Host es un app.LocalHost con /home/u y rutas que ya son físicas.
type Host struct{}

// HostHome es /home/u.
func (Host) HostHome() (string, error) { return "/home/u", nil }

// RealPath devuelve p tal cual.
func (Host) RealPath(p string) (string, error) { return p, nil }

// Tokens es un app.TokenStore en memoria: Has dice qué cuentas tienen token
// y Deleted anota las cuentas cuyo token se borró.
type Tokens struct {
	Has     map[string]bool
	Deleted []string
}

// HasToken consulta Has.
func (t *Tokens) HasToken(_ context.Context, _ domain.ToolID, a string) (bool, error) {
	return t.Has[a], nil
}

// Token devuelve siempre "".
func (t *Tokens) Token(context.Context, domain.ToolID, string) (string, error) { return "", nil }

// SetToken no guarda nada.
func (t *Tokens) SetToken(context.Context, domain.ToolID, string, string) error { return nil }

// DeleteToken anota la cuenta.
func (t *Tokens) DeleteToken(_ context.Context, _ domain.ToolID, a string) error {
	t.Deleted = append(t.Deleted, a)
	return nil
}

// Vault es un app.SecretVault en memoria: Seal guarda la carga por destino
// y Unseal devuelve Unsealed y UnsealErr.
type Vault struct {
	Sealed    map[string]domain.SecretPayload
	Unsealed  domain.SecretPayload
	UnsealErr error
}

// Seal guarda p en Sealed[dst].
func (v *Vault) Seal(_ context.Context, dst string, p domain.SecretPayload) error {
	if v.Sealed == nil {
		v.Sealed = map[string]domain.SecretPayload{}
	}
	v.Sealed[dst] = p
	return nil
}

// Unseal devuelve la carga configurada.
func (v *Vault) Unseal(context.Context, string) (domain.SecretPayload, error) {
	return v.Unsealed, v.UnsealErr
}

// Confirmer es un app.Confirmer que contesta "sí" salvo a los IDs de Deny
// (o a todo, con DenyAll) y anota cada pregunta.
type Confirmer struct {
	Deny    map[string]bool
	DenyAll bool
	Asked   []domain.Confirmation
}

// Confirm anota q y contesta.
func (c *Confirmer) Confirm(_ context.Context, q domain.Confirmation) (bool, error) {
	c.Asked = append(c.Asked, q)
	return !c.DenyAll && !c.Deny[q.ID], nil
}

// AskedIDs son los IDs preguntados, en orden.
func (c *Confirmer) AskedIDs() []string {
	out := make([]string, len(c.Asked))
	for i, q := range c.Asked {
		out[i] = q.ID
	}
	return out
}

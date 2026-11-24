// Package tools registra los adaptadores de herramientas (subpaquetes
// claude, codex, opencode, agy) y los expone a la app como app.ToolSource.
package tools

import (
	"fmt"
	"sync"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Registry asocia cada ToolID con su adaptador. Es seguro para uso
// concurrente; All, IDs y los filtros With* siguen el orden de registro.
type Registry struct {
	mu    sync.RWMutex
	order []domain.ToolID
	byID  map[domain.ToolID]app.Tool
}

var _ app.ToolSource = (*Registry)(nil)

// New crea un registro con las herramientas dadas.
func New(ts ...app.Tool) (*Registry, error) {
	r := &Registry{}
	for _, t := range ts {
		if err := r.Register(t); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register añade un adaptador. Falla si es nil, si su ID no tiene una forma
// válida o si ya hay otro con el mismo ID. El registro es la autoridad sobre
// qué herramientas existen: domain no tiene una lista cerrada.
func (r *Registry) Register(t app.Tool) error {
	if t == nil {
		return fmt.Errorf("registrar herramienta: adaptador nil")
	}
	id := t.ID()
	if !id.Valid() {
		return fmt.Errorf("registrar herramienta: identificador no válido %q", id)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byID == nil {
		r.byID = map[domain.ToolID]app.Tool{}
	}
	if _, dup := r.byID[id]; dup {
		return fmt.Errorf("registrar herramienta: %s ya está registrada", id)
	}
	r.byID[id] = t
	r.order = append(r.order, id)
	return nil
}

// Get devuelve el adaptador de id.
func (r *Registry) Get(id domain.ToolID) (app.Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byID[id]
	return t, ok
}

// All devuelve todos los adaptadores en orden de registro.
func (r *Registry) All() []app.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]app.Tool, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.byID[id])
	}
	return out
}

// IDs devuelve los identificadores registrados en orden.
func (r *Registry) IDs() []domain.ToolID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]domain.ToolID(nil), r.order...)
}

// Capabilities describe qué puertos implementa la herramienta id.
func (r *Registry) Capabilities(id domain.ToolID) (domain.Capabilities, bool) {
	t, ok := r.Get(id)
	if !ok {
		return domain.Capabilities{}, false
	}
	return app.Capabilities(t), true
}

// WithAuth devuelve las herramientas con autenticación gestionable.
func (r *Registry) WithAuth() []app.Tool {
	return r.filter(func(c domain.Capabilities) bool { return c.Auth })
}

// WithAccounts devuelve las herramientas con varias cuentas.
func (r *Registry) WithAccounts() []app.Tool {
	return r.filter(func(c domain.Capabilities) bool { return c.Accounts })
}

// WithCredentials devuelve las herramientas con credenciales nativas.
func (r *Registry) WithCredentials() []app.Tool {
	return r.filter(func(c domain.Capabilities) bool { return c.Credentials })
}

// WithExtensions devuelve las herramientas que listan extensiones.
func (r *Registry) WithExtensions() []app.Tool {
	return r.filter(func(c domain.Capabilities) bool { return c.Extensions })
}

// WithExtInstall devuelve las herramientas que instalan extensiones.
func (r *Registry) WithExtInstall() []app.Tool {
	return r.filter(func(c domain.Capabilities) bool { return c.ExtInstall })
}

func (r *Registry) filter(keep func(domain.Capabilities) bool) []app.Tool {
	var out []app.Tool
	for _, t := range r.All() {
		if keep(app.Capabilities(t)) {
			out = append(out, t)
		}
	}
	return out
}

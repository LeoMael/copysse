package apptest

import (
	"context"
	"fmt"
	"sync"

	"copysse/internal/domain"
)

// Repo es un app.AccountRepo en memoria que anota lo que se guarda, se borra
// y se marca como activo. Es seguro para uso concurrente.
type Repo struct {
	mu         sync.Mutex
	Accs       []domain.Account
	Saved      []domain.Account
	Deleted    []string // "herramienta/nombre"
	GetErr     error
	DefHomeErr error
	ActiveErr  error
	Active     map[domain.ToolID]string
	EmailErr   error
	Emails     map[string]string // "herramienta/nombre" → último SetEmail
	// MainHome da la carpeta de la principal; nil = "/home/u/.<herramienta>".
	MainHome func(domain.ToolID) string
}

// List devuelve las cuentas de tool ("" = todas).
func (r *Repo) List(_ context.Context, tool domain.ToolID) ([]domain.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Account
	for _, a := range r.Accs {
		if tool == "" || a.Tool == tool {
			out = append(out, a)
		}
	}
	return out, nil
}

// Get busca la cuenta name de tool.
func (r *Repo) Get(ctx context.Context, tool domain.ToolID, name string) (domain.Account, bool, error) {
	if r.GetErr != nil {
		return domain.Account{}, false, r.GetErr
	}
	l, _ := r.List(ctx, tool)
	for _, a := range l {
		if a.Name == name {
			return a, true, nil
		}
	}
	return domain.Account{}, false, nil
}

// DefaultHome es la carpeta de la principal (MainHome).
func (r *Repo) DefaultHome(_ context.Context, tool domain.ToolID) (string, error) {
	if r.DefHomeErr != nil {
		return "", r.DefHomeErr
	}
	if r.MainHome != nil {
		return r.MainHome(tool), nil
	}
	return "/home/u/." + string(tool), nil
}

// Save anota la cuenta y la añade al registro.
func (r *Repo) Save(_ context.Context, a domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Saved = append(r.Saved, a)
	r.Accs = append(r.Accs, a)
	return nil
}

// Delete anota "herramienta/nombre" (no quita nada del registro).
func (r *Repo) Delete(_ context.Context, tool domain.ToolID, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Deleted = append(r.Deleted, string(tool)+"/"+name)
	return nil
}

// SetActive marca name como la cuenta activa de tool.
func (r *Repo) SetActive(_ context.Context, tool domain.ToolID, name string) error {
	if r.ActiveErr != nil {
		return r.ActiveErr
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Active = map[domain.ToolID]string{tool: name}
	for i := range r.Accs {
		r.Accs[i].Active = r.Accs[i].Tool == tool && r.Accs[i].Name == name
	}
	return nil
}

// SetEmail anota el email de la cuenta (Emails["herramienta/nombre"]) y lo
// pone en el registro; la principal se registra si hacía falta.
func (r *Repo) SetEmail(_ context.Context, tool domain.ToolID, name, email string) error {
	if r.EmailErr != nil {
		return r.EmailErr
	}
	if name == "" {
		name = domain.DefaultAccount
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Emails == nil {
		r.Emails = map[string]string{}
	}
	r.Emails[string(tool)+"/"+name] = email
	for i := range r.Accs {
		if r.Accs[i].Tool == tool && r.Accs[i].Name == name {
			r.Accs[i].Email = email
			return nil
		}
	}
	if email == "" {
		return nil
	}
	if name != domain.DefaultAccount {
		return fmt.Errorf("la cuenta %s de %s no está registrada", name, tool)
	}
	r.Accs = append(r.Accs, domain.Account{Tool: tool, Name: name, Command: string(tool), IsDefault: true, Email: email})
	return nil
}

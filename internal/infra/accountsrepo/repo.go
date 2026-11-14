package accountsrepo

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/sys"
)

// Repo es el registro de cuentas (accounts.json). El valor cero es válido:
// usa sys.ConfigDir()/accounts.json y, sin Tools, no sabe la carpeta de la
// cuenta principal (Home queda vacío).
type Repo struct {
	// Path es la ruta del registro; "" = sys.ConfigDir()/accounts.json.
	Path string
	// Tools da el AccountLayout de cada herramienta (carpeta de la principal
	// y variable de entorno).
	Tools app.ToolSource
	// Now da la fecha de creación de las cuentas nuevas; nil = time.Now.
	Now func() time.Time
}

var _ app.AccountRepo = (*Repo)(nil)

func (r *Repo) path() (string, error) {
	if r.Path != "" {
		return r.Path, nil
	}
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "accounts.json"), nil
}

func (r *Repo) load() (*registry, string, error) {
	p, err := r.path()
	if err != nil {
		return nil, "", err
	}
	reg, err := loadRegistry(p)
	if err != nil {
		return nil, "", err
	}
	if r.Tools != nil {
		reg.dropUnknown(p, r.known)
	}
	reg.loadActive(p)
	return reg, p, nil
}

var _ app.RegistryWarner = (*Repo)(nil)

// Warnings devuelve los avisos de la carga (entradas omitidas o repetidas)
// como datos: el registro nunca los imprime; los muestra present una vez
// (la CLI al empezar, doctor y la TUI en su informe).
func (r *Repo) Warnings(context.Context) ([]string, error) {
	reg, _, err := r.load()
	if err != nil {
		return nil, err
	}
	return reg.warnings, nil
}

// List devuelve las cuentas registradas de tool ("" = de todas), ordenadas
// por herramienta, la principal primero y luego por nombre. La carpeta de la
// principal se calcula ahora (DefaultHome), nunca se toma del registro.
func (r *Repo) List(ctx context.Context, tool domain.ToolID) ([]domain.Account, error) {
	reg, _, err := r.load()
	if err != nil {
		return nil, err
	}
	sortEntries(reg.valid)
	var out []domain.Account
	for _, e := range reg.valid {
		if tool != "" && e.Tool != string(tool) {
			continue
		}
		a := toAccount(e)
		a.Active = reg.isActive(e)
		if a.IsDefault {
			if a.Home, err = r.defaultHome(reg, a.Tool); err != nil {
				return nil, err
			}
		}
		out = append(out, a)
	}
	return out, nil
}

// Get busca una cuenta ("" = la principal). La principal se devuelve con la
// carpeta calculada ahora; si la variable de la herramienta apunta a otra
// cuenta registrada, falla (estás dentro de esa cuenta) aunque la principal
// no esté registrada.
func (r *Repo) Get(_ context.Context, tool domain.ToolID, name string) (domain.Account, bool, error) {
	if name == "" {
		name = domain.DefaultAccount
	}
	reg, _, err := r.load()
	if err != nil {
		return domain.Account{}, false, err
	}
	if name == domain.DefaultAccount {
		if v, val, e, inside := r.insideAccount(reg, tool); inside {
			return domain.Account{}, false, insideError(v, val, e)
		}
	}
	i := reg.find(string(tool), name)
	if i < 0 {
		return domain.Account{}, false, nil
	}
	a := toAccount(reg.valid[i])
	a.Active = reg.isActive(reg.valid[i])
	if a.IsDefault {
		if a.Home, err = r.runtimeHome(tool); err != nil {
			return domain.Account{}, false, err
		}
	}
	return a, true, nil
}

// DefaultHome es la carpeta de la principal para listar: la del layout y, si
// la variable de la herramienta apunta a otra cuenta registrada (estamos
// dentro de ella), AccountLayout.MainHome.
func (r *Repo) DefaultHome(_ context.Context, tool domain.ToolID) (string, error) {
	reg, _, err := r.load()
	if err != nil {
		return "", err
	}
	return r.defaultHome(reg, tool)
}

func (r *Repo) defaultHome(reg *registry, tool domain.ToolID) (string, error) {
	if _, _, _, inside := r.insideAccount(reg, tool); inside {
		home, err := r.layout(tool).MainHome()
		if err != nil {
			return "", fmt.Errorf("carpeta principal de %s: %w", tool, err)
		}
		return home, nil
	}
	return r.runtimeHome(tool)
}

// Save añade o reemplaza la cuenta. Valida herramienta, nombre, comando y
// carpeta (absoluta salvo en la principal, cuya carpeta no se guarda nunca).
// Conserva la fecha de creación y las entradas inválidas del archivo.
func (r *Repo) Save(ctx context.Context, a domain.Account) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	e := fromAccount(a)
	if err := r.checkNew(&e); err != nil {
		return err
	}
	reg, p, err := r.load()
	if err != nil {
		return err
	}
	reg.upsert(e, r.now())
	return reg.save(p)
}

// Delete quita la cuenta del registro; falla si no estaba registrada.
func (r *Repo) Delete(ctx context.Context, tool domain.ToolID, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if name == "" {
		name = domain.DefaultAccount
	}
	reg, p, err := r.load()
	if err != nil {
		return err
	}
	if !reg.remove(string(tool), name) {
		return fmt.Errorf("la cuenta %s de %s no está registrada", name, tool)
	}
	return reg.save(p)
}

// SetActive fija la cuenta activa de la herramienta ("" o la principal la
// quita). La cuenta tiene que estar registrada.
func (r *Repo) SetActive(ctx context.Context, tool domain.ToolID, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reg, p, err := r.load()
	if err != nil {
		return err
	}
	if name == "" || name == domain.DefaultAccount {
		delete(reg.active, string(tool))
		return reg.save(p)
	}
	if reg.find(string(tool), name) < 0 {
		return fmt.Errorf("la cuenta %s de %s no está registrada", name, tool)
	}
	reg.active[string(tool)] = name
	return reg.save(p)
}

// SetEmail guarda el último email conocido de la cuenta ("" lo borra). La
// principal se registra si hacía falta; cualquier otra tiene que estar
// registrada. Un email que no parece una dirección es un error y no se
// guarda nada.
func (r *Repo) SetEmail(ctx context.Context, tool domain.ToolID, name, email string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if name == "" {
		name = domain.DefaultAccount
	}
	clean := domain.PlausibleEmail(email)
	if clean == "" && email != "" {
		return fmt.Errorf("email no válido para la cuenta %s de %s", name, tool)
	}
	reg, p, err := r.load()
	if err != nil {
		return err
	}
	i := reg.find(string(tool), name)
	switch {
	case i >= 0 && reg.valid[i].Email == clean, i < 0 && clean == "":
		return nil
	case i >= 0:
		reg.valid[i].Email = clean
	case name != domain.DefaultAccount:
		return fmt.Errorf("la cuenta %s de %s no está registrada", name, tool)
	default:
		e := entry{Tool: string(tool), Name: name, Email: clean}
		if err := r.checkNew(&e); err != nil {
			return err
		}
		reg.upsert(e, r.now())
	}
	return reg.save(p)
}

// checkNew valida una entrada que se va a añadir.
func (r *Repo) checkNew(e *entry) error {
	if err := checkEntry(e); err != nil {
		return fmt.Errorf("cuenta no válida: %w", err)
	}
	if r.Tools != nil && !r.known(e.Tool) {
		return fmt.Errorf("cuenta no válida: herramienta desconocida %q", e.Tool)
	}
	return nil
}

// known indica si la herramienta está en el registro de adaptadores.
func (r *Repo) known(tool string) bool {
	_, ok := r.Tools.Get(domain.ToolID(tool))
	return ok
}

func (r *Repo) now() time.Time {
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}
	return now().UTC().Truncate(time.Second)
}

func toAccount(e entry) domain.Account {
	a := domain.Account{Tool: domain.ToolID(e.Tool), Name: e.Name, Home: e.ConfigDir, Command: e.Command,
		AuthMode: domain.AuthMode(e.AuthMode), IsDefault: e.isDefault(), Email: e.Email}
	if a.IsDefault {
		a.Home, a.Command = "", e.Tool
	}
	return a
}

func fromAccount(a domain.Account) entry {
	e := entry{Tool: string(a.Tool), Name: a.Name, ConfigDir: a.Home, Command: a.Command, AuthMode: string(a.AuthMode),
		Email: domain.PlausibleEmail(a.Email)}
	if e.Name == "" {
		e.Name = domain.DefaultAccount
	}
	if e.isDefault() {
		e.ConfigDir = ""
	}
	return e
}

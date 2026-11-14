package accountsrepo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/secret"
)

// entry es una cuenta tal como se guarda en accounts.json.
type entry struct {
	Tool      string    `json:"tool"`
	Name      string    `json:"name"`
	ConfigDir string    `json:"config_dir"`
	Command   string    `json:"command"`
	AuthMode  string    `json:"auth_mode"`
	CreatedAt time.Time `json:"created_at"`
	// Email es el último email conocido de la cuenta (nunca un secreto).
	Email string `json:"email,omitempty"`
}

func (e entry) isDefault() bool { return e.Name == domain.DefaultAccount }

type fileData struct {
	Accounts []entry `json:"accounts"`
	// Active es la cuenta activa de cada herramienta (copysse account use).
	Active map[string]string `json:"active,omitempty"`
}

// registry es el contenido de accounts.json ya validado.
type registry struct {
	valid    []entry
	invalid  []entry           // omitidas: no se usan, pero se conservan al guardar
	active   map[string]string // herramienta → cuenta activa (registrada, no la principal)
	warnings []string
	// rawActive es "active" tal como se leyó; loadActive lo valida.
	rawActive map[string]string
}

// loadRegistry lee path. Si no existe devuelve un registro vacío.
func loadRegistry(path string) (*registry, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &registry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("leer %s: %w", path, err)
	}
	var raw fileData
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("%s no es JSON válido: %w", path, err)
	}
	r := &registry{}
	seen := map[[2]string]bool{}
	for _, e := range raw.Accounts {
		if e.Name == "" {
			e.Name = domain.DefaultAccount
		}
		if err := checkEntry(&e); err != nil {
			r.warnings = append(r.warnings, fmt.Sprintf("%s: entrada omitida: %v", path, err))
			r.invalid = append(r.invalid, e)
			continue
		}
		key := [2]string{e.Tool, e.Name}
		if seen[key] {
			r.warnings = append(r.warnings, fmt.Sprintf("%s: la cuenta %s de %s aparece dos veces; uso la primera", path, e.Name, e.Tool))
			continue
		}
		seen[key] = true
		if e.isDefault() {
			e.ConfigDir = "" // nunca se usa la del registro
		}
		if e.Email != "" && domain.PlausibleEmail(e.Email) != e.Email {
			r.warnings = append(r.warnings, fmt.Sprintf("%s: la cuenta %s de %s tiene un email no válido; se ignora", path, e.Name, e.Tool))
			e.Email = ""
		}
		r.valid = append(r.valid, e)
	}
	r.rawActive = raw.Active
	return r, nil
}

// dropUnknown aparta (sin perderlas al guardar) las entradas de
// herramientas que known no reconoce. Va antes de loadActive.
func (r *registry) dropUnknown(path string, known func(tool string) bool) {
	kept := r.valid[:0]
	for _, e := range r.valid {
		if known(e.Tool) {
			kept = append(kept, e)
			continue
		}
		r.warnings = append(r.warnings, fmt.Sprintf("%s: entrada omitida: herramienta desconocida %q", path, e.Tool))
		r.invalid = append(r.invalid, e)
	}
	r.valid = kept
}

// loadActive conserva solo las cuentas activas que existen en el registro.
func (r *registry) loadActive(path string) {
	r.active = map[string]string{}
	for tool, name := range r.rawActive {
		if i := r.find(tool, name); i < 0 || r.valid[i].isDefault() {
			r.warnings = append(r.warnings, fmt.Sprintf("%s: la cuenta activa %q de %q no está registrada; se ignora", path, name, tool))
			continue
		}
		r.active[tool] = name
	}
}

// isActive indica si e es la cuenta activa de su herramienta.
func (r *registry) isActive(e entry) bool {
	return !e.isDefault() && r.active[e.Tool] == e.Name
}

// checkEntry valida (y completa) una entrada. Los textos no confiables van
// siempre con %q, así que un nombre con saltos de línea no se imprime tal cual.
func checkEntry(e *entry) error {
	if !domain.ToolID(e.Tool).Valid() {
		return fmt.Errorf("identificador de herramienta no válido %q", e.Tool)
	}
	if err := domain.ValidAccountName(e.Name); err != nil {
		return err
	}
	if e.isDefault() {
		e.Command = e.Tool
		return nil
	}
	if e.Command == "" {
		e.Command = e.Tool + "-" + e.Name
	}
	if err := domain.ValidCommandName(e.Command); err != nil {
		return fmt.Errorf("cuenta %s: %w", e.Name, err)
	}
	if e.ConfigDir == "" || !filepath.IsAbs(e.ConfigDir) {
		return fmt.Errorf("cuenta %s: config_dir vacío o no absoluto", e.Name)
	}
	return nil
}

// find devuelve el índice de la cuenta o -1.
func (r *registry) find(tool, name string) int {
	for i, e := range r.valid {
		if e.Tool == tool && e.Name == name {
			return i
		}
	}
	return -1
}

// upsert añade o reemplaza e conservando la fecha de creación anterior y,
// si e no trae email, el último conocido.
func (r *registry) upsert(e entry, now time.Time) {
	if i := r.find(e.Tool, e.Name); i >= 0 {
		e.CreatedAt = r.valid[i].CreatedAt
		if e.CreatedAt.IsZero() {
			e.CreatedAt = now
		}
		if e.Email == "" {
			e.Email = r.valid[i].Email
		}
		r.valid[i] = e
		return
	}
	e.CreatedAt = now
	r.valid = append(r.valid, e)
}

func (r *registry) remove(tool, name string) bool {
	i := r.find(tool, name)
	if i < 0 {
		return false
	}
	r.valid = append(r.valid[:i], r.valid[i+1:]...)
	if r.active[tool] == name {
		delete(r.active, tool)
	}
	return true
}

// sortEntries ordena por herramienta, la principal primero y luego por nombre.
func sortEntries(es []entry) {
	sort.SliceStable(es, func(i, j int) bool {
		a, b := es[i], es[j]
		if a.Tool != b.Tool {
			return a.Tool < b.Tool
		}
		if a.isDefault() != b.isDefault() {
			return a.isDefault()
		}
		return a.Name < b.Name
	})
}

// save escribe el registro de forma atómica (0600, carpeta 0700). La carpeta
// de la cuenta principal no se guarda nunca; las entradas inválidas se
// conservan al final.
func (r *registry) save(path string) error {
	sortEntries(r.valid)
	out := fileData{Accounts: make([]entry, 0, len(r.valid)+len(r.invalid))}
	for _, e := range r.valid {
		if e.isDefault() {
			e.ConfigDir = ""
		}
		out.Accounts = append(out.Accounts, e)
	}
	out.Accounts = append(out.Accounts, r.invalid...)
	if len(r.active) > 0 {
		out.Active = r.active
	}
	b, err := json.MarshalIndent(&out, "", "  ")
	if err != nil {
		return err
	}
	if err := secret.WriteFileAtomic(path, append(b, '\n')); err != nil {
		return fmt.Errorf("guardar %s: %w", path, err)
	}
	return nil
}

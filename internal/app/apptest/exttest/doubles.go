package exttest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

// CatalogOnly oculta de t todo menos Tool y ExtensionCatalog.
type CatalogOnly struct{ T *Tool }

func (c CatalogOnly) ID() domain.ToolID                         { return c.T.ID() }
func (c CatalogOnly) Detect(ctx context.Context) (string, bool) { return c.T.Detect(ctx) }
func (c CatalogOnly) Layout() app.AccountLayout                 { return nil }
func (c CatalogOnly) ListExtensions(ctx context.Context, a domain.Account, q app.ExtQuery) (app.ExtList, error) {
	return c.T.ListExtensions(ctx, a, q)
}

// Bare es una herramienta sin ningún puerto de extensiones.
type Bare struct{ Name domain.ToolID }

func (b Bare) ID() domain.ToolID                     { return b.Name }
func (b Bare) Detect(context.Context) (string, bool) { return "", true }
func (b Bare) Layout() app.AccountLayout             { return nil }

// Accounts es un app.AccountLookup en memoria: las cuentas de cada
// herramienta además de la principal ("default"), que existe siempre.
type Accounts struct{ Names map[domain.ToolID][]string }

var _ app.AccountLookup = Accounts{}

// Resolve da la cuenta name ("" = la principal) con la carpeta
// /home/u/.<herramienta>[-<cuenta>].
func (a Accounts) Resolve(_ context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	if name == "" {
		name = domain.DefaultAccount
	}
	for _, n := range append([]string{domain.DefaultAccount}, a.Names[tool]...) {
		if n == name {
			home := "/home/u/." + string(tool)
			if n != domain.DefaultAccount {
				home += "-" + n
			}
			return domain.Account{Tool: tool, Name: n, Home: home, IsDefault: n == domain.DefaultAccount}, nil
		}
	}
	return domain.Account{}, fmt.Errorf("no existe %s: %w", name, app.ErrUnknownAccount)
}

// ListAccounts devuelve las cuentas de la herramienta.
func (a Accounts) ListAccounts(ctx context.Context, tool domain.ToolID) ([]domain.Account, error) {
	var out []domain.Account
	for _, n := range append([]string{domain.DefaultAccount}, a.Names[tool]...) {
		if acc, err := a.Resolve(ctx, tool, n); err == nil {
			out = append(out, acc)
		}
	}
	return out, nil
}

// Bundle es un paquete guardado en memoria.
type Bundle struct {
	Manifest app.Manifest
	Files    map[string][]byte
}

// Bundles es un app.BundleIO y un app.OutputChecker en memoria: Write guarda
// el paquete (lee de disco las entradas con Src) y Extract lo devuelve.
type Bundles struct {
	Written  map[string]*Bundle
	Existing map[string]bool // salidas que "ya existen"
	WriteErr error
}

var (
	_ app.BundleIO      = (*Bundles)(nil)
	_ app.OutputChecker = (*Bundles)(nil)
)

// Exists dice si dst ya existe (Existing o ya escrito).
func (b *Bundles) Exists(_ context.Context, dst string) (bool, error) {
	_, ok := b.Written[dst]
	return ok || b.Existing[dst], nil
}

// Write guarda el paquete en memoria.
func (b *Bundles) Write(_ context.Context, dst string, m app.Manifest, es []app.ExportEntry) (*app.BundleInfo, error) {
	if b.WriteErr != nil {
		return nil, b.WriteErr
	}
	files := map[string][]byte{}
	for _, e := range es {
		data := e.Data
		if e.Src != "" {
			var err error
			if data, err = os.ReadFile(e.Src); err != nil {
				return nil, err
			}
		}
		files[e.Dst] = data
		m.Files = append(m.Files, app.BundleFile{Path: e.Dst, Size: int64(len(data)), Mode: 0o600})
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	if b.Written == nil {
		b.Written = map[string]*Bundle{}
	}
	b.Written[dst] = &Bundle{Manifest: m, Files: files}
	return &app.BundleInfo{Path: dst, Size: 1, Manifest: m}, nil
}

// Extract devuelve el paquete guardado en src.
func (b *Bundles) Extract(_ context.Context, src string) (app.ExtractedBundle, error) {
	bd, ok := b.Written[src]
	if !ok {
		return nil, fmt.Errorf("no existe el paquete %s", src)
	}
	return &view{b: bd}, nil
}

type view struct {
	b      *Bundle
	closed bool
}

func (v *view) Manifest() app.Manifest { return v.b.Manifest }
func (v *view) Root() string           { return "/tmp/extraido" }
func (v *view) Close() error           { v.closed = true; return nil }
func (v *view) Open(p string) (io.ReadCloser, error) {
	data, ok := v.b.Files[p]
	if !ok {
		return nil, fmt.Errorf("no está %s en el paquete", p)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// Vault es un app.SecretVault en memoria: Seal escribe la carga en dst (para
// que el paquete la lleve) y la anota en Sealed; Unseal devuelve la última.
type Vault struct {
	Sealed    []domain.SecretPayload
	UnsealErr error
	Unsealed  []string // rutas que se pidió descifrar
}

var _ app.SecretVault = (*Vault)(nil)

// Seal anota p y escribe su JSON cifrado a su manera (opaco) en dst.
func (v *Vault) Seal(_ context.Context, dst string, p domain.SecretPayload) error {
	v.Sealed = append(v.Sealed, p)
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, append([]byte("AGE-FAKE:"), reverse(data)...), 0o600)
}

// Unseal devuelve la última carga sellada.
func (v *Vault) Unseal(_ context.Context, src string) (domain.SecretPayload, error) {
	v.Unsealed = append(v.Unsealed, src)
	if v.UnsealErr != nil {
		return domain.SecretPayload{}, v.UnsealErr
	}
	if len(v.Sealed) == 0 {
		return domain.SecretPayload{}, fmt.Errorf("no hay nada sellado")
	}
	return v.Sealed[len(v.Sealed)-1], nil
}

// reverse da vuelta a los bytes: así el "cifrado" de la prueba no deja el
// texto legible y una prueba puede comprobar que no hay valores en claro.
func reverse(b []byte) []byte {
	out := make([]byte, len(b))
	for i := range b {
		out[len(b)-1-i] = b[i]
	}
	return out
}

// Scratch es un app.ScratchDir sobre t.TempDir; Cleaned cuenta los borrados.
type Scratch struct {
	T       testing.TB
	Cleaned int
}

// Func es el app.ScratchDir.
func (s *Scratch) Func() app.ScratchDir {
	return func() (string, func() error, error) {
		dir, err := os.MkdirTemp(s.T.TempDir(), "scratch-")
		if err != nil {
			return "", nil, err
		}
		return dir, func() error { s.Cleaned++; return os.RemoveAll(dir) }, nil
	}
}

// Confirmer es apptest.Confirmer más las revisiones que anota (es un
// app.Reviewer).
type Confirmer struct {
	apptest.Confirmer
	Reviewed []app.Preview
}

var _ app.Reviewer = (*Confirmer)(nil)

// Review anota el plan.
func (c *Confirmer) Review(_ context.Context, p app.Preview) error {
	c.Reviewed = append(c.Reviewed, p)
	return nil
}

// Env arma un Extensions listo con las herramientas dadas y todos los dobles.
type Env struct {
	Svc      *app.Extensions
	Bundles  *Bundles
	Vault    *Vault
	FS       *apptest.Installer
	Scratch  *Scratch
	Conf     *Confirmer
	Accounts Accounts
	tools    []app.Tool
}

// Tool devuelve la herramienta registrada con ese ID (*Tool de exttest).
func (e *Env) Tool(id domain.ToolID) *Tool {
	for _, t := range e.tools {
		if tt, ok := t.(*Tool); ok && tt.ID() == id {
			return tt
		}
	}
	return nil
}

// NewEnv construye el servicio con las herramientas ts.
func NewEnv(t testing.TB, accs Accounts, ts ...app.Tool) *Env {
	t.Helper()
	e := &Env{Bundles: &Bundles{}, Vault: &Vault{}, FS: &apptest.Installer{}, Scratch: &Scratch{T: t},
		Conf: &Confirmer{}, Accounts: accs, tools: ts}
	svc, err := app.NewExtensions(app.ExtensionsDeps{Tools: apptest.Source[app.Tool](ts), Accounts: accs, Bundles: e.Bundles,
		Output: e.Bundles, FS: e.FS, Vault: e.Vault, Scratch: e.Scratch.Func(), Clock: apptest.Clock})
	if err != nil {
		t.Fatal(err)
	}
	e.Svc = svc
	return e
}

// Path es una ruta de paquete de prueba.
func Path(name string) string { return filepath.Join("/tmp", name+".copysse") }

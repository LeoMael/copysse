package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"copysse/internal/app"
	"copysse/internal/app/apptest"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// Herramientas, registro de cuentas, paquetes e instalador en memoria. Lo
// único que toca el disco son las carpetas temporales de los paquetes
// "extraídos" (dentro de t.TempDir), para comprobar que se borran.

// bareTool solo tiene catálogo (como agy en la TUI).
type bareTool struct {
	id       domain.ToolID
	layout   app.AccountLayout
	mu       sync.Mutex
	sessions map[string][]domain.Session // por cuenta
}

func newBareTool(id domain.ToolID) *bareTool {
	return &bareTool{id: id, sessions: map[string][]domain.Session{}}
}

func (b *bareTool) ID() domain.ToolID                     { return b.id }
func (b *bareTool) Detect(context.Context) (string, bool) { return "2.1.0", b.id != domain.ToolAgy }
func (b *bareTool) Layout() app.AccountLayout {
	if b.layout == nil {
		return nil
	}
	return b.layout
}

func (b *bareTool) add(acc string, s domain.Session) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sessions[acc] = append(b.sessions[acc], s)
}

func (b *bareTool) has(acc, id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, s := range b.sessions[acc] {
		if s.ID == id {
			return true
		}
	}
	return false
}

func (b *bareTool) ListSessions(_ context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Session, []domain.Warning, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []domain.Session
	for _, s := range b.sessions[acc.Name] {
		if q.All || s.Cwd == q.Cwd {
			out = append(out, s)
		}
	}
	return out, nil, nil
}

func (b *bareTool) FindSession(ctx context.Context, acc domain.Account, id string) ([]domain.Session, error) {
	all, _, _ := b.ListSessions(ctx, acc, app.SessionQuery{All: true})
	var out []domain.Session
	for _, s := range all {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out, nil
}

// ResumeArgs reanuda con <lanzador> --resume ID (app.Resumer).
func (b *bareTool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	return []string{acc.Launcher(), "--resume", id}, nil
}

// fullTool exporta, importa y tiene autenticación (como claude).
type fullTool struct {
	*bareTool
	status map[string]domain.AuthStatus
}

func newFullTool(id domain.ToolID) *fullTool {
	b := newBareTool(id)
	b.layout = apptest.Layout{Dir: "/home/u/." + string(id), Env: "FAKE_DIR"}
	return &fullTool{bareTool: b, status: map[string]domain.AuthStatus{}}
}

func (f *fullTool) PlanExport(ctx context.Context, acc domain.Account, req app.ExportRequest) (*app.ExportPlan, error) {
	p := &app.ExportPlan{Project: domain.Project{Cwd: req.ProjectCwd}, WithMemory: req.WithMemory, WithCheckpoints: req.WithCheckpoints}
	for _, id := range req.IDs {
		found, _ := f.FindSession(ctx, acc, id)
		if len(found) == 0 {
			return nil, fmt.Errorf("no encontré la sesión %s", id)
		}
		p.Sessions = append(p.Sessions, found[0])
		p.Entries = append(p.Entries, app.ExportEntry{Data: []byte(id), Dst: "sessions/" + id + ".jsonl"})
	}
	return p, nil
}

func (f *fullTool) PlanImport(_ context.Context, acc domain.Account, src app.BundleView, req app.ImportRequest) (*app.ImportPlan, error) {
	m := src.Manifest()
	sum := domain.ImportSummary{Sessions: m.Sessions, Source: m.Project, DestCwd: req.DestCwd}
	plan := &app.ImportPlan{}
	if sum.DestCwd == "" {
		sum.DestCwd, sum.DestFromManifest = m.Project.Cwd, true
		plan.Confirmations = append(plan.Confirmations, domain.Confirmation{ID: domain.ConfirmDestCwd, Danger: true,
			Text: "¿Usar " + sum.DestCwd + " (la del paquete) como carpeta del proyecto?"})
	}
	for _, s := range m.Sessions {
		if f.has(acc.Name, s.ID) {
			if !req.Force {
				return nil, fmt.Errorf("la sesión %s ya existe en la cuenta (usa --force para reemplazarla)", s.ID)
			}
			sum.Replace = append(sum.Replace, s.ID)
		}
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{Dst: "fake://" + acc.Name + "/" + s.ID, Data: []byte(sum.DestCwd)})
	}
	sum.Items = importItems(m, req, sum.DestCwd)
	plan.Summary = sum
	return plan, nil
}

func importItems(m app.Manifest, req app.ImportRequest, dest string) []domain.ImportItem {
	var out []domain.ImportItem
	if m.WithMemory {
		out = append(out, domain.ImportItem{Kind: domain.ItemMemory, Dest: dest + "/memory", Skipped: !req.WithMemory, Merge: true})
	}
	if m.WithCheckpoints {
		out = append(out, domain.ImportItem{Kind: domain.ItemCheckpoints, Dest: "/home/u/file-history", Skipped: !req.WithCheckpoints})
	}
	return out
}

func (f *fullTool) Status(_ context.Context, acc domain.Account) (domain.AuthStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status[acc.Name], nil
}

func (f *fullTool) Export(context.Context, domain.Account, domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	return domain.SecretPayload{}, nil, errors.New("no usado")
}

func (f *fullTool) Import(context.Context, domain.Account, domain.SecretPayload) (*app.AuthImportResult, error) {
	return nil, errors.New("no usado")
}

// credTool además tiene credenciales nativas (como opencode).
type credTool struct {
	*fullTool
	creds     []domain.Credential
	loggedOut []string
}

func (c *credTool) Credentials(context.Context, domain.Account) ([]domain.Credential, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]domain.Credential(nil), c.creds...), nil
}

func (c *credTool) SwitchCredential(_ context.Context, _ domain.Account, prov, id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range c.creds {
		c.creds[i].Active = c.creds[i].Provider == prov && c.creds[i].ID == id
	}
	return nil
}

func (c *credTool) LogoutCredential(_ context.Context, _ domain.Account, prov, id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loggedOut = append(c.loggedOut, prov+"/"+id)
	return nil
}

func (c *credTool) logouts() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.loggedOut...)
}

func (c *credTool) active() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, x := range c.creds {
		if x.Active {
			return x.Provider + "/" + x.ID
		}
	}
	return ""
}

func (x *fakeExtracted) Open(string) (io.ReadCloser, error) { return nil, os.ErrNotExist }
func (x *fakeExtracted) Manifest() app.Manifest             { return x.m }
func (x *fakeExtracted) Root() string                       { return x.dir }

func (b *fakeBundles) exists(p string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.stored[p]
	return ok
}

// liveDirs son las carpetas temporales de paquetes aún abiertos.
func (b *fakeBundles) liveDirs() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.live...)
}

func (b *fakeBundles) forget(dir string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, x := range b.live {
		if x != dir {
			out = append(out, x)
		}
	}
	b.live = out
}

// fakeBundles guarda los paquetes en memoria; Extract crea una carpeta
// temporal real (en base) que Close borra.
type fakeBundles struct {
	mu     sync.Mutex
	base   string
	stored map[string]app.Manifest
	live   []string
}

func (b *fakeBundles) Write(_ context.Context, dst string, m app.Manifest, entries []app.ExportEntry) (*app.BundleInfo, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.stored[dst]; ok {
		return nil, fmt.Errorf("%s ya existe: elige otro nombre (copysse nunca pisa un paquete)", dst)
	}
	m.Source = app.SourceHost{OS: "linux", Hostname: "otro-pc"}
	b.stored[dst] = m
	return &app.BundleInfo{Path: dst, Size: int64(1024 * len(entries)), Manifest: m}, nil
}

func (b *fakeBundles) Extract(_ context.Context, src string) (app.ExtractedBundle, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	m, ok := b.stored[src]
	if !ok {
		return nil, fmt.Errorf("open %s: no existe el archivo", src)
	}
	dir, err := os.MkdirTemp(b.base, "copysse-import-")
	if err != nil {
		return nil, err
	}
	b.live = append(b.live, dir)
	return &fakeExtracted{m: m, dir: dir, b: b}, nil
}

type fakeExtracted struct {
	m   app.Manifest
	dir string
	b   *fakeBundles
}

func (x *fakeExtracted) Close() error {
	x.b.forget(x.dir)
	return os.RemoveAll(x.dir)
}

// installInto instala las sesiones "fake://cuenta/id" en tool (para el
// OnApply de apptest.Installer). Con *fail, instala la primera y falla
// (fallo a mitad).
func installInto(tool *bareTool, fail *bool) func(context.Context, fsplan.Plan, fsplan.ApplyOptions) (*fsplan.Result, error) {
	return func(_ context.Context, plan fsplan.Plan, _ fsplan.ApplyOptions) (*fsplan.Result, error) {
		res := &fsplan.Result{}
		for _, o := range plan.Ops {
			put, ok := o.(fsplan.Put)
			if !ok || !strings.HasPrefix(put.Dst, "fake://") {
				continue
			}
			acc, id, _ := strings.Cut(strings.TrimPrefix(put.Dst, "fake://"), "/")
			tool.add(acc, domain.Session{ID: id, Cwd: string(put.Data), ModTime: apptest.T0, Size: 2048})
			res.Written = append(res.Written, put.Dst)
			if *fail {
				res.BackupDir = "/home/u/.copysse/backups/1"
				return res, errors.New("disco lleno")
			}
		}
		return res, nil
	}
}

// Dependencias de app que la TUI no usa en las pruebas.
type (
	noOutput struct{}
	noTrans  struct{}
	noModes  struct{}
	noPaths  struct{}
	noFiles  struct{}
)

func (noOutput) Exists(context.Context, string) (bool, error) { return false, nil }
func (noTrans) Describe(app.Remote) string                    { return "" }
func (noTrans) Send(context.Context, app.Remote, domain.SecretPayload) error {
	return errors.New("no usado")
}
func (noTrans) Receive(context.Context) (domain.SecretPayload, error) {
	return domain.SecretPayload{}, errors.New("no usado")
}
func (noModes) RecordAuthMode(context.Context, domain.Account, domain.AuthMode) ([]string, error) {
	return nil, nil
}
func (noPaths) Path(domain.ToolID, string) (string, error) { return "", errors.New("no usado") }
func (noFiles) Remove(context.Context, string) error       { return errors.New("no usado") }

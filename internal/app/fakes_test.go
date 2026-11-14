package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"copysse/internal/app/apptest"
	"copysse/internal/domain"
)

var errFake = errors.New("fallo simulado")

// --- herramienta ---------------------------------------------------------

// testLayout es el layout de las pruebas: /home/u/.fake y /home/u/.fake-<n>.
func testLayout(env string) apptest.Layout {
	return apptest.Layout{Dir: "/home/u/.fake", Env: env}
}

// newRepo es un registro cuya principal está siempre en /home/u/.fake.
func newRepo(accs ...domain.Account) *apptest.Repo {
	return &apptest.Repo{Accs: accs, MainHome: func(domain.ToolID) string { return "/home/u/.fake" }}
}

// bareTool solo implementa Tool.
type bareTool struct {
	id      domain.ToolID
	layout  AccountLayout
	version string
	found   bool
}

func (b *bareTool) ID() domain.ToolID                     { return b.id }
func (b *bareTool) Detect(context.Context) (string, bool) { return b.version, b.found }
func (b *bareTool) Layout() AccountLayout {
	if b.layout == nil {
		return nil
	}
	return b.layout
}

// fullTool implementa todos los puertos con respuestas configurables.
type fullTool struct {
	bareTool
	sessions   []domain.Session
	listWarns  []domain.Warning
	listErr    error
	exportPlan *ExportPlan
	exportErr  error
	importPlan *ImportPlan
	importErr  error
	gotImport  ImportRequest
	gotView    BundleView
	status     map[string]domain.AuthStatus
	statusErr  map[string]error
	payload    domain.SecretPayload
	payloadWs  []domain.Warning
	payloadErr error
	installed  []domain.SecretPayload
	installTo  []domain.Account
	logoutErr  error
	loggedOut  bool
	provision  *ProvisionPlan
	gotItems   []string
}

func newFullTool() *fullTool {
	return &fullTool{bareTool: bareTool{id: domain.ToolClaude, layout: testLayout("FAKE_DIR"), version: "2.0", found: true}}
}

func (f *fullTool) ListSessions(context.Context, domain.Account, SessionQuery) ([]domain.Session, []domain.Warning, error) {
	return f.sessions, f.listWarns, f.listErr
}
func (f *fullTool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	return []string{acc.Launcher(), "--resume", id}, []string{"FAKE_DIR=" + acc.Home}
}
func (f *fullTool) FindSession(_ context.Context, _ domain.Account, id string) ([]domain.Session, error) {
	var out []domain.Session
	for _, s := range f.sessions {
		if s.ID == id {
			out = append(out, s)
		}
	}
	return out, nil
}
func (f *fullTool) PlanExport(context.Context, domain.Account, ExportRequest) (*ExportPlan, error) {
	return f.exportPlan, f.exportErr
}
func (f *fullTool) PlanImport(_ context.Context, _ domain.Account, v BundleView, req ImportRequest) (*ImportPlan, error) {
	f.gotImport, f.gotView = req, v
	return f.importPlan, f.importErr
}
func (f *fullTool) Status(_ context.Context, a domain.Account) (domain.AuthStatus, error) {
	return f.status[a.Name], f.statusErr[a.Name]
}
func (f *fullTool) Export(context.Context, domain.Account, domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	return f.payload, f.payloadWs, f.payloadErr
}
func (f *fullTool) Import(_ context.Context, a domain.Account, p domain.SecretPayload) (*AuthImportResult, error) {
	f.installed = append(f.installed, p)
	f.installTo = append(f.installTo, a)
	return &AuthImportResult{Mode: p.Mode, Written: []string{a.Home + "/cred"}}, nil
}
func (f *fullTool) LoginGuide(a domain.Account) string { return "guía " + a.Name }
func (f *fullTool) Logout(context.Context, domain.Account) error {
	f.loggedOut = true
	return f.logoutErr
}
func (f *fullTool) PlanProvision(_ context.Context, _, _ domain.Account, items []string) (*ProvisionPlan, error) {
	f.gotItems = items
	return f.provision, nil
}
func (f *fullTool) ProvisionItems() (all, defaults []string) {
	return []string{"a", "b"}, []string{"a"}
}

var (
	_ SessionCatalog     = (*fullTool)(nil)
	_ SessionExporter    = (*fullTool)(nil)
	_ SessionImporter    = (*fullTool)(nil)
	_ AuthProvider       = (*fullTool)(nil)
	_ LoginGuider        = (*fullTool)(nil)
	_ AuthLogout         = (*fullTool)(nil)
	_ AccountProvisioner = (*fullTool)(nil)
	_ Resumer            = (*fullTool)(nil)
)

// --- cuentas -------------------------------------------------------------

type fakeResolver struct {
	accs map[string]domain.Account
	err  error
}

func (r fakeResolver) Resolve(_ context.Context, tool domain.ToolID, name string) (domain.Account, error) {
	if r.err != nil {
		return domain.Account{}, r.err
	}
	if name == "" {
		name = domain.DefaultAccount
	}
	a, ok := r.accs[name]
	if !ok {
		return domain.Account{}, fmt.Errorf("no existe %s: %w", name, ErrUnknownAccount)
	}
	a.Tool = tool
	return a, nil
}
func (r fakeResolver) ListAccounts(context.Context, domain.ToolID) ([]domain.Account, error) {
	var out []domain.Account
	for _, a := range r.accs {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func defaultResolver() fakeResolver {
	return fakeResolver{accs: map[string]domain.Account{
		"default": {Name: "default", Home: "/home/u/.fake", IsDefault: true},
		"trabajo": {Name: "trabajo", Home: "/home/u/.fake-trabajo", Command: "fake-trabajo"},
	}}
}

type fakeShell struct {
	got       []domain.Account
	installed bool
}

func (s *fakeShell) Regenerate(_ context.Context, accs []domain.Account) ([]string, error) {
	s.got = accs
	return []string{"/home/u/.config/copysse/shell.sh"}, nil
}
func (s *fakeShell) Installed(context.Context) (bool, error) { return s.installed, nil }

type fakeHomes struct {
	existing  map[string]bool
	created   []string
	archived  []string
	discarded []string
}

func (h *fakeHomes) Exists(_ context.Context, dir string) (bool, error) { return h.existing[dir], nil }
func (h *fakeHomes) Create(_ context.Context, dir string) error {
	h.created = append(h.created, dir)
	return nil
}
func (h *fakeHomes) Discard(_ context.Context, dir string) (string, error) {
	h.discarded = append(h.discarded, dir)
	return "", nil
}
func (h *fakeHomes) Archive(_ context.Context, dir string) (string, error) {
	h.archived = append(h.archived, dir)
	return "/backup/" + dir[strings.LastIndex(dir, "/")+1:], nil
}

// --- paquetes, instalación, confirmación --------------------------------

type fakeView struct {
	m        Manifest
	closed   bool
	closeErr error
}

func (v *fakeView) Manifest() Manifest { return v.m }
func (v *fakeView) Root() string       { return "/tmp/extraido" }
func (v *fakeView) Open(string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}
func (v *fakeView) Close() error {
	v.closed = true
	return v.closeErr
}

type fakeBundles struct {
	view       *fakeView
	extractErr error
	writeErr   error
	wrote      []Manifest
	wroteTo    []string
	entries    [][]ExportEntry
}

func (b *fakeBundles) Write(_ context.Context, dst string, m Manifest, e []ExportEntry) (*BundleInfo, error) {
	if b.writeErr != nil {
		return nil, b.writeErr
	}
	b.wrote, b.wroteTo, b.entries = append(b.wrote, m), append(b.wroteTo, dst), append(b.entries, e)
	return &BundleInfo{Path: dst, Size: 1234, Manifest: m}, nil
}
func (b *fakeBundles) Exists(context.Context, string) (bool, error) { return false, nil }

func (b *fakeBundles) Extract(context.Context, string) (ExtractedBundle, error) {
	if b.extractErr != nil {
		return nil, b.extractErr
	}
	return b.view, nil
}

// fakeConfirmer es apptest.Confirmer más las revisiones que anota
// reviewingConfirmer.
type fakeConfirmer struct {
	apptest.Confirmer
	reviewed []Preview
}

type reviewingConfirmer struct {
	*fakeConfirmer
	err error
}

func (r reviewingConfirmer) Review(_ context.Context, p Preview) error {
	r.reviewed = append(r.reviewed, p)
	return r.err
}

// --- secretos ------------------------------------------------------------

type fakeTransport struct {
	sent    []Remote
	payload []domain.SecretPayload
	recv    domain.SecretPayload
	sendErr error
}

func (t *fakeTransport) Describe(r Remote) string { return "ssh " + r.Host + " -- " + r.Bin }
func (t *fakeTransport) Send(_ context.Context, r Remote, p domain.SecretPayload) error {
	t.sent, t.payload = append(t.sent, r), append(t.payload, p)
	return t.sendErr
}
func (t *fakeTransport) Receive(context.Context) (domain.SecretPayload, error) { return t.recv, nil }
